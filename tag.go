package jsonpartial

import (
	"reflect"
	"strings"
)

// FieldTag represents the parsed json tag with our custom options
type FieldTag struct {
	Name          string
	Hasunmarshalonly      bool
	Hasmarsharlonly     bool
	HasOmitempty  bool
	HasOmitzero   bool
	MustBeIgnored bool
}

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
		case "unmarshalonly":
			ft.Hasunmarshalonly = true
		case "marshalonly":
			ft.Hasmarsharlonly = true
		case "omitempty":
			ft.HasOmitempty = true
		case "omitzero":
			ft.HasOmitzero = true
		}
	}

	// Check if both unmarshalonly and marsharlonly are present (they cancel each other)
	if ft.Hasunmarshalonly && ft.Hasmarsharlonly {
		// Reset the directional flags since they cancel out
		ft.Hasunmarshalonly = false
		ft.Hasmarsharlonly = false
	}

	// Validate: unmarshalonly/marsharlonly cannot be combined with omitempty/omitzero
	if (ft.Hasunmarshalonly || ft.Hasmarsharlonly) && (ft.HasOmitempty || ft.HasOmitzero) {
		return FieldTag{}, ErrConflictingTags
	}

	return ft, nil
}

// ShouldMarshal returns true if the field should be included in marshaling (marsharlonly)
func (ft FieldTag) ShouldMarshal() bool {
	if ft.MustBeIgnored {
		return false
	}

	// If no directional tags, normal behavior
	if !ft.Hasunmarshalonly && !ft.Hasmarsharlonly {
		return true
	}

	// Hasmarsharlonly only: include in marshal
	// Hasunmarshalonly only: exclude from marshal
	return ft.Hasmarsharlonly
}

// ShouldUnmarshal returns true if the field should be included in unmarshaling (unmarshalonly)
func (ft FieldTag) ShouldUnmarshal() bool {
	if ft.MustBeIgnored {
		return false
	}

	// If no directional tags, normal behavior
	if !ft.Hasunmarshalonly && !ft.Hasmarsharlonly {
		return true
	}

	// Hasunmarshalonly only: include in unmarshal
	// Hasmarsharlonly only: exclude from unmarshal
	return ft.Hasunmarshalonly
}
