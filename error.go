package jsonpartial

import "errors"

// Common errors
var (
	ErrConflictingTags = errors.New("jsonpartial: marshalonly/unmarshalonly options cannot be used with omitempty or omitzero")
)
