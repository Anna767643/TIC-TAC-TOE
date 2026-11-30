package domain

import (
	"context"
	uuid "github.com/google/uuid"
)

func (s *gameService) GetHistory(ctx context.Context, uuidUser uuid.UUID) ([]Game, error) {
	return s.repo.GetHistory(ctx, uuidUser)
}
