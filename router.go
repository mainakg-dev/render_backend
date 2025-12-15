package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	auth_c "github.com/mainakg-dev/renderx/controllers/auth"
	"github.com/mainakg-dev/renderx/db/sqlc"
	auth_s "github.com/mainakg-dev/renderx/services/auth"
)

func NewRouter(q *sqlc.Queries) http.Handler {
	r := chi.NewRouter()

	userService := auth_s.New(q)
	userController := auth_c.New(userService)

	return r
}
