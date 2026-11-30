package security

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"hw-5/internal/auth"
)

var ok = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

func TestCSRF(t *testing.T) {
	const token = "secret-token"
	form := url.Values{CSRFField: {token}}.Encode()
	cases := []struct {
		name   string
		method string
		header string
		body   string
		ctype  string
		want   int
	}{
		{"get passes without token", http.MethodGet, "", "", "", http.StatusOK},
		{"post without token", http.MethodPost, "", "", "", http.StatusForbidden},
		{"post with wrong header", http.MethodPost, "nope", "", "", http.StatusForbidden},
		{"post with header", http.MethodPost, token, "", "application/json", http.StatusOK},
		{"form with field", http.MethodPost, "", form, "application/x-www-form-urlencoded", http.StatusOK},
		{"form field ignored for json", http.MethodPost, "", form, "application/json", http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, "/logout", strings.NewReader(tc.body))
			if tc.ctype != "" {
				r.Header.Set("Content-Type", tc.ctype)
			}
			if tc.header != "" {
				r.Header.Set(CSRFHeader, tc.header)
			}
			r = r.WithContext(auth.WithSessionForTest(r.Context(), auth.Session{CSRF: token}))
			w := httptest.NewRecorder()
			CSRF(ok).ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status %d, want %d", w.Code, tc.want)
			}
		})
	}
}

func TestCSRFRejectsSessionWithoutToken(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/logout", nil)
	r.Header.Set(CSRFHeader, "")
	w := httptest.NewRecorder()
	CSRF(ok).ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status %d, want 403", w.Code)
	}
}

func TestCORS(t *testing.T) {
	const app = "https://tainik.test"
	h := CORS("api.tainik.test", []string{app}, ok)
	cases := []struct {
		name      string
		host      string
		origin    string
		preflight bool
		wantCode  int
		wantACAO  string
	}{
		{"allowed origin", "api.tainik.test", app, false, http.StatusOK, app},
		{"foreign origin gets no headers", "api.tainik.test", "https://evil.test", false, http.StatusOK, ""},
		{"allowed preflight", "api.tainik.test:8443", app, true, http.StatusNoContent, app},
		{"foreign preflight", "api.tainik.test", "https://evil.test", true, http.StatusForbidden, ""},
		{"not api host", "tainik.test", app, false, http.StatusOK, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			method := http.MethodGet
			if tc.preflight {
				method = http.MethodOptions
			}
			r := httptest.NewRequest(method, "https://"+tc.host+"/notes", nil)
			r.Header.Set("Origin", tc.origin)
			if tc.preflight {
				r.Header.Set("Access-Control-Request-Method", http.MethodPost)
				r.Header.Set("Access-Control-Request-Headers", "content-type, x-csrf-token")
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.wantCode {
				t.Fatalf("status %d, want %d", w.Code, tc.wantCode)
			}
			if got := w.Header().Get("Access-Control-Allow-Origin"); got != tc.wantACAO {
				t.Fatalf("ACAO %q, want %q", got, tc.wantACAO)
			}
			if tc.wantACAO != "" && w.Header().Get("Access-Control-Allow-Credentials") != "true" {
				t.Fatal("credentials not allowed for allowed origin")
			}
		})
	}
}
