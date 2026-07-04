package supplier

import "github.com/dujiao-next/internal/provider"

// Handler contains supplier portal handlers.
type Handler struct {
	*provider.Container
}

// New creates a supplier portal handler.
func New(c *provider.Container) *Handler {
	return &Handler{Container: c}
}
