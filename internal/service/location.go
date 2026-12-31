package service

import (
	"context"
	"fmt"

	"github.com/tduong2049/lorcana-graphql/internal/db"
	"github.com/tduong2049/lorcana-graphql/internal/graph/model"
)

func (svc *Service) GetLocations(ctx context.Context, filter *model.LocationsFilter) ([]*model.Location, error) {
	var locations []*db.Location
	query := svc.buildLocationsQuery(ctx, filter)
	if err := query.
		Order("locations.set, locations.number").
		Find(&locations).Error; err != nil {
		return nil, fmt.Errorf("failed to get locations: %w", err)
	}

	return toGraphLocations(locations), nil
}

func (svc *Service) GetLocationClassifications(ctx context.Context, locationID uint) ([]model.Classification, error) {
	var locationClassifications []*db.LocationClassification
	if err := svc.db.
		WithContext(ctx).
		Order("classification").
		Where("location_id = ?", locationID).
		Find(&locationClassifications).Error; err != nil {
		return nil, fmt.Errorf("failed to get location's classifications: %w", err)
	}

	classifications := make([]model.Classification, len(locationClassifications))
	for i := range locationClassifications {
		classifications[i] = locationClassifications[i].Classification
	}

	return classifications, nil
}

func (svc *Service) GetLocationAbilities(ctx context.Context, locationID uint) ([]*model.Ability, error) {
	location := db.Location{ID: locationID}
	var abilities []*db.Ability
	if err := svc.db.
		WithContext(ctx).
		Model(&location).
		Order("abilities.id").
		Association("Abilities").
		Find(&abilities); err != nil {
		return nil, fmt.Errorf("failed to get location's abilities: %w", err)
	}

	return toGraphAbilities(abilities), nil
}
