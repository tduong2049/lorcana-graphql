package service

import (
	"context"

	"github.com/tduong2049/lorcana-graphql/internal/graph/model"
)

func (svc *Service) GetLocations(ctx context.Context, filter *model.LocationsFilter) ([]*model.Location, error) {
	return nil, ErrNotImplemented
}

func (svc *Service) GetLocationClassifications(ctx context.Context, locationID uint) ([]model.Classification, error) {
	return nil, ErrNotImplemented
}

func (svc *Service) GetLocationAbilities(ctx context.Context, locationID uint) ([]*model.Ability, error) {
	return nil, ErrNotImplemented
}
