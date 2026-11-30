package main

import (
	admin2 "hw-5/internal/web/presenters/admin"
	"hw-5/internal/web/presenters/auth"
	landing2 "hw-5/internal/web/presenters/landing"
	"hw-5/internal/web/presenters/layout"
	profile2 "hw-5/internal/web/presenters/profile"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/a-h/templ"

	"hw-5/internal/web/admin"
	"hw-5/internal/web/landing"
	"hw-5/internal/web/profile"
)

func stubAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := layout.WithCSRF(r.Context(), "stub")
		switch r.URL.Query().Get("as") {
		case "user":
			ctx = layout.WithViewer(ctx, &layout.Viewer{Name: "Иван Петров"})
		case "admin":
			ctx = layout.WithViewer(ctx, &layout.Viewer{Name: "Иван Петров", IsAdmin: true})
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type stubSource struct{}

func (stubSource) Profile(r *http.Request) (profile2.Data, error) {
	now := time.Now()
	roles := []string{"user"}
	if v := layout.ViewerFrom(r.Context()); v != nil && v.IsAdmin {
		roles = append(roles, "admin")
	}
	return profile2.Data{
		Username:       "ivan",
		FullName:       "Иван Петров",
		Email:          "ivan@example.com",
		EmailVerified:  true,
		Roles:          roles,
		SessionStarted: now.Add(-15 * time.Minute),
		SessionExpires: now.Add(45 * time.Minute),
		AccountURL:     "http://localhost:8090/realms/app/account",
	}, nil
}

func (stubSource) Admin(r *http.Request) (admin2.Data, error) {
	now := time.Now()
	return admin2.Data{
		KeycloakConsole: "http://localhost:8090/admin",
		Users: []admin2.User{
			{Username: "ivan", Email: "ivan@example.com", Roles: []string{"user", "admin"}, Enabled: true, CreatedAt: now.AddDate(0, -2, 0)},
			{Username: "maria", Email: "maria@example.com", Roles: []string{"user"}, Enabled: true, CreatedAt: now.AddDate(0, 0, -10)},
			{Username: "spam-bot", Email: "bot@example.com", Roles: []string{"user"}, Enabled: false, CreatedAt: now.AddDate(0, 0, -1)},
		},
	}, nil
}

func main() {
	src := stubSource{}

	mux := http.NewServeMux()
	mux.Handle("GET /{$}", landing.New(landing2.Page()))
	mux.Handle("GET /profile", profile.New(src))
	mux.Handle("GET /admin", admin.New(src))
	mux.Handle("GET /login", templ.Handler(auth.LoginPage(auth.LoginForm{})))
	mux.Handle("GET /login/error", templ.Handler(auth.LoginPage(auth.LoginForm{
		Username: "ivan@example.com",
		Error:    "Неверная почта или пароль",
	})))
	mux.Handle("GET /register", templ.Handler(auth.RegisterPage(auth.RegisterForm{})))
	mux.Handle("GET /register/error", templ.Handler(auth.RegisterPage(auth.RegisterForm{
		Email: "ivan@example",
		Error: "Проверьте поля формы",
		Errors: map[string]string{
			"email":    "Укажите почту в формате name@example.com",
			"password": "Минимум 8 символов",
		},
	})))

	addr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, stubAuth(mux)))
}
