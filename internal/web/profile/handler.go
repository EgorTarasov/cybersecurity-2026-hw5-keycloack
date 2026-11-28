package profile

import (
	profile2 "hw-5/internal/web/presenters/profile"
	"log/slog"
	"net/http"
)

type source interface {
	Profile(r *http.Request) (profile2.Data, error)
}

type Handler struct {
	src source
}

func New(src source) *Handler {
	return &Handler{src: src}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	d, err := h.src.Profile(r)
	if err != nil {
		slog.ErrorContext(r.Context(), "load profile", "err", err)
		http.Error(w, "Не удалось загрузить кабинет, попробуйте позже", http.StatusInternalServerError)
		return
	}
	_ = profile2.Page(d).Render(r.Context(), w)
}
