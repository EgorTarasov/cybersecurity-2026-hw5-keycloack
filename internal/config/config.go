package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

type Config struct {
	Addr string

	AppURL       string
	APIURL       string
	CookieDomain string

	OIDCIssuer       string
	OIDCInternalURL  string
	OIDCClientID     string
	OIDCClientSecret string

	KeycloakAdminURL string
}

func FromEnv() (Config, error) {
	c := Config{
		Addr:             ":" + env("PORT", "8080"),
		AppURL:           strings.TrimRight(env("APP_URL", "https://tainik.test"), "/"),
		APIURL:           strings.TrimRight(env("API_URL", "https://api.tainik.test"), "/"),
		OIDCIssuer:       strings.TrimRight(env("OIDC_ISSUER", "https://auth.tainik.test/realms/app"), "/"),
		OIDCInternalURL:  strings.TrimRight(env("OIDC_INTERNAL_URL", "http://keycloak:8080/realms/app"), "/"),
		OIDCClientID:     env("OIDC_CLIENT_ID", "tainik"),
		OIDCClientSecret: os.Getenv("OIDC_CLIENT_SECRET"),
		KeycloakAdminURL: strings.TrimRight(env("KEYCLOAK_ADMIN_URL", "http://keycloak:8080/admin/realms/app"), "/"),
	}
	if c.OIDCClientSecret == "" {
		return c, fmt.Errorf("OIDC_CLIENT_SECRET is required")
	}
	app, err := url.Parse(c.AppURL)
	if err != nil || app.Hostname() == "" {
		return c, fmt.Errorf("APP_URL %q is not a valid URL", c.AppURL)
	}
	c.CookieDomain = env("COOKIE_DOMAIN", app.Hostname())
	return c, nil
}

func (c Config) APIHost() string {
	u, err := url.Parse(c.APIURL)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

func (c Config) KeycloakPublicURL() string {
	return strings.TrimSuffix(c.OIDCIssuer, "/realms/app")
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
