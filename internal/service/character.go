package service

import (
	"context"
	"fmt"

	"github.com/tduong2049/lorcana-graphql/internal/db"
	"github.com/tduong2049/lorcana-graphql/internal/graph/model"
)

func (svc *Service) GetCharacters(ctx context.Context, filter *model.CharactersFilter) ([]*model.Character, error) {
	var characters []*db.Character
	query := svc.buildCharactersQuery(ctx, filter)
	if err := query.
		Order("characters.set, characters.number").
		Find(&characters).Error; err != nil {
		return nil, fmt.Errorf("failed to get characters: %w", err)
	}

	return toGraphCharacters(characters), nil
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
	character := db.Character{ID: characterID}
	var abilities []*db.Ability
	if err := svc.db.
		WithContext(ctx).
		Model(&character).
		Order("abilities.id").
		Association("Abilities").
		Find(&abilities); err != nil {
		return nil, fmt.Errorf("failed to get character's abilities: %w", err)
	}

	return toGraphAbilities(abilities), nil
}
