package db

import (
	"github.com/tduong2049/lorcana-graphql/internal/graph/model"
)

type Item struct {
	ID      uint         `gorm:"primaryKey"`
	Code    string       `gorm:"not null;uniqueIndex"`
	Name    string       `gorm:"not null"`
	Cost    uint         `gorm:"not null;check:cost > 0"`
	Inkwell bool         `gorm:"not null"`
	Ink     model.Ink    `gorm:"not null"`
	Rarity  model.Rarity `gorm:"not null"`
	Set     uint         `gorm:"not null;check:set > 0;uniqueIndex:idx_items_set_number"`
	Number  uint         `gorm:"not null;check:number > 0;uniqueIndex:idx_items_set_number"`

	Classifications []ItemClassification `gorm:"constraint:OnDelete:CASCADE"`
	Abilities       []Ability            `gorm:"many2many:item_abilities"`
}

type ItemClassification struct {
	ItemID         uint                 `gorm:"primaryKey"`
	Classification model.Classification `gorm:"primaryKey"`
}
