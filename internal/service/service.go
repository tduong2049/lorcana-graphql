// Package service implements the data access behind the GraphQL resolvers.
// It must not import internal/graph: graph imports service, and Go forbids cycles.
package service

import (
	"errors"

	"gorm.io/gorm"
)

var ErrNotImplemented = errors.New("not implemented")

type Service struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Service {
	return &Service{db: db}
}
