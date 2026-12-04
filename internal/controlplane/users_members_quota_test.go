package controlplane

import (
	"context"
	"regexp"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/starprince1234/Nebula-api/internal/domain"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/organizationmember"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/user"
)

func TestUpdateUserStatusValidationAndTransitions(t *testing.T) {
	service, mock, cleanup := newBootstrapTestService(t)
	defer cleanup()

	actorID := uuid.New()
	targetID := uuid.New()
	now := time.Now().UTC()

	if _, err := service.UpdateUserStatus(context.Background(), actorID, actorID, "disabled"); domain.ErrorCode(err) != domain.CodeValidation {
		t.Fatalf("expected self-disable to return %s, got %v", domain.CodeValidation, err)
	}
	if _, err := service.UpdateUserStatus(context.Background(), actorID, targetID, "pending_invite"); domain.ErrorCode(err) != domain.CodeValidation {
		t.Fatalf("expected invalid status to return %s, got %v", domain.CodeValidation, err)
	}

	mock.ExpectQuery(`FROM "users"`).
		WithArgs(targetID).
		WillReturnRows(sqlmock.NewRows(user.Columns).AddRow(
			targetID, now, now, "Invited Teacher", "invite@example.com", nil, user.RoleTeacher, user.StatusPendingInvite,
		))

	if _, err := service.UpdateUserStatus(context.Background(), actorID, targetID, "active"); domain.ErrorCode(err) != domain.CodeInvalidTransition {
		t.Fatalf("expected pending_invite->active to return %s, got %v", domain.CodeInvalidTransition, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestAssignMentorToOrganizationReactivatesInactiveMember(t *testing.T) {
	database, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	driver := entsql.OpenDB(dialect.Postgres, database)
	client := ent.NewClient(ent.Driver(driver))
	defer client.Close()

	service := &Service{db: client}
	orgID, mentorID, memberID := uuid.New(), uuid.New(), uuid.New()
	now := time.Now().UTC()

	mock.ExpectQuery(`FROM "organizations"`).
		WithArgs(orgID).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(orgID))
	mock.ExpectQuery(`FROM "users"`).
		WithArgs(mentorID, user.RoleMentor, user.StatusActive).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(mentorID))
	mock.ExpectQuery(`FROM "organization_members"`).
		WithArgs(orgID, mentorID).
		WillReturnRows(sqlmock.NewRows(organizationmember.Columns).AddRow(
			memberID, now, now, orgID, mentorID, organizationmember.StatusInactive,
		))
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "organization_members"`)).
		WithArgs(sqlmock.AnyArg(), organizationmember.StatusActive, memberID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`FROM "organization_members"`).
		WithArgs(memberID).
		WillReturnRows(sqlmock.NewRows(organizationmember.Columns).AddRow(
			memberID, now, now, orgID, mentorID, organizationmember.StatusActive,
		))
	mock.ExpectCommit()

	if err := service.AssignMentorToOrganization(context.Background(), orgID, mentorID); err != nil {
		t.Fatalf("AssignMentorToOrganization failed: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestQuotaRequestValidationAndRejectionRules(t *testing.T) {
	service, _, cleanup := newBootstrapTestService(t)
	defer cleanup()

	actorID, reqID, keyID := uuid.New(), uuid.New(), uuid.New()

	if _, err := service.CreateAPIKeyQuotaRequest(context.Background(), actorID, keyID, 1_000, "   "); domain.ErrorCode(err) != domain.CodeValidation {
		t.Fatalf("expected empty reason validation error, got %v", err)
	}
	if err := service.ReviewQuotaRequestAsMentor(context.Background(), actorID, reqID, false, "  "); domain.ErrorCode(err) != domain.CodeRejectionReasonRequired {
		t.Fatalf("expected mentor reject reason error, got %v", err)
	}
	if err := service.ReviewQuotaRequestAsTeacher(context.Background(), actorID, reqID, false, ""); domain.ErrorCode(err) != domain.CodeRejectionReasonRequired {
		t.Fatalf("expected teacher reject reason error, got %v", err)
	}
}
