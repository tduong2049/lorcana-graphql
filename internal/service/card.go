package service

import (
	"context"

	"github.com/tduong2049/lorcana-graphql/internal/graph/model"
)

func (svc *Service) GetCards(ctx context.Context, filter *model.CardsFilter) ([]model.Card, error) {
	return nil, ErrNotImplemented
}
