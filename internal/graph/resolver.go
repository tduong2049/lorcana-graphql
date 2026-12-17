package graph

import (
	"github.com/tduong2049/lorcana-graphql/internal/service"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	Service *service.Service
}

func NewResolver(svc *service.Service) *Resolver {
	return &Resolver{Service: svc}
}
