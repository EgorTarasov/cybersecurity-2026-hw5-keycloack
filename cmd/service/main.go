package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"hw-5/internal/account"
	"hw-5/internal/auth"
	"hw-5/internal/config"
	"hw-5/internal/keycloak"
	"hw-5/internal/web/admin"
	"hw-5/internal/web/landing"
	"hw-5/internal/web/presenters/forbidden"
	landingp "hw-5/internal/web/presenters/landing"
	"hw-5/internal/web/profile"
	"hw-5/internal/web/viewer"
)

func main() {
	if err := run(); err != nil {
		slog.Error("service stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}

	store := auth.NewStore(cfg.CookieDomain)
	go store.Cleanup(ctx, time.Minute)

	authn, err := auth.New(ctx, cfg, store)
	if err != nil {
		return err
	}

	src := account.Source{
		KeycloakURL: cfg.KeycloakPublicURL(),
		Keycloak: keycloak.NewAdmin(
			cfg.KeycloakAdminURL,
			cfg.OIDCInternalURL+"/protocol/openid-connect/token",
			cfg.OIDCClientID,
			cfg.OIDCClientSecret,
		),
	}
	denied := forbidden.Handler()

	web := http.NewServeMux()
	web.Handle("GET /{$}", landing.New(landingp.Page()))
	web.HandleFunc("GET /login", authn.Login)
	web.HandleFunc("GET /register", authn.Register)
	web.HandleFunc("GET /callback", authn.Callback)
	web.HandleFunc("POST /logout", authn.Logout)
	web.Handle("GET /profile", auth.RequireRole("user", denied, profile.New(src)))
	web.Handle("GET /admin", auth.RequireRole("admin", denied, admin.New(src)))
	web.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           authn.Middleware(viewer.Middleware(web)),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()

	slog.Info("listening", "addr", cfg.Addr, "app", cfg.AppURL, "issuer", cfg.OIDCIssuer)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
