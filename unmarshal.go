package jsonpartial

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
)

func Unmarshal(data []byte, v any) error {
	if u, ok := v.(json.Unmarshaler); ok {
		return u.UnmarshalJSON(data)
	}

	rv := reflect.ValueOf(v)

	// Must be a pointer
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("jsonpartial: Unmarshal requires a non-nil pointer, got %T", v)
	}

	// Get the element type
	elem := rv.Elem()

	// Handle different types
	switch elem.Kind() {
	case reflect.Struct:
		return unmarshalStruct(data, elem, false)
	case reflect.Slice:
		return unmarshalSlice(data, elem, false)
	case reflect.Map:
		return unmarshalMap(data, elem, false)
	default:
		// For primitives, use standard unmarshal
		return json.Unmarshal(data, v)
	}
}

func unmarshalStruct(data []byte, rv reflect.Value, disallowUnknown bool) error {
	// First, unmarshal to a map to get all fields
	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal(data, &rawMap); err != nil {
		return err
	}

	// Filter out marshalonly-only fields
	if err := filterStructFields(rawMap, rv.Type(), FieldTag{}); err != nil {
		return err
	}

	// Now unmarshal the filtered data to the struct
	filteredData, err := json.Marshal(rawMap)
	if err != nil {
		return err
	}

	if disallowUnknown {
		dec := json.NewDecoder(bytes.NewReader(filteredData))
		dec.DisallowUnknownFields()
		return dec.Decode(rv.Addr().Interface())
	}
	return json.Unmarshal(filteredData, rv.Addr().Interface())
}

func processNestedMap(rawValue json.RawMessage, targetType reflect.Type) (json.RawMessage, error) {
	var nestedMap map[string]json.RawMessage
	if err := json.Unmarshal(rawValue, &nestedMap); err != nil {
		return nil, err
	}
	if err := filterStructFields(nestedMap, targetType, FieldTag{}); err != nil {
		return nil, err
	}
	return json.Marshal(nestedMap)
}

func filterNestedStructField(rawMap map[string]json.RawMessage, key string, fieldType reflect.Type) error {
	rawValue, ok := rawMap[key]
	if !ok {
		return nil
	}
	filtered, err := processNestedMap(rawValue, fieldType)
	if err != nil {
		return err
	}
	rawMap[key] = filtered
	return nil
}

func filterSliceField(rawMap map[string]json.RawMessage, key string, fieldType reflect.Type) error {
	rawValue, ok := rawMap[key]
	if !ok {
		return nil
	}

	elemType := fieldType.Elem()
	var structType reflect.Type
	switch elemType.Kind() {
	case reflect.Struct:
		structType = elemType
	case reflect.Pointer:
		if elemType.Elem().Kind() != reflect.Struct {
			return nil
		}
		structType = elemType.Elem()
	default:
		return nil
	}

	var rawSlice []json.RawMessage
	if err := json.Unmarshal(rawValue, &rawSlice); err != nil {
		return err
	}

	for i, elem := range rawSlice {
		if string(elem) == "null" {
			continue
		}
		filtered, err := processNestedMap(elem, structType)
		if err != nil {
			return err
		}
		rawSlice[i] = filtered
	}

	filtered, err := json.Marshal(rawSlice)
	if err != nil {
		return err
	}
	rawMap[key] = filtered
	return nil
}

func filterMapField(rawMap map[string]json.RawMessage, key string, fieldType reflect.Type) error {
	rawValue, ok := rawMap[key]
	if !ok {
		return nil
	}

	valueType := fieldType.Elem()
	var structType reflect.Type
	switch valueType.Kind() {
	case reflect.Struct:
		structType = valueType
	case reflect.Pointer:
		if valueType.Elem().Kind() != reflect.Struct {
			return nil
		}
		structType = valueType.Elem()
	default:
		return nil
	}

	var nestedMap map[string]json.RawMessage
	if err := json.Unmarshal(rawValue, &nestedMap); err != nil {
		return err
	}

	for mapKey, elem := range nestedMap {
		if string(elem) == "null" {
			continue
		}
		filtered, err := processNestedMap(elem, structType)
		if err != nil {
			return err
		}
		nestedMap[mapKey] = filtered
	}

	filtered, err := json.Marshal(nestedMap)
	if err != nil {
		return err
	}
	rawMap[key] = filtered
	return nil
}

