package controlplane

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/starprince1234/Nebula-api/internal/domain"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/organization"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/organizationmember"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/project"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/projectmember"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/user"
)

func (s *Service) TeacherUsers(
	ctx context.Context,
	roleFilter, statusFilter *string,
	search string,
) ([]UserView, error) {
	query := s.db.User.Query().Order(ent.Desc(user.FieldCreatedAt), ent.Desc(user.FieldID))
	if roleFilter != nil {
		parsedRole, err := parseUserRoleFilter(*roleFilter)
		if err != nil {
			return nil, err
		}
		if parsedRole != "" {
			query.Where(user.RoleEQ(parsedRole))
		}
	}
	if statusFilter != nil {
		parsedStatus, err := parseUserStatusFilter(*statusFilter)
		if err != nil {
			return nil, err
		}
		if parsedStatus != "" {
			query.Where(user.StatusEQ(parsedStatus))
		}
	}
	if q := strings.TrimSpace(search); q != "" {
		query.Where(user.Or(
			user.NameContainsFold(q),
			user.EmailContainsFold(q),
		))
	}
	rows, err := query.All(ctx)
	if err != nil {
		return nil, domain.WrapError(domain.CodeDependencyUnavailable, "list users", err)
	}
	result := make([]UserView, 0, len(rows))
	for _, row := range rows {
		result = append(result, userView(row))
	}
	return result, nil
}

func (s *Service) UpdateUserStatus(
	ctx context.Context,
	actorTeacherID, targetUserID uuid.UUID,
	statusValue string,
) (UserView, error) {
	targetStatus, err := parseManageableUserStatus(statusValue)
	if err != nil {
		return UserView{}, err
	}
	if targetUserID == actorTeacherID && targetStatus == user.StatusDisabled {
		return UserView{}, domain.NewError(domain.CodeValidation, "cannot disable your own account")
	}
	row, err := s.db.User.Query().Where(user.IDEQ(targetUserID)).Only(ctx)
	if ent.IsNotFound(err) {
		return UserView{}, domain.NewError(domain.CodeNotFound, "user not found")
	}
	if err != nil {
		return UserView{}, domain.WrapError(domain.CodeDependencyUnavailable, "query user", err)
	}
	if row.Status == user.StatusPendingInvite && targetStatus == user.StatusActive {
		return UserView{}, domain.NewError(domain.CodeInvalidTransition, "pending invite users cannot be manually activated")
	}
	if row.Status == targetStatus {
		return userView(row), nil
	}
	updated, err := s.db.User.UpdateOneID(row.ID).SetStatus(targetStatus).Save(ctx)
	if err != nil {
		return UserView{}, domain.WrapError(domain.CodeDependencyUnavailable, "update user status", err)
	}
	if targetStatus == user.StatusDisabled && s.cache != nil {
		if err := s.cache.RevokeUserSessions(ctx, targetUserID.String(), s.config.RefreshTTL); err != nil {
			return UserView{}, domain.WrapError(domain.CodeDependencyUnavailable, "revoke user sessions", err)
		}
	}
	return userView(updated), nil
}

func (s *Service) OrganizationMembers(
	ctx context.Context,
	organizationID uuid.UUID,
	statusFilter *string,
) ([]MemberView, error) {
	exists, err := s.db.Organization.Query().Where(organization.IDEQ(organizationID)).Exist(ctx)
	if err != nil {
		return nil, domain.WrapError(domain.CodeDependencyUnavailable, "query organization", err)
	}
	if !exists {
		return nil, domain.NewError(domain.CodeNotFound, "organization not found")
	}
	query := s.db.OrganizationMember.Query().
		Where(organizationmember.OrganizationIDEQ(organizationID)).
		WithUser().
		Order(ent.Asc(organizationmember.FieldCreatedAt))
	if statusFilter != nil && strings.TrimSpace(*statusFilter) != "" {
		parsed, err := parseOrgMemberStatus(*statusFilter)
		if err != nil {
			return nil, err
		}
		query.Where(organizationmember.StatusEQ(parsed))
	}
	rows, err := query.All(ctx)
	if err != nil {
		return nil, domain.WrapError(domain.CodeDependencyUnavailable, "list organization members", err)
	}
	result := make([]MemberView, 0, len(rows))
	for _, row := range rows {
		result = append(result, memberViewFromEdge(row.UserID, row.Edges.User, string(row.Status), row.CreatedAt, row.UpdatedAt))
	}
	return result, nil
}

func (s *Service) UpdateOrganizationMemberStatus(
	ctx context.Context,
	organizationID, userID uuid.UUID,
	statusValue string,
) (MemberView, error) {
	targetStatus, err := parseOrgMemberStatus(statusValue)
	if err != nil {
		return MemberView{}, err
	}
	row, err := s.db.OrganizationMember.Query().Where(
		organizationmember.OrganizationIDEQ(organizationID),
		organizationmember.UserIDEQ(userID),
	).WithUser().Only(ctx)
	if ent.IsNotFound(err) {
		return MemberView{}, domain.NewError(domain.CodeNotFound, "organization member not found")
	}
	if err != nil {
		return MemberView{}, domain.WrapError(domain.CodeDependencyUnavailable, "query organization member", err)
	}
	if row.Status == targetStatus {
		return memberViewFromEdge(row.UserID, row.Edges.User, string(row.Status), row.CreatedAt, row.UpdatedAt), nil
	}
	updated, err := s.db.OrganizationMember.UpdateOneID(row.ID).SetStatus(targetStatus).Save(ctx)
	if err != nil {
		return MemberView{}, domain.WrapError(domain.CodeDependencyUnavailable, "update organization member status", err)
	}
	return memberViewFromEdge(updated.UserID, row.Edges.User, string(updated.Status), updated.CreatedAt, updated.UpdatedAt), nil
}

