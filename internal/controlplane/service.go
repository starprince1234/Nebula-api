package controlplane

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	netmail "net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/starprince1234/Nebula-api/internal/domain"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/cache"
	security "github.com/starprince1234/Nebula-api/internal/infrastructure/crypto"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/apikey"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/apikeyaudit"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/modelbinding"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/project"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/projectmember"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/provider"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/user"
	inframail "github.com/starprince1234/Nebula-api/internal/infrastructure/mail"
	"github.com/starprince1234/Nebula-api/internal/usage"
)

type Config struct {
	AccessTTL       time.Duration
	RefreshTTL      time.Duration
	VerificationTTL time.Duration
	SendCooldown    time.Duration
	MaxAttempts     int
	Lockout         time.Duration
	InvitationTTL   time.Duration
	PublicAppURL    string
}

type Service struct {
	db       *ent.Client
	sqlDB    *sql.DB
	usage    *usage.Store
	cache    *cache.Store
	security *security.Manager
	mailer   inframail.Sender
	config   Config
	now      func() time.Time
}

type Identity struct {
	UserID uuid.UUID
	Role   string
}

func NewService(db *ent.Client, sqlDB *sql.DB, cacheStore *cache.Store, securityManager *security.Manager, mailer inframail.Sender, cfg Config) *Service {
	return &Service{
		db: db, sqlDB: sqlDB, usage: usage.NewStore(sqlDB), cache: cacheStore, security: securityManager, mailer: mailer,
		config: cfg, now: time.Now,
	}
}

func NormalizeEmail(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	address, err := netmail.ParseAddress(value)
	if err != nil || address.Address != value || len(value) > 254 {
		return "", domain.NewError(domain.CodeValidation, "invalid email")
	}
	return value, nil
}

func ValidateName(value string, maxLength int) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || len([]rune(value)) > maxLength {
		return "", domain.NewError(domain.CodeValidation, "invalid name")
	}
	return value, nil
}

func ValidateComment(action, value string) (string, error) {
	value = strings.TrimSpace(value)
	if len([]rune(value)) > 1000 {
		return "", domain.NewError(domain.CodeValidation, "comment is too long")
	}
	if err := domain.ValidateAuditComment(action, value); err != nil {
		return "", err
	}
	return value, nil
}

func ValidateBaseURL(value string) (string, error) {
	value = strings.TrimRight(strings.TrimSpace(value), "/")
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", domain.NewError(domain.CodeValidation, "invalid provider base URL")
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return "", domain.NewError(domain.CodeValidation, "provider base URL must use http or https")
	}
	parsed.Path = domain.NormalizeUpstreamBasePath(parsed.Path)
	return strings.TrimRight(parsed.String(), "/"), nil
}

func UUID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, domain.NewError(domain.CodeValidation, "invalid resource ID")
	}
	return id, nil
}

func withKeyEdges(query *ent.APIKeyQuery) *ent.APIKeyQuery {
	return query.
		WithOwner().
		WithProject(func(projectQuery *ent.ProjectQuery) {
			projectQuery.WithOrganization()
		}).
		WithModels(func(modelLinkQuery *ent.APIKeyModelQuery) {
			modelLinkQuery.WithModel()
		}).
		WithAudits(func(auditQuery *ent.APIKeyAuditQuery) {
			auditQuery.Order(ent.Asc(apikeyaudit.FieldCreatedAt)).WithActor()
		})
}

func (s *Service) activeRoutedModelIDs(ctx context.Context) (map[uuid.UUID]bool, error) {
	bindings, err := s.db.ModelBinding.Query().Where(
		modelbinding.StatusEQ(modelbinding.StatusActive),
		modelbinding.HasProviderWith(provider.StatusEQ(provider.StatusActive)),
	).All(ctx)
	if err != nil {
		return nil, domain.WrapError(domain.CodeDependencyUnavailable, "query active model routes", err)
	}
	routed := make(map[uuid.UUID]bool, len(bindings))
	for _, binding := range bindings {
		routed[binding.ModelID] = true
	}
	return routed, nil
}

func (s *Service) projectsWithActiveMentor(ctx context.Context, projectIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	mentors := make(map[uuid.UUID]bool)
	if len(projectIDs) == 0 {
		return mentors, nil
	}
	members, err := s.db.ProjectMember.Query().Where(
		projectmember.ProjectIDIn(projectIDs...),
		projectmember.StatusEQ(projectmember.StatusActive),
		projectmember.HasUserWith(
			user.RoleEQ(user.RoleMentor),
			user.StatusEQ(user.StatusActive),
		),
	).All(ctx)
	if err != nil {
		return nil, domain.WrapError(domain.CodeDependencyUnavailable, "query project mentors", err)
	}
	for _, member := range members {
		mentors[member.ProjectID] = true
	}
	return mentors, nil
}

