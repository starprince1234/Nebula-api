package controlplane

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/starprince1234/Nebula-api/internal/domain"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/apikey"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/apikeyquotarequest"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/organization"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/organizationmember"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/project"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/projectmember"
)

func withQuotaRequestEdges(query *ent.APIKeyQuotaRequestQuery) *ent.APIKeyQuotaRequestQuery {
	return query.
		WithAPIKey().
		WithOwner().
		WithOrganization().
		WithProject().
		WithMentorReviewer().
		WithTeacherReviewer()
}

func (s *Service) CreateAPIKeyQuotaRequest(
	ctx context.Context,
	studentID, keyID uuid.UUID,
	requestedMonthlyCredits int64,
	reason string,
) (APIKeyQuotaRequestView, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" || len([]rune(reason)) > 1000 {
		return APIKeyQuotaRequestView{}, domain.NewError(domain.CodeValidation, "reason is required and must be at most 1000 characters")
	}
	if requestedMonthlyCredits < 0 || requestedMonthlyCredits > domain.MaxCreditMilli {
		return APIKeyQuotaRequestView{}, domain.NewError(domain.CodeValidation, "requested monthly credits are out of range")
	}

	tx, err := s.db.Tx(ctx)
	if err != nil {
		return APIKeyQuotaRequestView{}, domain.WrapError(domain.CodeDependencyUnavailable, "start quota request transaction", err)
	}
	defer func() { _ = tx.Rollback() }()

	key, err := tx.APIKey.Query().Where(
		apikey.IDEQ(keyID),
		apikey.OwnerUserIDEQ(studentID),
	).WithProject(func(q *ent.ProjectQuery) {
		q.WithOrganization()
	}).Only(ctx)
	if ent.IsNotFound(err) {
		return APIKeyQuotaRequestView{}, domain.NewError(domain.CodeNotFound, "API key not found")
	}
	if err != nil {
		return APIKeyQuotaRequestView{}, domain.WrapError(domain.CodeDependencyUnavailable, "query API key", err)
	}
	if key.Status != apikey.StatusActive || key.MonthlyCreditQuotaMilli == nil {
		return APIKeyQuotaRequestView{}, domain.NewError(domain.CodeInvalidTransition, "only active API keys can request a quota increase")
	}
	if key.Edges.Project == nil || key.Edges.Project.Status != project.StatusActive ||
		key.Edges.Project.Edges.Organization == nil || key.Edges.Project.Edges.Organization.Status != organization.StatusActive {
		return APIKeyQuotaRequestView{}, domain.NewError(domain.CodeNotFound, "project not found")
	}
	targetProject := key.Edges.Project
	targetOrg := targetProject.Edges.Organization

	orgMember, err := tx.OrganizationMember.Query().Where(
		organizationmember.OrganizationIDEQ(targetOrg.ID),
		organizationmember.UserIDEQ(studentID),
		organizationmember.StatusEQ(organizationmember.StatusActive),
	).Exist(ctx)
	if err != nil {
		return APIKeyQuotaRequestView{}, domain.WrapError(domain.CodeDependencyUnavailable, "query organization membership", err)
	}
	projMember, err := tx.ProjectMember.Query().Where(
		projectmember.ProjectIDEQ(targetProject.ID),
		projectmember.UserIDEQ(studentID),
		projectmember.StatusEQ(projectmember.StatusActive),
	).Exist(ctx)
	if err != nil {
		return APIKeyQuotaRequestView{}, domain.WrapError(domain.CodeDependencyUnavailable, "query project membership", err)
	}
	if !orgMember || !projMember {
		return APIKeyQuotaRequestView{}, domain.NewError(domain.CodeForbidden, "active organization and project membership required")
	}

	currentQuota := *key.MonthlyCreditQuotaMilli
	if requestedMonthlyCredits <= currentQuota {
		return APIKeyQuotaRequestView{}, domain.NewError(domain.CodeValidation, "requested monthly credits must exceed current quota")
	}
	if requestedMonthlyCredits > targetProject.MonthlyCreditQuotaMilli {
		return APIKeyQuotaRequestView{}, domain.NewError(domain.CodeValidation, "requested monthly credits exceed project quota")
	}

	openExists, err := tx.APIKeyQuotaRequest.Query().Where(
		apikeyquotarequest.APIKeyIDEQ(key.ID),
		apikeyquotarequest.StatusIn(apikeyquotarequest.StatusPendingMentor, apikeyquotarequest.StatusPendingTeacher),
	).Exist(ctx)
	if err != nil {
		return APIKeyQuotaRequestView{}, domain.WrapError(domain.CodeDependencyUnavailable, "query open quota requests", err)
	}
	if openExists {
		return APIKeyQuotaRequestView{}, domain.NewError(domain.CodeInvalidTransition, "an open quota request already exists for this API key")
	}

	created, err := tx.APIKeyQuotaRequest.Create().
		SetAPIKeyID(key.ID).
		SetOwnerUserID(studentID).
		SetOrganizationID(targetOrg.ID).
		SetProjectID(targetProject.ID).
		SetCurrentMonthlyCreditsMilli(currentQuota).
		SetRequestedMonthlyCreditsMilli(requestedMonthlyCredits).
		SetReason(reason).
		SetStatus(apikeyquotarequest.StatusPendingMentor).
		Save(ctx)
	if ent.IsConstraintError(err) {
		return APIKeyQuotaRequestView{}, domain.NewError(domain.CodeInvalidTransition, "an open quota request already exists for this API key")
	}
	if err != nil {
		return APIKeyQuotaRequestView{}, domain.WrapError(domain.CodeDependencyUnavailable, "create quota request", err)
	}
	if err := tx.Commit(); err != nil {
		return APIKeyQuotaRequestView{}, domain.WrapError(domain.CodeDependencyUnavailable, "commit quota request", err)
	}
	s.publishKeyStatus(ctx, studentID, key.ID, domain.KeyActive, created.CreatedAt.UTC())
	return s.quotaRequestViewByID(ctx, created.ID)
}

