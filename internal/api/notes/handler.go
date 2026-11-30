package notes

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"

	"hw-5/internal/api"
	"hw-5/internal/auth"
	"hw-5/internal/notes"
)

const maxTextLen = 1000

func List(store *notes.Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := auth.SessionFrom(r.Context()).User
		api.JSON(w, http.StatusOK, store.List(u.Subject))
	})
}

func Create(store *notes.Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Text string `json:"text"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
			api.Error(w, http.StatusBadRequest, "Не удалось прочитать заметку")
			return
		}
		text := strings.TrimSpace(req.Text)
		switch {
		case text == "":
			api.Error(w, http.StatusUnprocessableEntity, "Заметка пустая")
			return
		case utf8.RuneCountInString(text) > maxTextLen:
			api.Error(w, http.StatusUnprocessableEntity, "Заметка длиннее 1000 символов")
			return
		}
		u := auth.SessionFrom(r.Context()).User
		api.JSON(w, http.StatusCreated, store.Add(u.Subject, text))
	})
}