func (s *Service) keyView(ctx context.Context, query *ent.APIKeyQuery) (APIKeyView, error) {
	key, err := withKeyEdges(query).Only(ctx)
	if ent.IsNotFound(err) {
		return APIKeyView{}, domain.NewError(domain.CodeNotFound, "API key not found")
	}
	if err != nil {
		return APIKeyView{}, domain.WrapError(domain.CodeDependencyUnavailable, "query API key", err)
	}
	views, err := s.buildAPIKeyViews(ctx, []*ent.APIKey{key}, false)
	if err != nil {
		return APIKeyView{}, err
	}
	return views[0], nil
}

func (s *Service) buildAPIKeyViews(ctx context.Context, keys []*ent.APIKey, includeRouteReadiness bool) ([]APIKeyView, error) {
	if len(keys) == 0 {
		return []APIKeyView{}, nil
	}
	projectIDs := make([]uuid.UUID, 0, len(keys))
	seenProjects := make(map[uuid.UUID]struct{}, len(keys))
	for _, key := range keys {
		if _, exists := seenProjects[key.ProjectID]; !exists {
			seenProjects[key.ProjectID] = struct{}{}
			projectIDs = append(projectIDs, key.ProjectID)
		}
	}
	mentorProjects, err := s.projectsWithActiveMentor(ctx, projectIDs)
	if err != nil {
		return nil, err
	}
	var routedModels map[uuid.UUID]bool
	if includeRouteReadiness {
		routedModels, err = s.activeRoutedModelIDs(ctx)
		if err != nil {
			return nil, err
		}
	}
	views := make([]APIKeyView, 0, len(keys))
	for _, key := range keys {
		views = append(views, makeAPIKeyView(key, mentorProjects[key.ProjectID], routedModels))
	}
	return views, nil
}

func makeAPIKeyView(key *ent.APIKey, projectHasMentor bool, routedModels map[uuid.UUID]bool) APIKeyView {
	view := APIKeyView{
		ID: key.ID.String(), Name: key.Name, Status: string(key.Status),
		KeyPrefix: key.KeyPrefix, ClaimedAt: key.ClaimedAt,
		CreatedAt: key.CreatedAt, UpdatedAt: key.UpdatedAt,
		RequestedMonthlyCredits: domain.FormatCredits(key.RequestedMonthlyCreditQuotaMilli),
	}
	if key.MentorMonthlyCreditQuotaMilli != nil {
		value := domain.FormatCredits(*key.MentorMonthlyCreditQuotaMilli)
		view.MentorMonthlyCredits = &value
	}
	if key.MonthlyCreditQuotaMilli != nil {
		value := domain.FormatCredits(*key.MonthlyCreditQuotaMilli)
		view.MonthlyCredits = &value
	}
	if key.Edges.Owner != nil {
		view.Applicant = userView(key.Edges.Owner)
	}
	if key.Edges.Project != nil {
		view.Project = projectView(key.Edges.Project, projectHasMentor)
		if key.Edges.Project.Edges.Organization != nil {
			view.Organization = organizationView(key.Edges.Project.Edges.Organization)
		}
	}
	for _, link := range key.Edges.Models {
		if link.Edges.Model != nil {
			mv := modelView(link.Edges.Model)
			if routedModels != nil {
				mv.RouteReady = routedModels[link.Edges.Model.ID]
			}
			view.Models = append(view.Models, mv)
		}
	}
	for _, audit := range key.Edges.Audits {
		item := AuditView{
			Action: string(audit.Action), Comment: audit.Comment, CreatedAt: audit.CreatedAt,
		}
		if audit.Edges.Actor != nil {
			item.ActorRole = string(audit.Edges.Actor.Role)
		}
		view.Audits = append(view.Audits, item)
	}
	view.Progress = progressForStatus(view.Status, view.Audits)
	return view
}

func progressForStatus(status string, audits []AuditView) ProgressView {
	switch status {
	case domain.KeyPendingMentor:
		return ProgressView{Current: "mentor_review", CompletedSteps: []string{"submitted"}}
	case domain.KeyPendingTeacher:
		return ProgressView{Current: "teacher_review", CompletedSteps: []string{"submitted", "mentor_review"}}
	case domain.KeyApproved:
		return ProgressView{Current: "claim", CompletedSteps: []string{"submitted", "mentor_review", "teacher_review"}}
	case domain.KeyActive:
		return ProgressView{Current: "active", CompletedSteps: []string{"submitted", "mentor_review", "teacher_review", "claimed"}}
	case domain.KeyRejected:
		for _, audit := range audits {
			if audit.Action == string(apikeyaudit.ActionTeacherRejected) {
				return ProgressView{Current: "rejected_teacher", CompletedSteps: []string{"submitted", "mentor_review"}}
			}
		}
		return ProgressView{Current: "rejected", CompletedSteps: []string{"submitted"}}
	case domain.KeyRevoked:
		return ProgressView{Current: "revoked", CompletedSteps: []string{"submitted", "mentor_review", "teacher_review", "claimed"}}
	default:
		return ProgressView{Current: status}
	}
}

