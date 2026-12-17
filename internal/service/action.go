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
		return nil, fmt.Errorf("failed to get actions: %v", result.Error)
	}

	return toGraphActions(actions), nil
}

func (s *Service) GetActionClassifications(ctx context.Context, actionID uint) ([]model.Classification, error) {
	return nil, ErrNotImplemented
}

func (s *Service) GetActionAbilities(ctx context.Context, actionID uint) ([]*model.Ability, error) {
	return nil, ErrNotImplemented
}
