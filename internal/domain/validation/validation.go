package validation

import (
	"github.com/google/uuid"
)

func ValidateUUIDNotEmpty(id uuid.UUID) error {
	if id == (uuid.UUID{}) {
		return ErrEmptyUUID
	}
	return nil
}

func ValidateStringNotEmpty(s string) error {
	if s == "" {
		return ErrEmptyString
	}
	return nil
}
