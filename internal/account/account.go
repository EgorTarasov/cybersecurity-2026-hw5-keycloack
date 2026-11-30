package account

import (
	"errors"
	"fmt"
	"net/http"
	"slices"

	"hw-5/internal/auth"
	"hw-5/internal/keycloak"
	"hw-5/internal/web/presenters/admin"
	"hw-5/internal/web/presenters/profile"
)

type Source struct {
	KeycloakURL string
	APIURL      string
	Keycloak    *keycloak.Admin
}

func (s Source) Profile(r *http.Request) (profile.Data, error) {
	sess := auth.SessionFrom(r.Context())
	u := sess.User
	if u == nil {
		return profile.Data{}, errors.New("profile requested without user")
	}
	return profile.Data{
		Username:       u.Username,
		FullName:       u.Name,
		Email:          u.Email,
		EmailVerified:  u.EmailVerified,
		Roles:          u.Roles,
		SessionStarted: u.AuthTime,
		SessionExpires: sess.Expires,
		AccountURL:     s.KeycloakURL + "/realms/app/account",
		APIURL:         s.APIURL,
	}, nil
}

func (s Source) Admin(r *http.Request) (admin.Data, error) {
	ctx := r.Context()
	users, err := s.Keycloak.Users(ctx)
	if err != nil {
		return admin.Data{}, fmt.Errorf("list users: %w", err)
	}
	admins, err := s.Keycloak.RoleMembers(ctx, "admin")
	if err != nil {
		return admin.Data{}, fmt.Errorf("list admins: %w", err)
	}

	slices.SortFunc(users, func(a, b keycloak.User) int { return b.CreatedAt.Compare(a.CreatedAt) })
	out := admin.Data{KeycloakConsole: s.KeycloakURL + "/admin/master/console/#/app/users"}
	for _, u := range users {
		roles := []string{"user"}
		if admins[u.ID] {
			roles = append(roles, "admin")
		}
		out.Users = append(out.Users, admin.User{
			Username:  u.Username,
			Email:     u.Email,
			Roles:     roles,
			Enabled:   u.Enabled,
			CreatedAt: u.CreatedAt,
		})
	}
	return out, nil
}
