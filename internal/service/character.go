package service

import (
	"context"

	"github.com/tduong2049/lorcana-graphql/internal/graph/model"
)

func (svc *Service) GetCharacters(ctx context.Context, filter *model.CharactersFilter) ([]*model.Character, error) {
	return nil, ErrNotImplemented
}

func (svc *Service) GetCharacterClassifications(ctx context.Context, characterID uint) ([]model.Classification, error) {
	return nil, ErrNotImplemented
}

func (svc *Service) GetCharacterAbilities(ctx context.Context, characterID uint) ([]*model.Ability, error) {
	return nil, ErrNotImplemented
}
