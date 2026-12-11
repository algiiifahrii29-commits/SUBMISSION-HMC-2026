package router

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"taskflow-api/internal/domain"
	"taskflow-api/internal/handler"
	"taskflow-api/internal/middleware"
	"taskflow-api/internal/pkg/jwtutil"
	"taskflow-api/internal/pkg/response"
)

// Handlers mengelompokkan seluruh handler agar signature NewRouter tetap ringkas.
type Handlers struct {
	Auth     *handler.AuthHandler
	Category *handler.CategoryHandler
	Project  *handler.ProjectHandler
	Task     *handler.TaskHandler
	Comment  *handler.CommentHandler
}

// New membangun Chi router beserta middleware global, route publik, dan route terproteksi JWT.
func New(jwtManager *jwtutil.Manager, h Handlers) http.Handler {
	r := chi.NewRouter()

	// Global middleware bawaan Chi
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(30 * time.Second))

	// Custom 404 & 405 response agar tetap konsisten berformat JSON
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusNotFound, "endpoint tidak ditemukan")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusMethodNotAllowed, "method HTTP tidak diizinkan")
	})

	// Health check endpoint (publik)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		response.Success(w, http.StatusOK, "TaskFlow API berjalan normal", map[string]string{
			"status": "ok",
		})
	})

	r.Route("/api/v1", func(r chi.Router) {
		// Auth endpoints (publik)
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", h.Auth.Register)
			r.Post("/login", h.Auth.Login)

			// Endpoint profil membutuhkan JWT valid
			r.Group(func(r chi.Router) {
				r.Use(middleware.Authenticate(jwtManager))
				r.Get("/me", h.Auth.Me)
			})
		})

		// Protected routes (semua endpoint di bawah ini wajib menyertakan Bearer Token)
		r.Group(func(r chi.Router) {
			r.Use(middleware.Authenticate(jwtManager))

			// Categories: semua user login bisa melihat; hanya Admin yang bisa ubah
			r.Route("/categories", func(r chi.Router) {
				r.Get("/", h.Category.List)
				r.Get("/{categoryID}", h.Category.GetByID)

				r.Group(func(r chi.Router) {
					r.Use(middleware.RequireRole(domain.RoleAdmin))
					r.Post("/", h.Category.Create)
					r.Put("/{categoryID}", h.Category.Update)
					r.Delete("/{categoryID}", h.Category.Delete)
				})
			})

			// Projects & nested Tasks
			r.Route("/projects", func(r chi.Router) {
				r.Get("/", h.Project.List)
				r.Post("/", h.Project.Create)

				r.Route("/{projectID}", func(r chi.Router) {
					r.Get("/", h.Project.GetByID)
					r.Put("/", h.Project.Update)
					r.Delete("/", h.Project.Delete)

					// Nested route: /api/v1/projects/{projectID}/tasks
					r.Get("/tasks", h.Task.ListByProject)
					r.Post("/tasks", h.Task.Create)
				})
			})

			// Tasks & nested Comments
			r.Route("/tasks/{taskID}", func(r chi.Router) {
				r.Get("/", h.Task.GetByID)
				r.Put("/", h.Task.Update)
				r.Delete("/", h.Task.Delete)

				r.Get("/comments", h.Comment.ListByTask)
				r.Post("/comments", h.Comment.Create)
			})

			// Comments direct edit/delete
			r.Route("/comments/{commentID}", func(r chi.Router) {
				r.Put("/", h.Comment.Update)
				r.Delete("/", h.Comment.Delete)
			})
		})
	})

	return r
}