func (s *Service) ProjectMembers(
	ctx context.Context,
	projectID uuid.UUID,
	statusFilter *string,
) ([]MemberView, error) {
	exists, err := s.db.Project.Query().Where(project.IDEQ(projectID)).Exist(ctx)
	if err != nil {
		return nil, domain.WrapError(domain.CodeDependencyUnavailable, "query project", err)
	}
	if !exists {
		return nil, domain.NewError(domain.CodeNotFound, "project not found")
	}
	query := s.db.ProjectMember.Query().
		Where(projectmember.ProjectIDEQ(projectID)).
		WithUser().
		Order(ent.Asc(projectmember.FieldCreatedAt))
	if statusFilter != nil && strings.TrimSpace(*statusFilter) != "" {
		parsed, err := parseProjectMemberStatus(*statusFilter)
		if err != nil {
			return nil, err
		}
		query.Where(projectmember.StatusEQ(parsed))
	}
	rows, err := query.All(ctx)
	if err != nil {
		return nil, domain.WrapError(domain.CodeDependencyUnavailable, "list project members", err)
	}
	result := make([]MemberView, 0, len(rows))
	for _, row := range rows {
		result = append(result, memberViewFromEdge(row.UserID, row.Edges.User, string(row.Status), row.CreatedAt, row.UpdatedAt))
	}
	return result, nil
}

func (s *Service) UpdateProjectMemberStatus(
	ctx context.Context,
	projectID, userID uuid.UUID,
	statusValue string,
) (MemberView, error) {
	targetStatus, err := parseProjectMemberStatus(statusValue)
	if err != nil {
		return MemberView{}, err
	}
	row, err := s.db.ProjectMember.Query().Where(
		projectmember.ProjectIDEQ(projectID),
		projectmember.UserIDEQ(userID),
	).WithUser().Only(ctx)
	if ent.IsNotFound(err) {
		return MemberView{}, domain.NewError(domain.CodeNotFound, "project member not found")
	}
	if err != nil {
		return MemberView{}, domain.WrapError(domain.CodeDependencyUnavailable, "query project member", err)
	}
	if row.Status == targetStatus {
		return memberViewFromEdge(row.UserID, row.Edges.User, string(row.Status), row.CreatedAt, row.UpdatedAt), nil
	}
	updated, err := s.db.ProjectMember.UpdateOneID(row.ID).SetStatus(targetStatus).Save(ctx)
	if err != nil {
		return MemberView{}, domain.WrapError(domain.CodeDependencyUnavailable, "update project member status", err)
	}
	return memberViewFromEdge(updated.UserID, row.Edges.User, string(updated.Status), updated.CreatedAt, updated.UpdatedAt), nil
}

func parseUserRoleFilter(value string) (user.Role, error) {
	switch strings.TrimSpace(value) {
	case "":
		return "", nil
	case string(user.RoleStudent):
		return user.RoleStudent, nil
	case string(user.RoleMentor):
		return user.RoleMentor, nil
	case string(user.RoleTeacher):
		return user.RoleTeacher, nil
	default:
		return "", domain.NewError(domain.CodeValidation, "invalid user role")
	}
}

func parseUserStatusFilter(value string) (user.Status, error) {
	switch strings.TrimSpace(value) {
	case "":
		return "", nil
	case string(user.StatusPendingInvite):
		return user.StatusPendingInvite, nil
	case string(user.StatusActive):
		return user.StatusActive, nil
	case string(user.StatusDisabled):
		return user.StatusDisabled, nil
	default:
		return "", domain.NewError(domain.CodeValidation, "invalid user status")
	}
}

func parseManageableUserStatus(value string) (user.Status, error) {
	switch strings.TrimSpace(value) {
	case string(user.StatusActive):
		return user.StatusActive, nil
	case string(user.StatusDisabled):
		return user.StatusDisabled, nil
	default:
		return "", domain.NewError(domain.CodeValidation, "invalid user status")
	}
}

func parseOrgMemberStatus(value string) (organizationmember.Status, error) {
	switch strings.TrimSpace(value) {
	case string(organizationmember.StatusActive):
		return organizationmember.StatusActive, nil
	case string(organizationmember.StatusInactive):
		return organizationmember.StatusInactive, nil
	default:
		return "", domain.NewError(domain.CodeValidation, "invalid member status")
	}
}

func parseProjectMemberStatus(value string) (projectmember.Status, error) {
	switch strings.TrimSpace(value) {
	case string(projectmember.StatusActive):
		return projectmember.StatusActive, nil
	case string(projectmember.StatusInactive):
		return projectmember.StatusInactive, nil
	default:
		return "", domain.NewError(domain.CodeValidation, "invalid member status")
	}
}

func memberViewFromEdge(
	userID uuid.UUID,
	account *ent.User,
	status string,
	createdAt, updatedAt time.Time,
) MemberView {
	view := MemberView{
		UserID:    userID.String(),
		Status:    status,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
	if account != nil {
		view.Name = account.Name
		view.Email = account.Email
		view.Role = string(account.Role)
	}
	return view
}
