package service

import (
	"context"
	"fmt"

	"github.com/tduong2049/lorcana-graphql/internal/db"
	"github.com/tduong2049/lorcana-graphql/internal/graph/model"
)

func (svc *Service) GetActions(ctx context.Context, filter *model.ActionsFilter) ([]*model.Action, error) {
	var actions []*db.Action
	query := svc.buildActionsQuery(ctx, filter)
	if err := query.
		Order("actions.set, actions.number").
		Find(&actions).Error; err != nil {
		return nil, fmt.Errorf("failed to get actions: %w", err)
	}

	return toGraphActions(actions), nil
}

func (svc *Service) GetActionClassifications(ctx context.Context, actionID uint) ([]model.Classification, error) {
	var actionClassifications []*db.ActionClassification
	if err := svc.db.
		WithContext(ctx).
		Order("classification").
		Where("action_id = ?", actionID).
		Find(&actionClassifications).Error; err != nil {
		return nil, fmt.Errorf("failed to get action's classifications: %w", err)
	}

	classifications := make([]model.Classification, len(actionClassifications))
	for i := range actionClassifications {
		classifications[i] = actionClassifications[i].Classification
	}

	return classifications, nil
}

func (svc *Service) GetActionAbilities(ctx context.Context, actionID uint) ([]*model.Ability, error) {
	action := db.Action{ID: actionID}
	var abilities []*db.Ability
	if err := svc.db.
		WithContext(ctx).
		Model(&action).
		Order("abilities.id").
		Association("Abilities").
		Find(&abilities); err != nil {
		return nil, fmt.Errorf("failed to get action's abilities: %w", err)
	}

	return toGraphAbilities(abilities), nil
}
