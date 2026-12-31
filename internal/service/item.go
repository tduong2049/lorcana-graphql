package service

import (
	"context"
	"fmt"

	"github.com/tduong2049/lorcana-graphql/internal/db"
	"github.com/tduong2049/lorcana-graphql/internal/graph/model"
)

func (svc *Service) GetItems(ctx context.Context, filter *model.ItemsFilter) ([]*model.Item, error) {
	var items []*db.Item
	query := svc.buildItemsQuery(ctx, filter)
	if err := query.
		Order("items.set, items.number").
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("failed to get items: %w", err)
	}

	return toGraphItems(items), nil
}

func (svc *Service) GetItemClassifications(ctx context.Context, itemID uint) ([]model.Classification, error) {
	var itemClassifications []*db.ItemClassification
	if err := svc.db.
		WithContext(ctx).
		Order("classification").
		Where("item_id = ?", itemID).
		Find(&itemClassifications).Error; err != nil {
		return nil, fmt.Errorf("failed to get item's classifications: %w", err)
	}

	classifications := make([]model.Classification, len(itemClassifications))
	for i := range itemClassifications {
		classifications[i] = itemClassifications[i].Classification
	}

	return classifications, nil
}

func (svc *Service) GetItemAbilities(ctx context.Context, itemID uint) ([]*model.Ability, error) {
	item := db.Item{ID: itemID}
	var abilities []*db.Ability
	if err := svc.db.
		WithContext(ctx).
		Model(&item).
		Order("abilities.id").
		Association("Abilities").
		Find(&abilities); err != nil {
		return nil, fmt.Errorf("failed to get item's abilities: %w", err)
	}

	return toGraphAbilities(abilities), nil
}
