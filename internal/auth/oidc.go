package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"hw-5/internal/config"
)

type Authenticator struct {
	store     *Store
	oauth     *oauth2.Config
	verifier  *oidc.IDTokenVerifier
	logoutURL string
	appURL    string
}

func New(ctx context.Context, cfg config.Config, store *Store) (*Authenticator, error) {
	provider, err := discover(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return &Authenticator{
		store: store,
		oauth: &oauth2.Config{
			ClientID:     cfg.OIDCClientID,
			ClientSecret: cfg.OIDCClientSecret,
			Endpoint: oauth2.Endpoint{
				AuthURL:   cfg.OIDCIssuer + "/protocol/openid-connect/auth",
				TokenURL:  cfg.OIDCInternalURL + "/protocol/openid-connect/token",
				AuthStyle: oauth2.AuthStyleInHeader,
			},
			RedirectURL: cfg.AppURL + "/callback",
			Scopes:      []string{oidc.ScopeOpenID, "profile", "email"},
		},
		verifier:  provider.Verifier(&oidc.Config{ClientID: cfg.OIDCClientID}),
		logoutURL: cfg.OIDCIssuer + "/protocol/openid-connect/logout",
		appURL:    cfg.AppURL,
	}, nil
}

func discover(ctx context.Context, cfg config.Config) (*oidc.Provider, error) {
	ctx = oidc.InsecureIssuerURLContext(ctx, cfg.OIDCIssuer)
	deadline := time.Now().Add(2 * time.Minute)
	for {
		p, err := oidc.NewProvider(ctx, cfg.OIDCInternalURL)
		if err == nil {
			return p, nil
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("oidc discovery %s: %w", cfg.OIDCInternalURL, err)
		}
		slog.Warn("keycloak is not ready, retrying", "err", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(3 * time.Second):
		}
	}
}

func (a *Authenticator) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := a.store.load(w, r)
		if s.User != nil && time.Now().After(s.TokenExpiry) {
			refreshed, err := a.refresh(r.Context(), s)
			if err != nil {
				slog.InfoContext(r.Context(), "session refresh failed, signing out", "err", err)
				s = clearUser(s)
			} else {
				s = refreshed
			}
			a.store.Save(s)
		}
		next.ServeHTTP(w, r.WithContext(withSession(r.Context(), s)))
	})
}

func (a *Authenticator) Login(w http.ResponseWriter, r *http.Request) {
	a.startLogin(w, r)
}

func (a *Authenticator) Register(w http.ResponseWriter, r *http.Request) {
	a.startLogin(w, r, oauth2.SetAuthURLParam("prompt", "create"))
}

func (a *Authenticator) startLogin(w http.ResponseWriter, r *http.Request, extra ...oauth2.AuthCodeOption) {
	s := SessionFrom(r.Context())
	if s.User != nil {
		http.Redirect(w, r, "/profile", http.StatusFound)
		return
	}
	s.State, s.Nonce, s.Verifier = randomToken(), randomToken(), oauth2.GenerateVerifier()
	s.Next = safeNext(r.URL.Query().Get("next"))
	a.store.Save(s)

	opts := append([]oauth2.AuthCodeOption{oidc.Nonce(s.Nonce), oauth2.S256ChallengeOption(s.Verifier)}, extra...)
	http.Redirect(w, r, a.oauth.AuthCodeURL(s.State, opts...), http.StatusFound)
}

