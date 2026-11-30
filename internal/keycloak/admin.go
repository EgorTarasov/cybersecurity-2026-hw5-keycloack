package keycloak

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/oauth2/clientcredentials"
)

type User struct {
	ID        string
	Username  string
	Email     string
	FirstName string
	LastName  string
	Enabled   bool
	CreatedAt time.Time
}

type Admin struct {
	baseURL string
	http    *http.Client
}

func NewAdmin(adminURL, tokenURL, clientID, clientSecret string) *Admin {
	cc := clientcredentials.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		TokenURL:     tokenURL,
		Scopes:       []string{"kc-admin-api"},
	}
	client := cc.Client(context.Background())
	client.Timeout = 10 * time.Second
	return &Admin{baseURL: adminURL, http: client}
}

func (a *Admin) Users(ctx context.Context) ([]User, error) {
	var raw []struct {
		ID               string `json:"id"`
		Username         string `json:"username"`
		Email            string `json:"email"`
		FirstName        string `json:"firstName"`
		LastName         string `json:"lastName"`
		Enabled          bool   `json:"enabled"`
		CreatedTimestamp int64  `json:"createdTimestamp"`
	}
	if err := a.get(ctx, "/users", url.Values{"max": {"500"}, "briefRepresentation": {"true"}}, &raw); err != nil {
		return nil, err
	}
	users := make([]User, 0, len(raw))
	for _, u := range raw {
		users = append(users, User{
			ID:        u.ID,
			Username:  u.Username,
			Email:     u.Email,
			FirstName: u.FirstName,
			LastName:  u.LastName,
			Enabled:   u.Enabled,
			CreatedAt: time.UnixMilli(u.CreatedTimestamp),
		})
	}
	return users, nil
}

func (a *Admin) RoleMembers(ctx context.Context, role string) (map[string]bool, error) {
	var raw []struct {
		ID string `json:"id"`
	}
	if err := a.get(ctx, "/roles/"+url.PathEscape(role)+"/users", url.Values{"max": {"500"}}, &raw); err != nil {
		return nil, err
	}
	ids := make(map[string]bool, len(raw))
	for _, u := range raw {
		ids[u.ID] = true
	}
	return ids, nil
}

func (a *Admin) get(ctx context.Context, path string, q url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.baseURL+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := a.http.Do(req)
	if err != nil {
		return fmt.Errorf("keycloak admin %s: %w", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("keycloak admin %s: status %d", path, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("keycloak admin %s: decode: %w", path, err)
	}
	return nil
}
