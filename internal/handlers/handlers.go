package handlers

import (
	"github.com/bariscanhasar/bariscanhasar/internal/database"
)

// Handlers holds all handler dependencies
type Handlers struct {
	db *database.DB
}

// NewHandlers creates a new Handlers instance with dependencies
func NewHandlers(db *database.DB) *Handlers {
	return &Handlers{
		db: db,
	}
}
