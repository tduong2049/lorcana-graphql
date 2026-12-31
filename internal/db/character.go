package db

import (
	"github.com/tduong2049/lorcana-graphql/internal/graph/model"
)

type Character struct {
	ID        uint         `gorm:"primaryKey"`
	Code      string       `gorm:"not null;uniqueIndex"`
	Name      string       `gorm:"not null"`
	Version   string       `gorm:"not null"`
	Cost      uint         `gorm:"not null;check:cost > 0"`
	Inkwell   bool         `gorm:"not null"`
	Ink       model.Ink    `gorm:"not null"`
	Strength  uint         `gorm:"not null;check:strength >= 0"`
	Willpower uint         `gorm:"not null;check:willpower >= 0"`
	LoreValue uint         `gorm:"not null;check:lore_value >= 0"`
	Rarity    model.Rarity `gorm:"not null"`
	Set       uint         `gorm:"not null;check:set > 0;uniqueIndex:idx_characters_set_number"`
	Number    uint         `gorm:"not null;check:number > 0;uniqueIndex:idx_characters_set_number"`

	Classifications []CharacterClassification `gorm:"constraint:OnDelete:CASCADE"`
	Abilities       []Ability                 `gorm:"many2many:character_abilities"`
}

type CharacterClassification struct {
	CharacterID    uint                 `gorm:"primaryKey"`
	Classification model.Classification `gorm:"primaryKey"`
}
