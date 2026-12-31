package service

import (
	"context"

	"github.com/tduong2049/lorcana-graphql/internal/db"
	"github.com/tduong2049/lorcana-graphql/internal/graph/model"
	"gorm.io/gorm"
)

func (svc *Service) buildCharactersQuery(ctx context.Context, filter *model.CharactersFilter) *gorm.DB {
	tx := svc.db.WithContext(ctx)
	if filter == nil {
		return tx
	}

	if len(filter.Ids) > 0 {
		tx = tx.Where("characters.id IN ?", filter.Ids)
	}

	if len(filter.Names) > 0 {
		tx = tx.Where("characters.name IN ?", filter.Names)
	}

	if len(filter.Costs) > 0 {
		tx = tx.Where("characters.cost IN ?", filter.Costs)
	}

	if filter.Inkwell != nil {
		tx = tx.Where("characters.inkwell = ?", *filter.Inkwell)
	}

	if len(filter.Inks) > 0 {
		tx = tx.Where("characters.ink IN ?", filter.Inks)
	}

	if len(filter.Rarities) > 0 {
		tx = tx.Where("characters.rarity IN ?", filter.Rarities)
	}

	if len(filter.Sets) > 0 {
		tx = tx.Where("characters.set IN ?", filter.Sets)
	}

	if len(filter.Versions) > 0 {
		tx = tx.Where("characters.version IN ?", filter.Versions)
	}

	if len(filter.Strengths) > 0 {
		tx = tx.Where("characters.strength IN ?", filter.Strengths)
	}

	if len(filter.Willpower) > 0 {
		tx = tx.Where("characters.willpower IN ?", filter.Willpower)
	}

	if len(filter.LoreValues) > 0 {
		tx = tx.Where("characters.lore_value IN ?", filter.LoreValues)
	}

	if len(filter.Classifications) > 0 {
		// Subquery that will return ids of characters associated with the
		// matching classifications
		characterIDsSubQuery := svc.db.
			Model(&db.CharacterClassification{}).
			Select("character_id").
			Where("classification IN ?", filter.Classifications)

		tx = tx.Where("characters.id IN (?)", characterIDsSubQuery)
	}

	if filter.Abilities != nil {
		// Subquery that will return ids of filtered abilities
		abilityIDsSubQuery := svc.buildAbilitiesQuery(ctx, filter.Abilities).
			Model(&db.Ability{}).
			Select("abilities.id")

		// Subquery that will return ids of characters associated with the
		// matching abilities.
		characterIDsSubQuery := svc.db.
			Table("character_abilities").
			Select("character_id").
			Where("ability_id IN (?)", abilityIDsSubQuery)

		tx = tx.Where("characters.id IN (?)", characterIDsSubQuery)
	}

	return tx
}

func (svc *Service) buildActionsQuery(ctx context.Context, filter *model.ActionsFilter) *gorm.DB {
	tx := svc.db.WithContext(ctx)
	if filter == nil {
		return tx
	}

	if len(filter.Ids) > 0 {
		tx = tx.Where("actions.id IN ?", filter.Ids)
	}

	if len(filter.Names) > 0 {
		tx = tx.Where("actions.name IN ?", filter.Names)
	}

	if len(filter.Costs) > 0 {
		tx = tx.Where("actions.cost IN ?", filter.Costs)
	}

	if filter.Inkwell != nil {
		tx = tx.Where("actions.inkwell = ?", *filter.Inkwell)
	}

	if len(filter.Inks) > 0 {
		tx = tx.Where("actions.ink IN ?", filter.Inks)
	}

	if len(filter.Rarities) > 0 {
		tx = tx.Where("actions.rarity IN ?", filter.Rarities)
	}

	if len(filter.Sets) > 0 {
		tx = tx.Where("actions.set IN ?", filter.Sets)
	}

	if len(filter.Classifications) > 0 {
		// Subquery that will return ids of actions associated with the
		// matching classifications
		actionIDsSubQuery := svc.db.
			Model(&db.ActionClassification{}).
			Select("action_id").
			Where("classification IN ?", filter.Classifications)

		tx = tx.Where("actions.id IN (?)", actionIDsSubQuery)
	}

	if filter.Abilities != nil {
		// Subquery that will return ids of filtered abilities
		abilityIDsSubQuery := svc.buildAbilitiesQuery(ctx, filter.Abilities).
			Model(&db.Ability{}).
			Select("abilities.id")

		// Subquery that will return ids of actions associated with the
		// matching abilities.
		actionIDsSubQuery := svc.db.
			Table("action_abilities").
			Select("action_id").
			Where("ability_id IN (?)", abilityIDsSubQuery)

		tx = tx.Where("actions.id IN (?)", actionIDsSubQuery)
	}

	return tx
}

func (svc *Service) buildAbilitiesQuery(ctx context.Context, filter *model.AbilitiesFilter) *gorm.DB {
	tx := svc.db.WithContext(ctx)
	if filter == nil {
		return tx
	}

	if len(filter.Ids) > 0 {
		tx = tx.Where("abilities.id IN ?", filter.Ids)
	}

	if filter.NameContains != nil {
		param := "%" + *filter.NameContains + "%"
		tx = tx.Where("abilities.name ILIKE ?", param)
	}

	if filter.EffectContains != nil {
		param := "%" + *filter.EffectContains + "%"
		tx = tx.Where("abilities.effect ILIKE ?", param)
	}

	if filter.Keyword != nil {
		tx = tx.Where("abilities.keyword = ?", *filter.Keyword)
	}

	return tx
}
