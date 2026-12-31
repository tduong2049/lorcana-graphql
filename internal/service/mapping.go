package service

import (
	"github.com/tduong2049/lorcana-graphql/internal/db"
	"github.com/tduong2049/lorcana-graphql/internal/graph/model"
)

func toGraphCharacters(dbCharacters []*db.Character) []*model.Character {
	graphCharacters := make([]*model.Character, len(dbCharacters))
	for i := range dbCharacters {
		graphCharacters[i] = &model.Character{
			ID:        dbCharacters[i].ID,
			Code:      dbCharacters[i].Code,
			Name:      dbCharacters[i].Name,
			Version:   dbCharacters[i].Version,
			Cost:      int32(dbCharacters[i].Cost),
			Inkwell:   dbCharacters[i].Inkwell,
			Ink:       dbCharacters[i].Ink,
			Strength:  int32(dbCharacters[i].Strength),
			Willpower: int32(dbCharacters[i].Willpower),
			LoreValue: int32(dbCharacters[i].LoreValue),
			Rarity:    dbCharacters[i].Rarity,
			Set:       int32(dbCharacters[i].Set),
			Number:    int32(dbCharacters[i].Number),
		}
	}

	return graphCharacters
}

func toGraphActions(dbActions []*db.Action) []*model.Action {
	graphActions := make([]*model.Action, len(dbActions))
	for i := range dbActions {
		graphActions[i] = &model.Action{
			ID:      dbActions[i].ID,
			Code:    dbActions[i].Code,
			Name:    dbActions[i].Name,
			Cost:    int32(dbActions[i].Cost),
			Inkwell: dbActions[i].Inkwell,
			Ink:     dbActions[i].Ink,
			Rarity:  dbActions[i].Rarity,
			Set:     int32(dbActions[i].Set),
			Number:  int32(dbActions[i].Number),
		}
	}

	return graphActions
}

func toGraphAbilities(dbAbilities []*db.Ability) []*model.Ability {
	graphAbilities := make([]*model.Ability, len(dbAbilities))
	for i := range dbAbilities {
		graphAbilities[i] = &model.Ability{
			ID:      dbAbilities[i].ID,
			Name:    dbAbilities[i].Name,
			Effect:  dbAbilities[i].Effect,
			Keyword: dbAbilities[i].Keyword,
		}
	}

	return graphAbilities
}
