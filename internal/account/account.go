package account

import (
	"errors"
	"net/http"

	"hw-5/internal/auth"
	"hw-5/internal/web/presenters/admin"
	"hw-5/internal/web/presenters/profile"
)

type Source struct {
	KeycloakURL string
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
	}, nil
}

func (s Source) Admin(r *http.Request) (admin.Data, error) {
	return admin.Data{KeycloakConsole: s.KeycloakURL + "/admin/master/console/#/app/users"}, nil
}
