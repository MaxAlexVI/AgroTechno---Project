package main

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/handler"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/middleware"
)

func newRouter(
	log *slog.Logger,
	sessions middleware.SessionResolver,
	health *handler.HealthHandler,
	authH *handler.AuthHandler,
	refs *handler.ReferenceHandler,
) http.Handler {
	r := chi.NewRouter()
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.Recover(log))
	r.Use(middleware.RequestLogger(log))
	r.NotFound(handler.NotFound)
	r.MethodNotAllowed(handler.MethodNotAllowed)

	r.Get("/api/health", health.Get)
	r.Post("/api/auth/login", authH.Login)

	r.Group(func(r chi.Router) {
		r.Use(middleware.Authenticate(log, sessions))
		r.Get("/api/auth/me", authH.Me)
		r.Get("/api/references", refs.List)
		r.With(middleware.CSRF).Post("/api/auth/logout", authH.Logout)
	})

	return r
}
