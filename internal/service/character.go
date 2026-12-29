package service

import (
	"context"
	"fmt"

	"github.com/tduong2049/lorcana-graphql/internal/db"
	"github.com/tduong2049/lorcana-graphql/internal/graph/model"
)

func (svc *Service) GetCharacters(ctx context.Context, filter *model.CharactersFilter) ([]*model.Character, error) {
	return nil, ErrNotImplemented
}

func (svc *Service) GetCharacterClassifications(ctx context.Context, characterID uint) ([]model.Classification, error) {
	var characterClassifications []*db.CharacterClassification
	if err := svc.db.
		WithContext(ctx).
		Order("classification").
		Where("character_id = ?", characterID).
		Find(&characterClassifications).Error; err != nil {
		return nil, fmt.Errorf("failed to get character's classifications: %w", err)
	}

	classifications := make([]model.Classification, len(characterClassifications))
	for i := range characterClassifications {
		classifications[i] = characterClassifications[i].Classification
	}

	return classifications, nil
}

func (svc *Service) GetCharacterAbilities(ctx context.Context, characterID uint) ([]*model.Ability, error) {
	return nil, ErrNotImplemented
}
