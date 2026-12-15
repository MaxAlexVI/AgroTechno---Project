package main

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/handler"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/middleware"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
)

func newRouter(
	log *slog.Logger,
	sessions middleware.SessionResolver,
	health *handler.HealthHandler,
	authH *handler.AuthHandler,
	refs *handler.ReferenceHandler,
	tasks *handler.TaskHandler,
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
		r.Use(middleware.CSRF)
		r.Get("/api/auth/me", authH.Me)
		r.Get("/api/references", refs.List)
		r.Post("/api/auth/logout", authH.Logout)

		r.Get("/api/tasks", tasks.List)
		r.Get("/api/tasks/{id}", tasks.Get)

		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireRole(models.RoleManager))
			r.Post("/api/tasks", tasks.Create)
			r.Put("/api/tasks/{id}", tasks.Update)
			r.Post("/api/tasks/{id}/approve", tasks.Approve)
			r.Post("/api/tasks/{id}/cancel", tasks.Cancel)
			r.Get("/api/summary", tasks.Summary)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireRole(models.RoleWorker))
			r.Post("/api/tasks/{id}/assignments/start", tasks.Start)
			r.Post("/api/tasks/{id}/assignments/complete", tasks.Complete)
		})
	})

	return r
}