func (s *Service) StudentQuotaRequests(ctx context.Context, studentID uuid.UUID, statusFilter *string) ([]APIKeyQuotaRequestView, error) {
	query := withQuotaRequestEdges(s.db.APIKeyQuotaRequest.Query().Where(
		apikeyquotarequest.OwnerUserIDEQ(studentID),
	)).Order(ent.Desc(apikeyquotarequest.FieldCreatedAt), ent.Desc(apikeyquotarequest.FieldID))
	if statusFilter != nil && strings.TrimSpace(*statusFilter) != "" {
		parsed, err := parseQuotaRequestStatus(*statusFilter)
		if err != nil {
			return nil, err
		}
		query.Where(apikeyquotarequest.StatusEQ(parsed))
	}
	rows, err := query.All(ctx)
	if err != nil {
		return nil, domain.WrapError(domain.CodeDependencyUnavailable, "list student quota requests", err)
	}
	return quotaRequestViews(rows), nil
}

func (s *Service) MentorQuotaRequests(ctx context.Context, mentorID uuid.UUID, statusFilter *string) ([]APIKeyQuotaRequestView, error) {
	projectIDs, err := s.mentorProjectIDs(ctx, mentorID)
	if err != nil {
		return nil, err
	}
	if len(projectIDs) == 0 {
		return []APIKeyQuotaRequestView{}, nil
	}
	query := withQuotaRequestEdges(s.db.APIKeyQuotaRequest.Query().Where(
		apikeyquotarequest.ProjectIDIn(projectIDs...),
	)).Order(ent.Desc(apikeyquotarequest.FieldCreatedAt), ent.Desc(apikeyquotarequest.FieldID))
	if statusFilter != nil && strings.TrimSpace(*statusFilter) != "" {
		parsed, err := parseQuotaRequestStatus(*statusFilter)
		if err != nil {
			return nil, err
		}
		query.Where(apikeyquotarequest.StatusEQ(parsed))
	}
	rows, err := query.All(ctx)
	if err != nil {
		return nil, domain.WrapError(domain.CodeDependencyUnavailable, "list mentor quota requests", err)
	}
	return quotaRequestViews(rows), nil
}

