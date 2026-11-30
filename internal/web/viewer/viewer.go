package viewer

import (
	"net/http"

	"hw-5/internal/auth"
	"hw-5/internal/web/presenters/layout"
)

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := auth.SessionFrom(r.Context())
		ctx := layout.WithCSRF(r.Context(), s.CSRF)
		if u := s.User; u != nil {
			name := u.Name
			if name == "" {
				name = u.Username
			}
			ctx = layout.WithViewer(ctx, &layout.Viewer{Name: name, IsAdmin: u.HasRole("admin")})
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
