package auth_s

import (
	"context"

	"github.com/mainakg-dev/renderx/db/sqlc"
	"github.com/mainakg-dev/renderx/internal"
)

type Service struct {
	q      *sqlc.Queries
	github *internal.Client
	user *auth_s.
}

func New(q *sqlc.Queries) *Service {
	return &Service{q: q}
}

func (s *Service) GetByEmail(ctx context.Context, email string) (sqlc.User, error) {
	return s.q.GetUserByEmail(ctx, email)
}

func (s *Service) LoginWithGitHub(ctx context.Context, code string) (*sqlc.User, error) {
	token, err := s.github.ExchangeCode(ctx, code)
	if err != nil {
		return nil, err
	}

	ghUser, err := s.github.GetUser(ctx, token)
	if err != nil {
		return nil, err
	}

	user, err := s.users.UpsertGitHubUser(ctx, ghUser, token)
	if err != nil {
		return nil, err
	}

	repos, err := s.github.GetRepos(ctx, token)
	if err != nil {
		return nil, err
	}

	// store repos async if large
	go s.users.SyncRepos(ctx, user.ID, repos)

	return user, nil
}
