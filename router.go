package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	auth_c "github.com/mainakg-dev/renderx/controllers/auth"
	"github.com/mainakg-dev/renderx/db/sqlc"
	auth_s "github.com/mainakg-dev/renderx/services/auth"
)

func NewRouter(q *sqlc.Queries) http.Handler {
	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Use(middleware.Logger)

	authService := auth_s.New(q)
	authController := auth_c.New(authService)

	r.Mount("/auth", auth_c.Routes(authController))

	return r
}