func (s *Service) ReviewQuotaRequestAsMentor(
	ctx context.Context,
	mentorID, requestID uuid.UUID,
	approve bool,
	comment string,
	monthly ...int64,
) error {
	comment = strings.TrimSpace(comment)
	if !approve && comment == "" {
		return domain.NewError(domain.CodeRejectionReasonRequired, "rejection reason is required")
	}
	if len([]rune(comment)) > 1000 {
		return domain.NewError(domain.CodeValidation, "comment is too long")
	}
	if approve {
		if len(monthly) == 0 {
			return domain.NewError(domain.CodeValidation, "monthly_credits is required")
		}
		if monthly[0] < 0 || monthly[0] > domain.MaxCreditMilli {
			return domain.NewError(domain.CodeValidation, "monthly credits are out of range")
		}
	}

	tx, err := s.db.Tx(ctx)
	if err != nil {
		return domain.WrapError(domain.CodeDependencyUnavailable, "start mentor quota review transaction", err)
	}
	defer func() { _ = tx.Rollback() }()

	req, err := tx.APIKeyQuotaRequest.Query().Where(
		apikeyquotarequest.IDEQ(requestID),
		apikeyquotarequest.StatusEQ(apikeyquotarequest.StatusPendingMentor),
	).WithProject().WithAPIKey().Only(ctx)
	if ent.IsNotFound(err) {
		return domain.NewError(domain.CodeInvalidTransition, "quota request is no longer pending mentor review")
	}
	if err != nil {
		return domain.WrapError(domain.CodeDependencyUnavailable, "query quota request", err)
	}
	responsible, err := tx.ProjectMember.Query().Where(
		projectmember.ProjectIDEQ(req.ProjectID),
		projectmember.UserIDEQ(mentorID),
		projectmember.StatusEQ(projectmember.StatusActive),
	).Exist(ctx)
	if err != nil {
		return domain.WrapError(domain.CodeDependencyUnavailable, "query mentor responsibility", err)
	}
	if !responsible {
		return domain.NewError(domain.CodeNotFound, "quota request not found")
	}
	if req.OwnerUserID == mentorID {
		return domain.NewError(domain.CodeForbidden, "cannot review your own quota request")
	}
	if approve {
		if req.Edges.APIKey == nil || req.Edges.APIKey.Status != apikey.StatusActive {
			return domain.NewError(domain.CodeInvalidTransition, "API key is no longer active")
		}
		if req.Edges.Project != nil && monthly[0] > req.Edges.Project.MonthlyCreditQuotaMilli {
			return domain.NewError(domain.CodeValidation, "monthly credits exceed project quota")
		}
	}

	now := s.now().UTC()
	nextStatus := apikeyquotarequest.StatusRejected
	if approve {
		nextStatus = apikeyquotarequest.StatusPendingTeacher
	}
	update := tx.APIKeyQuotaRequest.Update().Where(
		apikeyquotarequest.IDEQ(requestID),
		apikeyquotarequest.StatusEQ(apikeyquotarequest.StatusPendingMentor),
	).SetStatus(nextStatus).
		SetMentorReviewerID(mentorID).
		SetMentorReviewedAt(now)
	if approve {
		update.SetMentorApprovedMonthlyCreditsMilli(monthly[0])
	}
	if comment != "" {
		update.SetMentorComment(comment)
	}
	updated, err := update.Save(ctx)
	if err != nil {
		return domain.WrapError(domain.CodeDependencyUnavailable, "update mentor quota review", err)
	}
	if updated != 1 {
		return domain.NewError(domain.CodeInvalidTransition, "quota request was reviewed concurrently")
	}
	if err := tx.Commit(); err != nil {
		return domain.WrapError(domain.CodeDependencyUnavailable, "commit mentor quota review", err)
	}
	s.publishKeyStatus(ctx, req.OwnerUserID, req.APIKeyID, domain.KeyActive, now)
	return nil
}

