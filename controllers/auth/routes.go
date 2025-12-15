package auth_c

import "github.com/go-chi/chi/v5"

func Routes(c *Controller) chi.Router {
	r := chi.NewRouter()

	r.Get("/{email}", c.GetByEmail)

	return r
}
