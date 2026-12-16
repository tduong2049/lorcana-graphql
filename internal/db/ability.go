package db

type Ability struct {
	ID      uint    `gorm:"primaryKey"`
	Name    *string `gorm:"uniqueIndex:idx_abilities_name_effect,where:name IS NOT NULL"`
	Effect  string  `gorm:"not null;uniqueIndex:idx_abilities_name_effect,where:name IS NOT NULL;uniqueIndex:idx_abilities_effect,where:name IS NULL"`
	Keyword bool    `gorm:"not null;default:false"`
}
