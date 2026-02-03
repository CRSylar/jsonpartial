package jsonpartial

import (
	"errors"
	"reflect"
	"strings"
)

// FieldTag represents the parsed json tag with our custom options
type FieldTag struct {
	Name          string
	HasInput      bool
	HasOutput     bool
	HasOmitempty  bool
	HasOmitzero   bool
	MustBeIgnored bool
}

// Common errors
var (
	ErrConflictingTags = errors.New("jsonpartial: input/output options cannot be used with omitempty or omitzero")
)

// ParseTag parses a struct field's json tag and extracts our custom options
func ParseTag(tag reflect.StructTag) (FieldTag, error) {
	jsonTag := tag.Get("json")

	// No json tag means normal behavior (both directions)
	if jsonTag == "" {
		return FieldTag{}, nil
	}

	// Check for ignore tag
	if jsonTag == "-" {
		return FieldTag{MustBeIgnored: true}, nil
	}

	ft := FieldTag{}
	// Split by comma
	parts := strings.Split(jsonTag, ",")
	if len(parts) == 0 {
		return ft, nil
	}

	// First part is the field name (or empty if same as struct field name)
	if parts[0] != "" {
		ft.Name = parts[0]
	}

	// Parse options
	for i := 1; i < len(parts); i++ {
		option := strings.TrimSpace(parts[i])

		switch option {
		case "input":
			ft.HasInput = true
		case "output":
			ft.HasOutput = true
		case "omitempty":
			ft.HasOmitempty = true
		case "omitzero":
			ft.HasOmitzero = true
		}
	}

	// Check if both input and output are present (they cancel each other)
	if ft.HasInput && ft.HasOutput {
		// Reset the directional flags since they cancel out
		ft.HasInput = false
		ft.HasOutput = false
	}

	// Validate: input/output cannot be combined with omitempty/omitzero
	if (ft.HasInput || ft.HasOutput) && (ft.HasOmitempty || ft.HasOmitzero) {
		return FieldTag{}, ErrConflictingTags
	}

	return ft, nil
}

// ShouldMarshal returns true if the field should be included in marshaling (output)
func (ft FieldTag) ShouldMarshal() bool {
	if ft.MustBeIgnored {
		return false
	}

	// If no directional tags, normal behavior
	if !ft.HasInput && !ft.HasOutput {
		return true
	}

	// HasOutput only: include in marshal
	// HasInput only: exclude from marshal
	return ft.HasOutput
}

// ShouldUnmarshal returns true if the field should be included in unmarshaling (input)
func (ft FieldTag) ShouldUnmarshal() bool {
	if ft.MustBeIgnored {
		return false
	}

	// If no directional tags, normal behavior
	if !ft.HasInput && !ft.HasOutput {
		return true
	}

	// HasInput only: include in unmarshal
	// HasOutput only: exclude from unmarshal
	return ft.HasInput
}
