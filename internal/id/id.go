package id

import "github.com/google/uuid"

// Generator creates UUIDs for application services.
type Generator interface {
	New() uuid.UUID
}

// GeneratorFunc adapts a function for use as a Generator.
type GeneratorFunc func() uuid.UUID

func (f GeneratorFunc) New() uuid.UUID { return f() }

// New creates a random UUID using the system generator.
func New() uuid.UUID { return uuid.New() }
