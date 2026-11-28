package admin

import (
	admin2 "hw-5/internal/web/presenters/admin"
	"log/slog"
	"net/http"
)

type source interface {
	Admin(r *http.Request) (admin2.Data, error)
}

type Handler struct {
	src source
}

func New(src source) *Handler {
	return &Handler{src: src}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	d, err := h.src.Admin(r)
	if err != nil {
		slog.ErrorContext(r.Context(), "load admin data", "err", err)
		http.Error(w, "Не удалось загрузить список пользователей, попробуйте позже", http.StatusInternalServerError)
		return
	}
	_ = admin2.Page(d).Render(r.Context(), w)
}