func (s *Service) TeacherQuotaRequests(ctx context.Context, statusFilter *string) ([]APIKeyQuotaRequestView, error) {
	query := withQuotaRequestEdges(s.db.APIKeyQuotaRequest.Query()).
		Order(ent.Desc(apikeyquotarequest.FieldCreatedAt), ent.Desc(apikeyquotarequest.FieldID))
	if statusFilter != nil && strings.TrimSpace(*statusFilter) != "" {
		parsed, err := parseQuotaRequestStatus(*statusFilter)
		if err != nil {
			return nil, err
		}
		query.Where(apikeyquotarequest.StatusEQ(parsed))
	}
	rows, err := query.All(ctx)
	if err != nil {
		return nil, domain.WrapError(domain.CodeDependencyUnavailable, "list teacher quota requests", err)
	}
	return quotaRequestViews(rows), nil
}

func (s *Service) ReviewQuotaRequestAsTeacher(
	ctx context.Context,
	teacherID, requestID uuid.UUID,
	approve bool,
	comment string,
	monthly ...int64,
) error {
	comment = strings.TrimSpace(comment)
	if !approve && comment == "" {
		return domain.NewError(domain.CodeRejectionReasonRequired, "rejection reason is required")
	}
	if len([]rune(comment)) > 1000 {
		return domain.NewError(domain.CodeValidation, "comment is too long")
	}
	if approve {
		req, err := s.db.APIKeyQuotaRequest.Query().Where(
			apikeyquotarequest.IDEQ(requestID),
		).Only(ctx)
		if ent.IsNotFound(err) {
			return domain.NewError(domain.CodeNotFound, "quota request not found")
		}
		if err != nil {
			return domain.WrapError(domain.CodeDependencyUnavailable, "query quota request", err)
		}
		if req.Status != apikeyquotarequest.StatusPendingTeacher {
			return domain.NewError(domain.CodeInvalidTransition, "quota request is no longer pending teacher review")
		}
		finalQuota := req.RequestedMonthlyCreditsMilli
		if req.MentorApprovedMonthlyCreditsMilli != nil {
			finalQuota = *req.MentorApprovedMonthlyCreditsMilli
		}
		if len(monthly) > 0 {
			finalQuota = monthly[0]
		}
		ownerID, apiKeyID, err := s.usage.ApproveKeyQuotaRequest(ctx, teacherID, requestID, finalQuota, comment)
		if err != nil {
			var appErr *domain.Error
			if errors.As(err, &appErr) {
				return err
			}
			return domain.WrapError(domain.CodeDependencyUnavailable, "approve quota request", err)
		}
		s.publishKeyStatus(ctx, ownerID, apiKeyID, domain.KeyActive, s.now().UTC())
		return nil
	}

	tx, err := s.db.Tx(ctx)
	if err != nil {
		return domain.WrapError(domain.CodeDependencyUnavailable, "start teacher quota review transaction", err)
	}
	defer func() { _ = tx.Rollback() }()

	req, err := tx.APIKeyQuotaRequest.Query().Where(
		apikeyquotarequest.IDEQ(requestID),
		apikeyquotarequest.StatusEQ(apikeyquotarequest.StatusPendingTeacher),
	).Only(ctx)
	if ent.IsNotFound(err) {
		return domain.NewError(domain.CodeInvalidTransition, "quota request is no longer pending teacher review")
	}
	if err != nil {
		return domain.WrapError(domain.CodeDependencyUnavailable, "query quota request", err)
	}
	if req.OwnerUserID == teacherID {
		return domain.NewError(domain.CodeForbidden, "cannot review your own quota request")
	}
	now := s.now().UTC()
	updated, err := tx.APIKeyQuotaRequest.Update().Where(
		apikeyquotarequest.IDEQ(requestID),
		apikeyquotarequest.StatusEQ(apikeyquotarequest.StatusPendingTeacher),
	).SetStatus(apikeyquotarequest.StatusRejected).
		SetTeacherReviewerID(teacherID).
		SetTeacherReviewedAt(now).
		SetTeacherComment(comment).
		Save(ctx)
	if err != nil {
		return domain.WrapError(domain.CodeDependencyUnavailable, "reject quota request", err)
	}
	if updated != 1 {
		return domain.NewError(domain.CodeInvalidTransition, "quota request was reviewed concurrently")
	}
	if err := tx.Commit(); err != nil {
		return domain.WrapError(domain.CodeDependencyUnavailable, "commit teacher quota rejection", err)
	}
	s.publishKeyStatus(ctx, req.OwnerUserID, req.APIKeyID, domain.KeyActive, now)
	return nil
}

