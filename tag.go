package jsonpartial

import (
	"reflect"
	"strings"
	"sync"
)

var tagCache sync.Map

// FieldTag represents the parsed json tag with our custom options
type FieldTag struct {
	Name             string
	HasUnmarshalOnly bool
	HasMarshalOnly   bool
	HasOmitempty     bool
	HasOmitzero      bool
	MustBeIgnored    bool
}

// ParseTag parses a struct field's json tag and extracts our custom options
func ParseTag(tag reflect.StructTag) (FieldTag, error) {
	if cached, ok := tagCache.Load(tag); ok {
		return cached.(FieldTag), nil
	}

	jsonTag := tag.Get("json")

	// No json tag means normal behavior (both directions)
	if jsonTag == "" {
		tagCache.Store(tag, FieldTag{})
		return FieldTag{}, nil
	}

	// Check for ignore tag
	if jsonTag == "-" {
		ft := FieldTag{MustBeIgnored: true}
		tagCache.Store(tag, ft)
		return ft, nil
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
	parseOptions(&ft, parts[1:])

	// Check if both unmarshalonly and marsharlonly are present (they cancel each other)
	if ft.HasUnmarshalOnly && ft.HasMarshalOnly {
		// Reset the directional flags since they cancel out
		ft.HasUnmarshalOnly = false
		ft.HasMarshalOnly = false
	}

	// Validate: unmarshalonly/marsharlonly cannot be combined with omitempty/omitzero
	if (ft.HasUnmarshalOnly || ft.HasMarshalOnly) && (ft.HasOmitempty || ft.HasOmitzero) {
		return FieldTag{}, ErrConflictingTags
	}

	tagCache.Store(tag, ft)
	return ft, nil
}

func parseOptions(ft *FieldTag, options []string) {
	for _, opt := range options {
		switch opt {
		case "unmarshalonly":
			ft.HasUnmarshalOnly = true
		case "marshalonly":
			ft.HasMarshalOnly = true
		case "string":
			// Recognized but no-op: we don't enforce string encoding
		case "omitempty":
			ft.HasOmitempty = true
		case "omitzero":
			ft.HasOmitzero = true
		}
	}
}

// ShouldMarshal returns true if the field should be included in marshaling (marsharlonly)
func (ft FieldTag) ShouldMarshal() bool {
	if ft.MustBeIgnored {
		return false
	}

	// If no directional tags, normal behavior
	if !ft.HasUnmarshalOnly && !ft.HasMarshalOnly {
		return true
	}

	// Hasmarsharlonly only: include in marshal
	// Hasunmarshalonly only: exclude from marshal
	return ft.HasMarshalOnly
}

// ShouldUnmarshal returns true if the field should be included in unmarshaling (unmarshalonly)
func (ft FieldTag) ShouldUnmarshal() bool {
	if ft.MustBeIgnored {
		return false
	}

	// If no directional tags, normal behavior
	if !ft.HasUnmarshalOnly && !ft.HasMarshalOnly {
		return true
	}

	// Hasunmarshalonly only: include in unmarshal
	// Hasmarsharlonly only: exclude from unmarshal
	return ft.HasUnmarshalOnly
}