func (a *Authenticator) Callback(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	s := SessionFrom(ctx)
	q := r.URL.Query()

	if e := q.Get("error"); e != "" {
		slog.InfoContext(ctx, "keycloak returned error", "error", e, "description", q.Get("error_description"))
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	if s.State == "" || subtle.ConstantTimeCompare([]byte(q.Get("state")), []byte(s.State)) != 1 {
		slog.WarnContext(ctx, "oidc state mismatch")
		http.Error(w, "Вход не удался: ссылка устарела. Попробуйте войти ещё раз.", http.StatusBadRequest)
		return
	}

	tok, err := a.oauth.Exchange(ctx, q.Get("code"), oauth2.VerifierOption(s.Verifier))
	if err != nil {
		slog.ErrorContext(ctx, "oidc code exchange", "err", err)
		http.Error(w, "Вход не удался, попробуйте ещё раз.", http.StatusBadGateway)
		return
	}
	s, err = a.applyToken(ctx, s, tok, s.Nonce)
	if err != nil {
		slog.ErrorContext(ctx, "oidc id token", "err", err)
		http.Error(w, "Вход не удался, попробуйте ещё раз.", http.StatusBadGateway)
		return
	}

	next := s.Next
	s.State, s.Nonce, s.Verifier, s.Next = "", "", "", ""
	a.store.Rotate(w, s)
	if next == "" {
		next = "/profile"
	}
	http.Redirect(w, r, next, http.StatusFound)
}

func (a *Authenticator) Logout(w http.ResponseWriter, r *http.Request) {
	s := SessionFrom(r.Context())
	a.store.Destroy(w, s)

	q := url.Values{
		"client_id":                {a.oauth.ClientID},
		"post_logout_redirect_uri": {a.appURL + "/"},
	}
	if s.IDToken != "" {
		q.Set("id_token_hint", s.IDToken)
	}
	http.Redirect(w, r, a.logoutURL+"?"+q.Encode(), http.StatusSeeOther)
}

func (a *Authenticator) refresh(ctx context.Context, s Session) (Session, error) {
	if s.RefreshToken == "" {
		return s, errors.New("no refresh token")
	}
	tok, err := a.oauth.TokenSource(ctx, &oauth2.Token{RefreshToken: s.RefreshToken, Expiry: time.Unix(1, 0)}).Token()
	if err != nil {
		return s, err
	}
	return a.applyToken(ctx, s, tok, "")
}

func (a *Authenticator) applyToken(ctx context.Context, s Session, tok *oauth2.Token, nonce string) (Session, error) {
	raw, ok := tok.Extra("id_token").(string)
	if !ok || raw == "" {
		return s, errors.New("token response has no id_token")
	}
	idt, err := a.verifier.Verify(ctx, raw)
	if err != nil {
		return s, fmt.Errorf("verify id token: %w", err)
	}
	if nonce != "" && subtle.ConstantTimeCompare([]byte(idt.Nonce), []byte(nonce)) != 1 {
		return s, errors.New("id token nonce mismatch")
	}
	var c struct {
		PreferredUsername string   `json:"preferred_username"`
		Name              string   `json:"name"`
		Email             string   `json:"email"`
		EmailVerified     bool     `json:"email_verified"`
		Roles             []string `json:"roles"`
		AuthTime          int64    `json:"auth_time"`
	}
	if err := idt.Claims(&c); err != nil {
		return s, fmt.Errorf("parse id token claims: %w", err)
	}

	u := &User{
		Subject:       idt.Subject,
		Username:      c.PreferredUsername,
		Name:          c.Name,
		Email:         c.Email,
		EmailVerified: c.EmailVerified,
		Roles:         appRoles(c.Roles),
		AuthTime:      time.Unix(c.AuthTime, 0),
	}
	if c.AuthTime == 0 && s.User != nil {
		u.AuthTime = s.User.AuthTime
	}

	s.User = u
	s.IDToken = raw
	s.TokenExpiry = idt.Expiry
	if tok.RefreshToken != "" {
		s.RefreshToken = tok.RefreshToken
	}
	s.Expires = time.Now().Add(refreshLifetime(tok))
	return s, nil
}

func refreshLifetime(tok *oauth2.Token) time.Duration {
	switch v := tok.Extra("refresh_expires_in").(type) {
	case float64:
		if v > 0 {
			return time.Duration(v) * time.Second
		}
	}
	return 30 * time.Minute
}

func appRoles(roles []string) []string {
	var out []string
	for _, r := range roles {
		if r == "offline_access" || r == "uma_authorization" || strings.HasPrefix(r, "default-roles-") {
			continue
		}
		out = append(out, r)
	}
	return out
}

func clearUser(s Session) Session {
	s.User, s.IDToken, s.RefreshToken, s.TokenExpiry = nil, "", "", time.Time{}
	s.Expires = time.Now().Add(anonymousTTL)
	return s
}

func safeNext(next string) string {
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.HasPrefix(next, "/\\") {
		return ""
	}
	return next
}
