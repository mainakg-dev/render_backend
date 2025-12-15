package auth_s

import (
	"context"

	"github.com/mainakg-dev/renderx/db/sqlc"
)

type Service struct {
	q *sqlc.Queries
}

func New(q *sqlc.Queries) *Service {
	return &Service{q: q}
}

func (s *Service) GetByEmail(ctx context.Context, email string) (sqlc.User, error) {
	return s.q.GetUserByEmail(ctx, email)
}