func (s *Service) quotaRequestViewByID(ctx context.Context, id uuid.UUID) (APIKeyQuotaRequestView, error) {
	row, err := withQuotaRequestEdges(s.db.APIKeyQuotaRequest.Query().Where(apikeyquotarequest.IDEQ(id))).Only(ctx)
	if ent.IsNotFound(err) {
		return APIKeyQuotaRequestView{}, domain.NewError(domain.CodeNotFound, "quota request not found")
	}
	if err != nil {
		return APIKeyQuotaRequestView{}, domain.WrapError(domain.CodeDependencyUnavailable, "query quota request", err)
	}
	return quotaRequestView(row), nil
}

func quotaRequestViews(rows []*ent.APIKeyQuotaRequest) []APIKeyQuotaRequestView {
	result := make([]APIKeyQuotaRequestView, 0, len(rows))
	for _, row := range rows {
		result = append(result, quotaRequestView(row))
	}
	return result
}

func quotaRequestView(row *ent.APIKeyQuotaRequest) APIKeyQuotaRequestView {
	currentCredits := domain.FormatCredits(row.CurrentMonthlyCreditsMilli)
	view := APIKeyQuotaRequestView{
		ID:                      row.ID.String(),
		APIKeyID:                row.APIKeyID.String(),
		CurrentMonthlyCredits:   &currentCredits,
		RequestedMonthlyCredits: domain.FormatCredits(row.RequestedMonthlyCreditsMilli),
		Reason:                  row.Reason,
		Status:                  string(row.Status),
		OrganizationID:          row.OrganizationID.String(),
		ProjectID:               row.ProjectID.String(),
		MentorComment:           row.MentorComment,
		MentorReviewedAt:        row.MentorReviewedAt,
		TeacherComment:          row.TeacherComment,
		TeacherReviewedAt:       row.TeacherReviewedAt,
		CreatedAt:               row.CreatedAt,
		UpdatedAt:               row.UpdatedAt,
	}
	if row.MentorApprovedMonthlyCreditsMilli != nil {
		value := domain.FormatCredits(*row.MentorApprovedMonthlyCreditsMilli)
		view.MentorMonthlyCredits = &value
	}
	if row.TeacherApprovedMonthlyCreditsMilli != nil {
		value := domain.FormatCredits(*row.TeacherApprovedMonthlyCreditsMilli)
		view.FinalMonthlyCredits = &value
	}
	if row.Edges.APIKey != nil {
		view.APIKeyName = row.Edges.APIKey.Name
		view.APIKeyPrefix = row.Edges.APIKey.KeyPrefix
	}
	if row.Edges.Owner != nil {
		view.Applicant = userView(row.Edges.Owner)
	}
	if row.Edges.Organization != nil {
		view.OrganizationName = row.Edges.Organization.Name
	}
	if row.Edges.Project != nil {
		view.ProjectName = row.Edges.Project.Name
		view.ProjectMonthlyQuota = domain.FormatCredits(row.Edges.Project.MonthlyCreditQuotaMilli)
	}
	if row.Edges.MentorReviewer != nil {
		reviewer := userView(row.Edges.MentorReviewer)
		view.MentorReviewer = &reviewer
	}
	if row.Edges.TeacherReviewer != nil {
		reviewer := userView(row.Edges.TeacherReviewer)
		view.TeacherReviewer = &reviewer
	}
	return view
}

func parseQuotaRequestStatus(value string) (apikeyquotarequest.Status, error) {
	switch strings.TrimSpace(value) {
	case string(apikeyquotarequest.StatusPendingMentor):
		return apikeyquotarequest.StatusPendingMentor, nil
	case string(apikeyquotarequest.StatusPendingTeacher):
		return apikeyquotarequest.StatusPendingTeacher, nil
	case string(apikeyquotarequest.StatusApproved):
		return apikeyquotarequest.StatusApproved, nil
	case string(apikeyquotarequest.StatusRejected):
		return apikeyquotarequest.StatusRejected, nil
	default:
		return "", domain.NewError(domain.CodeValidation, "invalid quota request status")
	}
}
