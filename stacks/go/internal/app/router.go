// Package app configures the HTTP router and middleware.
package app

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/aeef-ai/aeef-transform-go/internal/health"
	"github.com/aeef-ai/aeef-transform-go/internal/middleware"
	"github.com/aeef-ai/aeef-transform-go/internal/routes"
	"github.com/aeef-ai/aeef-transform-go/internal/services"
)

// NewRouter creates and configures the Chi router with all middleware and routes.
func NewRouter(logger *slog.Logger) http.Handler {
	r := chi.NewRouter()

	// Middleware stack.
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.RequestID)
	r.Use(middleware.NewRateLimiter(100, 15*60).Handler)
	r.Use(middleware.SecurityHeaders)

	// Health routes.
	r.Route("/health", health.Routes)

	// API routes.
	itemService := services.NewItemService()
	itemHandler := routes.NewItemHandler(itemService)
	r.Route("/api/items", itemHandler.Routes)

	return r
}
