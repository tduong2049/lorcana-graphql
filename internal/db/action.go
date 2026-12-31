package db

import (
	"github.com/tduong2049/lorcana-graphql/internal/graph/model"
)

type Action struct {
	ID      uint         `gorm:"primaryKey"`
	Code    string       `gorm:"not null;uniqueIndex"`
	Name    string       `gorm:"not null"`
	Cost    uint         `gorm:"not null;check:cost > 0"`
	Inkwell bool         `gorm:"not null"`
	Ink     model.Ink    `gorm:"not null"`
	Rarity  model.Rarity `gorm:"not null"`
	Set     uint         `gorm:"not null;check:set > 0;uniqueIndex:idx_actions_set_number"`
	Number  uint         `gorm:"not null;check:number > 0;uniqueIndex:idx_actions_set_number"`

	Classifications []ActionClassification `gorm:"constraint:OnDelete:CASCADE"`
	Abilities       []Ability              `gorm:"many2many:action_abilities"`
}

type ActionClassification struct {
	ActionID       uint                 `gorm:"primaryKey"`
	Classification model.Classification `gorm:"primaryKey"`
}
