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
	result := query.Find(&actions)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to get actions: %w", result.Error)
	}

	return toGraphActions(actions), nil
}

func (svc *Service) GetActionClassifications(ctx context.Context, actionID uint) ([]model.Classification, error) {
	var actionClassifications []*db.ActionClassification
	result := svc.db.
		WithContext(ctx).
		Order("classifications desc").
		Where("action_id = ?", actionID).
		Find(&actionClassifications)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to get action classifications: %w", result.Error)
	}

	classifications := make([]model.Classification, len(actionClassifications))
	for i := range actionClassifications {
		classifications[i] = actionClassifications[i].Classification
	}

	return classifications, nil
}

func (svc *Service) GetActionAbilities(ctx context.Context, actionID uint) ([]*model.Ability, error) {
	return nil, ErrNotImplemented
}
