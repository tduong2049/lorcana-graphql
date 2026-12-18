package service

import (
	"context"

	"github.com/tduong2049/lorcana-graphql/internal/graph/model"
)

func (svc *Service) GetItems(ctx context.Context, filter *model.ItemsFilter) ([]*model.Item, error) {
	return nil, ErrNotImplemented
}

func (s *Service) GetItemClassifications(ctx context.Context, itemID uint) ([]model.Classification, error) {
	return nil, ErrNotImplemented
}

func (s *Service) GetItemAbilities(ctx context.Context, itemID uint) ([]*model.Ability, error) {
	return nil, ErrNotImplemented
}
