package auth

import (
	"encoding/json"
	"net/http"
	"net/url"
)

func RequireRole(role string, forbidden, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := SessionFrom(r.Context()).User
		if u == nil {
			http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusFound)
			return
		}
		if !u.HasRole(role) {
			forbidden.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func RequireRoleAPI(role string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := SessionFrom(r.Context()).User
		switch {
		case u == nil:
			writeJSONError(w, http.StatusUnauthorized, "Нужно войти в аккаунт")
		case !u.HasRole(role):
			writeJSONError(w, http.StatusForbidden, "Недостаточно прав")
		default:
			next.ServeHTTP(w, r)
		}
	})
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
