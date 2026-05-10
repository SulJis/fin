package validation

import "fmt"

var (
	ErrEmptyUUID   = fmt.Errorf("uuid is required")
	ErrEmptyString = fmt.Errorf("string is required")
)
