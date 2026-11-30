package me

import (
	"net/http"

	"hw-5/internal/api"
	"hw-5/internal/auth"
)

type response struct {
	Username string   `json:"username"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Roles    []string `json:"roles"`
}

func Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := auth.SessionFrom(r.Context()).User
		api.JSON(w, http.StatusOK, response{Username: u.Username, Name: u.Name, Email: u.Email, Roles: u.Roles})
	})
}
