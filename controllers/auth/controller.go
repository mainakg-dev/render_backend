package auth_c

import (
	"fmt"
	"net/http"
	"os"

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

func (c *Controller) GitHubLogin(w http.ResponseWriter, r *http.Request) {
	url := fmt.Sprintf(
		"https://github.com/login/oauth/authorize?client_id=%s&scope=repo user",
		os.Getenv("GITHUB_CLIENT_ID"),
	)

	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func (c *Controller) GitHubCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		helper.JSON(w, 400, map[string]string{"error": "missing code"})
		return
	}

	user, err := c.service.LoginWithGitHub(r.Context(), code)
	if err != nil {
		helper.JSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	helper.JSON(w, 200, user)
}
