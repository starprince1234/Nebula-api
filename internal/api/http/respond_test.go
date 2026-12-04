package httpapi

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/starprince1234/Nebula-api/internal/dataplane"
	"github.com/starprince1234/Nebula-api/internal/domain"
)

func TestErrorStatusMapping(t *testing.T) {
	t.Parallel()
	tests := map[string]int{
		domain.CodeValidation:                 http.StatusBadRequest,
		domain.CodeRejectionReasonRequired:    http.StatusBadRequest,
		domain.CodeAuthenticationRequired:     http.StatusUnauthorized,
		domain.CodeForbidden:                  http.StatusForbidden,
		domain.CodeNotFound:                   http.StatusNotFound,
		domain.CodeModelNotReady:              http.StatusConflict,
		domain.CodeModelRoutingRequired:       http.StatusConflict,
		domain.CodeMentorNotInOrganization:    http.StatusConflict,
		domain.CodeMentorAlreadyProjectMember: http.StatusConflict,
		domain.CodeVerificationInvalid:        http.StatusUnprocessableEntity,
		domain.CodeRateLimited:                http.StatusTooManyRequests,
		domain.CodeDependencyUnavailable:      http.StatusServiceUnavailable,
	}
	for code, expected := range tests {
		if actual := errorStatus(code); actual != expected {
			t.Fatalf("code %s: expected %d, got %d", code, expected, actual)
		}
	}
}

func TestBindOptionalCommentAcceptsEmptyHTTPBody(t *testing.T) {
	t.Parallel()
	for _, body := range []string{"", "   \n\t"} {
		t.Run(body, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body))
			comment, ok := bindOptionalComment(c)
			if !ok || comment != "" {
				t.Fatalf("expected empty optional comment, got %q (ok=%v)", comment, ok)
			}
		})
	}
}

func TestBindOptionalCommentRestoresJSONBody(t *testing.T) {
	t.Parallel()
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"comment":"通过"}`))
	comment, ok := bindOptionalComment(c)
	if !ok || comment != "通过" {
		t.Fatalf("expected comment to be decoded, got %q (ok=%v)", comment, ok)
	}
	if _, err := io.ReadAll(c.Request.Body); err != nil {
		t.Fatal(err)
	}
}

func TestServerTimingHeadersAndCORSExposure(t *testing.T) {
	t.Parallel()
	server := NewServer(nil, nil, nil, (*dataplane.Gateway)(nil), HealthDependencies{}, Config{
		AllowedOrigin: "https://www.lwm78.top",
	})

	for _, tc := range []struct {
		name string
		path string
		want int
	}{
		{name: "health live", path: "/health/live", want: http.StatusOK},
		{name: "unauthorized api", path: "/api/v1/me", want: http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.Header.Set("Origin", "https://www.lwm78.top")
			rec := httptest.NewRecorder()
			server.Handler().ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("expected status %d, got %d", tc.want, rec.Code)
			}
			st := rec.Header().Get("Server-Timing")
			if !strings.HasPrefix(st, "app;dur=") {
				t.Fatalf("expected Server-Timing app;dur=..., got %q", st)
			}
			dur := rec.Header().Get("X-Server-Duration-Ms")
			if v, err := strconv.ParseFloat(dur, 64); err != nil || v < 0 {
				t.Fatalf("expected non-negative numeric X-Server-Duration-Ms, got %q (%v)", dur, err)
			}
			expose := rec.Header().Get("Access-Control-Expose-Headers")
			for _, hdr := range []string{"X-Request-ID", "Server-Timing", "X-Server-Duration-Ms"} {
				if !strings.Contains(expose, hdr) {
					t.Fatalf("expected Access-Control-Expose-Headers to contain %q, got %q", hdr, expose)
				}
			}
		})
	}
}
