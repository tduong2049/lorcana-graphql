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

func toGraphItems(dbItems []*db.Item) []*model.Item {
	graphItems := make([]*model.Item, len(dbItems))
	for i := range dbItems {
		graphItems[i] = &model.Item{
			ID:      dbItems[i].ID,
			Code:    dbItems[i].Code,
			Name:    dbItems[i].Name,
			Cost:    int32(dbItems[i].Cost),
			Inkwell: dbItems[i].Inkwell,
			Ink:     dbItems[i].Ink,
			Rarity:  dbItems[i].Rarity,
			Set:     int32(dbItems[i].Set),
			Number:  int32(dbItems[i].Number),
		}
	}

	return graphItems
}

func toGraphLocations(dbLocations []*db.Location) []*model.Location {
	graphLocations := make([]*model.Location, len(dbLocations))
	for i := range dbLocations {
		graphLocations[i] = &model.Location{
			ID:        dbLocations[i].ID,
			Code:      dbLocations[i].Code,
			Name:      dbLocations[i].Name,
			Version:   dbLocations[i].Version,
			Cost:      int32(dbLocations[i].Cost),
			Inkwell:   dbLocations[i].Inkwell,
			Ink:       dbLocations[i].Ink,
			Willpower: int32(graphLocations[i].Willpower),
			LoreValue: int32(graphLocations[i].LoreValue),
			MoveCost:  int32(graphLocations[i].MoveCost),
			Rarity:    dbLocations[i].Rarity,
			Set:       int32(dbLocations[i].Set),
			Number:    int32(dbLocations[i].Number),
		}
	}

	return graphLocations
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