func filterPointerField(rawMap map[string]json.RawMessage, key string, fieldType reflect.Type) error {
	rawValue, ok := rawMap[key]
	if !ok {
		return nil
	}
	if fieldType.Kind() != reflect.Pointer || fieldType.Elem().Kind() != reflect.Struct {
		return nil
	}
	if string(rawValue) == "null" {
		return nil
	}
	filtered, err := processNestedMap(rawValue, fieldType.Elem())
	if err != nil {
		return err
	}
	rawMap[key] = filtered
	return nil
}

func filterFieldByKind(rawMap map[string]json.RawMessage, key string, fieldType reflect.Type, ft FieldTag) error {
	if ft.MustBeIgnored || ft.HasMarshalOnly {
		delete(rawMap, key)
		return nil
	}

	switch fieldType.Kind() {
	case reflect.Struct:
		return filterNestedStructField(rawMap, key, fieldType)
	case reflect.Slice, reflect.Array:
		return filterSliceField(rawMap, key, fieldType)
	case reflect.Map:
		return filterMapField(rawMap, key, fieldType)
	case reflect.Pointer:
		return filterPointerField(rawMap, key, fieldType)
	}
	return nil
}

// filterStructFields removes marshalonly-only fields from rawMap based on struct type
func filterStructFields(rawMap map[string]json.RawMessage, rt reflect.Type, inheritedTag FieldTag) error {
	info, err := getStructInfo(rt)
	if err != nil {
		return err
	}

	for _, fi := range info.Fields {
		ft := fi.Tag

		if inheritedTag.HasMarshalOnly {
			ft.HasMarshalOnly = true
		}
		if inheritedTag.HasUnmarshalOnly {
			ft.HasUnmarshalOnly = true
		}

		if fi.Anonymous {
			if err := filterStructFields(rawMap, fi.FieldType, ft); err != nil {
				return err
			}
			continue
		}

		if err := filterFieldByKind(rawMap, fi.JSONKey, fi.FieldType, ft); err != nil {
			return err
		}
	}

	return nil
}

func unmarshalSlice(data []byte, rv reflect.Value, disallowUnknown bool) error {
	// Unmarshal as []json.RawMessage first
	var rawSlice []json.RawMessage
	if err := json.Unmarshal(data, &rawSlice); err != nil {
		return err
	}

	// Get the element type
	elemType := rv.Type().Elem()

	// Create a new slice with the right length
	result := reflect.MakeSlice(rv.Type(), len(rawSlice), len(rawSlice))

	// Unmarshal each element
	for i, rawElem := range rawSlice {
		elem := result.Index(i)

		switch elemType.Kind() {
		case reflect.Struct:
			if err := unmarshalStruct(rawElem, elem, disallowUnknown); err != nil {
				return err
			}
		case reflect.Pointer:
			if elemType.Elem().Kind() != reflect.Struct {
				if err := json.Unmarshal(rawElem, elem.Addr().Interface()); err != nil {
					return err
				}
				break
			}
			newElem := reflect.New(elemType.Elem())
			if err := unmarshalStruct(rawElem, newElem.Elem(), disallowUnknown); err != nil {
				return err
			}
			elem.Set(newElem)
		default:
			if err := json.Unmarshal(rawElem, elem.Addr().Interface()); err != nil {
				return err
			}
		}
	}

	rv.Set(result)
	return nil
}

func unmarshalMap(data []byte, rv reflect.Value, disallowUnknown bool) error {
	// Unmarshal as map[string]json.RawMessage
	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal(data, &rawMap); err != nil {
		return err
	}

	// Get map type info
	mapType := rv.Type()
	keyType := mapType.Key()
	valueType := mapType.Elem()

	// Create new map
	result := reflect.MakeMap(mapType)

	// Unmarshal each value
	for keyStr, rawValue := range rawMap {
		// Parse key
		key := reflect.New(keyType).Elem()
		if err := json.Unmarshal(fmt.Appendf(nil, "%q", keyStr), key.Addr().Interface()); err != nil {
			return err
		}

		// Parse value
		value := reflect.New(valueType).Elem()

		switch valueType.Kind() {
		case reflect.Struct:
			if err := unmarshalStruct(rawValue, value, disallowUnknown); err != nil {
				return err
			}
		case reflect.Pointer:
			if valueType.Elem().Kind() != reflect.Struct {
				if err := json.Unmarshal(rawValue, value.Addr().Interface()); err != nil {
					return err
				}
				break
			}
			newElem := reflect.New(valueType.Elem())
			if err := unmarshalStruct(rawValue, newElem.Elem(), disallowUnknown); err != nil {
				return err
			}
			value.Set(newElem)
		default:
			if err := json.Unmarshal(rawValue, value.Addr().Interface()); err != nil {
				return err
			}
		}

		result.SetMapIndex(key, value)
	}

	rv.Set(result)
	return nil
}
