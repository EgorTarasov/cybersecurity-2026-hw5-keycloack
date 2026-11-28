package landing

import (
	"context"
	"io"
	"net/http"
)

type page interface {
	Render(ctx context.Context, w io.Writer) error
}

type Handler struct {
	page page
}

func New(page page) *Handler {
	return &Handler{
		page: page,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_ = h.page.Render(ctx, w)
}
