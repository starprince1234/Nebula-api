package controlplane

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/starprince1234/Nebula-api/internal/domain"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/cache"
	security "github.com/starprince1234/Nebula-api/internal/infrastructure/crypto"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent"
	"github.com/starprince1234/Nebula-api/internal/infrastructure/db/ent/user"
)

func TestBootstrapTestAccountsCreatesMissingUser(t *testing.T) {
	service, mock, closeDatabase := newBootstrapTestService(t)
	defer closeDatabase()

	mock.ExpectQuery(`SELECT .* FROM "users" WHERE "users"\."email" = \$1 LIMIT 2`).
		WithArgs("student.one@example.com").
		WillReturnRows(sqlmock.NewRows(user.Columns))
	mock.ExpectExec(`INSERT INTO "users"`).
		WithArgs(
			sqlmock.AnyArg(), sqlmock.AnyArg(), "Student One", "student.one@example.com",
			sqlmock.AnyArg(), user.RoleStudent, user.StatusActive, sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := service.BootstrapTestAccounts(context.Background(), []BootstrapAccount{{
		Role: string(user.RoleStudent), Name: "Student One", Email: "student.one@example.com", Password: "student-password-one",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestBootstrapTestAccountsLeavesMatchingExistingUserUnchanged(t *testing.T) {
	service, mock, closeDatabase := newBootstrapTestService(t)
	defer closeDatabase()

	mock.ExpectQuery(`SELECT .* FROM "users" WHERE "users"\."email" = \$1 LIMIT 2`).
		WithArgs("mentor.one@example.com").
		WillReturnRows(sqlmock.NewRows(user.Columns).AddRow(
			uuid.Must(uuid.NewV7()), time.Now(), time.Now(), "Existing Mentor", "mentor.one@example.com",
			"existing-password-hash", user.RoleMentor, user.StatusActive,
		))

	err := service.BootstrapTestAccounts(context.Background(), []BootstrapAccount{{
		Role: string(user.RoleMentor), Name: "Mentor One", Email: "mentor.one@example.com", Password: "mentor-password-one",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestPrepareBootstrapAccountNormalizesConfiguredUser(t *testing.T) {
	account, role, err := prepareBootstrapAccount(BootstrapAccount{
		Role: "student", Name: " Student One ", Email: " STUDENT.ONE@EXAMPLE.COM ", Password: "student-password-one",
	})
	if err != nil {
		t.Fatal(err)
	}
	if role != user.RoleStudent || account.Name != "Student One" || account.Email != "student.one@example.com" {
		t.Fatalf("unexpected prepared bootstrap account: %#v, role=%q", account, role)
	}
}

func TestPrepareBootstrapAccountRejectsUnsupportedRole(t *testing.T) {
	_, _, err := prepareBootstrapAccount(BootstrapAccount{
		Role: "teacher", Name: "Teacher", Email: "teacher@example.com", Password: "teacher-password-one",
	})
	if err == nil {
		t.Fatal("expected unsupported bootstrap role to fail")
	}
}

func TestValidateExistingBootstrapAccountRejectsRoleConflict(t *testing.T) {
	err := validateExistingBootstrapAccount(&ent.User{Role: user.RoleMentor}, user.RoleStudent)
	if err == nil {
		t.Fatal("expected role conflict to fail")
	}
}

func TestValidateExistingBootstrapAccountAcceptsMatchingRole(t *testing.T) {
	if err := validateExistingBootstrapAccount(&ent.User{Role: user.RoleMentor}, user.RoleMentor); err != nil {
		t.Fatal(err)
	}
}

type mailCapture struct {
	to, subject, text string
	err               error
}

func (m *mailCapture) Send(_ context.Context, to, subject, text string) error {
	m.to = to
	m.subject = subject
	m.text = text
	return m.err
}

func startFakeRedis(t *testing.T) string {
	url, _ := startRecordingFakeRedis(t)
	return url
}

func startRecordingFakeRedis(t *testing.T) (string, func() []string) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	var mu sync.Mutex
	var cmds []string
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				reader := bufio.NewReader(c)
				for {
					line, err := reader.ReadString('\n')
					if err != nil || !strings.HasPrefix(line, "*") {
						return
					}
					count, err := strconv.Atoi(strings.TrimSpace(line[1:]))
					if err != nil {
						return
					}
					var cmd string
					for i := 0; i < count; i++ {
						hdr, err := reader.ReadString('\n')
						if err != nil || !strings.HasPrefix(hdr, "$") {
							return
						}
						size, err := strconv.Atoi(strings.TrimSpace(hdr[1:]))
						if err != nil || size < 0 {
							return
						}
						buf := make([]byte, size+2)
						if _, err := io.ReadFull(reader, buf); err != nil {
							return
						}
						if i == 0 {
							cmd = strings.ToUpper(string(buf[:size]))
						}
					}
					if cmd == "HELLO" {
						_, _ = c.Write([]byte("-ERR unknown command 'HELLO'\r\n"))
					} else {
						mu.Lock()
						cmds = append(cmds, cmd)
						mu.Unlock()
						if cmd == "DEL" {
							_, _ = c.Write([]byte(":1\r\n"))
						} else {
							_, _ = c.Write([]byte("+OK\r\n"))
						}
					}
				}
			}(conn)
		}
	}()
	return fmt.Sprintf("redis://%s/0?protocol=2", listener.Addr().String()), func() []string {
		mu.Lock()
		defer mu.Unlock()
		out := make([]string, len(cmds))
		copy(out, cmds)
		return out
	}
}

func TestInviteTeacherUsesCanonicalActivationURL(t *testing.T) {
	service, mock, closeDatabase := newBootstrapTestService(t)
	defer closeDatabase()

	cacheStore, err := cache.New(startFakeRedis(t), 100)
	if err != nil {
		t.Fatal(err)
	}
	defer cacheStore.Close()

	encKey := []byte("0123456789abcdef0123456789abcdef")
	sec, err := security.NewManager(
		[]byte("jwt-signing-key-at-least-32-bytes!"),
		[]byte("auth-pepper-at-least-32-bytes-long"),
		[]byte("api-pepper-at-least-32-bytes-long!"),
		encKey,
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}
	mailer := &mailCapture{}
	service.cache = cacheStore
	service.security = sec
	service.mailer = mailer
	service.config.PublicAppURL = "https://www.lwm78.top/"
	service.config.InvitationTTL = time.Hour

	teacherID := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(`SELECT .* FROM "users" WHERE "users"\."email" = \$1 LIMIT 2`).
		WithArgs("invited@example.com").
		WillReturnRows(sqlmock.NewRows(user.Columns).AddRow(
			teacherID, time.Now(), time.Now(), "Pending Teacher", "invited@example.com",
			"hash", user.RoleTeacher, user.StatusPendingInvite,
		))

	if err := service.InviteTeacher(context.Background(), Identity{UserID: uuid.Must(uuid.NewV7()), Role: "teacher"}, "invited@example.com"); err != nil {
		t.Fatalf("InviteTeacher failed: %v", err)
	}
	if !strings.Contains(mailer.text, "https://www.lwm78.top/teacher/activate#token=neb_inv_") {
		t.Fatalf("expected canonical /teacher/activate#token= URL in email body, got %q", mailer.text)
	}
	if strings.Contains(mailer.text, "/activate-teacher") {
		t.Fatalf("unexpected legacy /activate-teacher path in email body: %q", mailer.text)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestInviteTeacherAcceptsGmailAndEduDomainsAndCleansTokenOnMailerError(t *testing.T) {
	service, mock, closeDatabase := newBootstrapTestService(t)
	defer closeDatabase()

	redisURL, recordedCmds := startRecordingFakeRedis(t)
	cacheStore, err := cache.New(redisURL, 100)
	if err != nil {
		t.Fatal(err)
	}
	defer cacheStore.Close()

	encKey := []byte("0123456789abcdef0123456789abcdef")
	sec, err := security.NewManager(
		[]byte("jwt-signing-key-at-least-32-bytes!"),
		[]byte("auth-pepper-at-least-32-bytes-long"),
		[]byte("api-pepper-at-least-32-bytes-long!"),
		encKey,
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}
	mailer := &mailCapture{}
	service.cache = cacheStore
	service.security = sec
	service.mailer = mailer
	service.config.PublicAppURL = "https://www.lwm78.top/"
	service.config.InvitationTTL = 24 * time.Hour

	for _, rawEmail := range []string{" J2320809136@GMAIL.COM ", "Faculty@SCU.EDU.CN"} {
		expected := strings.ToLower(strings.TrimSpace(rawEmail))
		teacherID := uuid.Must(uuid.NewV7())
		mock.ExpectQuery(`SELECT .* FROM "users" WHERE "users"\."email" = \$1 LIMIT 2`).
			WithArgs(expected).
			WillReturnRows(sqlmock.NewRows(user.Columns).AddRow(
				teacherID, time.Now(), time.Now(), "Pending Teacher", expected,
				"hash", user.RoleTeacher, user.StatusPendingInvite,
			))
		if err := service.InviteTeacher(context.Background(), Identity{UserID: uuid.Must(uuid.NewV7()), Role: "teacher"}, rawEmail); err != nil {
			t.Fatalf("InviteTeacher(%q) failed: %v", rawEmail, err)
		}
		if mailer.to != expected {
			t.Fatalf("expected mailer recipient %q, got %q", expected, mailer.to)
		}
		if !strings.Contains(mailer.text, "valid for 24 hours") {
			t.Fatalf("expected validity window in email body, got %q", mailer.text)
		}
	}

	mailer.err = errors.New("550 5.7.1 rejected")
	teacherID := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(`SELECT .* FROM "users" WHERE "users"\."email" = \$1 LIMIT 2`).
		WithArgs("j2320809136@gmail.com").
		WillReturnRows(sqlmock.NewRows(user.Columns).AddRow(
			teacherID, time.Now(), time.Now(), "Pending Teacher", "j2320809136@gmail.com",
			"hash", user.RoleTeacher, user.StatusPendingInvite,
		))
	err = service.InviteTeacher(context.Background(), Identity{UserID: uuid.Must(uuid.NewV7()), Role: "teacher"}, "j2320809136@gmail.com")
	if domain.ErrorCode(err) != domain.CodeDependencyUnavailable {
		t.Fatalf("expected %s on mailer failure, got %v", domain.CodeDependencyUnavailable, err)
	}
	cmds := recordedCmds()
	if len(cmds) == 0 || cmds[len(cmds)-1] != "DEL" {
		t.Fatalf("expected trailing DEL command to clean up invitation token, got %v", cmds)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func newBootstrapTestService(t *testing.T) (*Service, sqlmock.Sqlmock, func()) {
	t.Helper()
	database, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	driver := entsql.OpenDB(dialect.Postgres, database)
	client := ent.NewClient(ent.Driver(driver))
	return &Service{db: client}, mock, func() {
		_ = client.Close()
	}
}
