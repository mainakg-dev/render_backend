package auth_c

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mainakg-dev/renderx/helper"
	auth_s "github.com/mainakg-dev/renderx/services/auth"
)

type UserResponse struct {
	ID    pgtype.UUID `json:"id"`
	Email string      `json:"email"`
}

type Controller struct {
	service *auth_s.Service
}

func New(service *auth_s.Service) *Controller {
	return &Controller{service: service}
}

func (c *Controller) GetByEmail(w http.ResponseWriter, r *http.Request) {

	email := chi.URLParam(r, "email")

	user, err := c.service.GetByEmail(r.Context(), email)
	if err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	resp := UserResponse{
		ID:    user.ID,
		Email: user.Email,
	}

	helper.JSON(w, http.StatusOK, resp)
}