func (s *Service) publishKeyStatus(ctx context.Context, ownerID uuid.UUID, keyID uuid.UUID, status string, updatedAt time.Time) {
	_ = s.cache.PublishUserEvent(ctx, ownerID.String(), "api_key.status_changed", map[string]any{
		"api_key_id": keyID.String(),
		"status":     status,
		"updated_at": updatedAt.UTC(),
	})
}

func keyStatus(status string) (apikey.Status, error) {
	switch status {
	case domain.KeyPendingMentor:
		return apikey.StatusPendingMentor, nil
	case domain.KeyPendingTeacher:
		return apikey.StatusPendingTeacher, nil
	case domain.KeyApproved:
		return apikey.StatusApproved, nil
	case domain.KeyActive:
		return apikey.StatusActive, nil
	case domain.KeyRejected:
		return apikey.StatusRejected, nil
	case domain.KeyRevoked:
		return apikey.StatusRevoked, nil
	default:
		return "", fmt.Errorf("unknown API key status %q", status)
	}
}

func (s *Service) StudentUsage(ctx context.Context, userID uuid.UUID, month time.Time) (usage.StudentUsage, error) {
	return s.usage.StudentUsage(ctx, userID, month)
}

func (s *Service) MentorProjectUsage(ctx context.Context, mentorID, projectID uuid.UUID, month time.Time) (usage.ProjectUsage, error) {
	responsible, err := s.db.ProjectMember.Query().Where(
		projectmember.ProjectIDEQ(projectID),
		projectmember.UserIDEQ(mentorID),
		projectmember.StatusEQ(projectmember.StatusActive),
	).Exist(ctx)
	if err != nil {
		return usage.ProjectUsage{}, domain.WrapError(domain.CodeDependencyUnavailable, "query mentor responsibility", err)
	}
	if !responsible {
		return usage.ProjectUsage{}, domain.NewError(domain.CodeNotFound, "project not found")
	}
	return s.usage.ProjectUsage(ctx, projectID, month)
}

func (s *Service) MentorCallLogs(ctx context.Context, mentorID uuid.UUID, filter usage.LogFilter) (usage.Page[usage.CallLog], error) {
	return s.usage.MentorCallLogs(ctx, mentorID, filter)
}
func (s *Service) MentorCallLog(ctx context.Context, mentorID, callID uuid.UUID) (usage.CallLog, error) {
	return s.usage.MentorCallLog(ctx, mentorID, callID)
}
func (s *Service) MentorInputs(ctx context.Context, mentorID uuid.UUID, filter usage.InputFilter) (usage.Page[usage.InputMonitorItem], error) {
	return s.usage.MentorInputs(ctx, mentorID, filter)
}
func (s *Service) MentorInput(ctx context.Context, mentorID, callID uuid.UUID) (usage.InputMonitorItem, error) {
	return s.usage.MentorInput(ctx, mentorID, callID)
}

func (s *Service) UpdateMentorKeyQuota(ctx context.Context, mentorID, keyID uuid.UUID, quota int64, reason string) error {
	if quota < 0 || quota > domain.MaxCreditMilli || strings.TrimSpace(reason) == "" {
		return domain.NewError(domain.CodeValidation, "quota and reason are required")
	}
	if err := s.usage.UpdateKeyQuota(ctx, mentorID, keyID, quota, strings.TrimSpace(reason)); err != nil {
		var appErr *domain.Error
		if errors.As(err, &appErr) {
			return err
		}
		return domain.WrapError(domain.CodeDependencyUnavailable, "update API key quota", err)
	}
	return nil
}

func (s *Service) TeacherProjectSpend(ctx context.Context, month time.Time, organizationID, query string) ([]usage.ProjectUsage, error) {
	q := s.db.Project.Query().Order(ent.Asc(project.FieldName))
	if organizationID != "" {
		orgID, err := UUID(organizationID)
		if err != nil {
			return nil, err
		}
		q.Where(project.OrganizationIDEQ(orgID))
	}
	projects, err := q.All(ctx)
	if err != nil {
		return nil, domain.WrapError(domain.CodeDependencyUnavailable, "list project spend", err)
	}
	projectIDs := make([]uuid.UUID, 0, len(projects))
	lowerQuery := strings.ToLower(strings.TrimSpace(query))
	for _, p := range projects {
		if lowerQuery != "" && !strings.Contains(strings.ToLower(p.Name), lowerQuery) {
			continue
		}
		projectIDs = append(projectIDs, p.ID)
	}
	if len(projectIDs) == 0 {
		return []usage.ProjectUsage{}, nil
	}
	result, err := s.usage.ProjectSpendSummaries(ctx, projectIDs, month)
	if err != nil {
		return nil, domain.WrapError(domain.CodeDependencyUnavailable, "query project spend", err)
	}
	return result, nil
}
