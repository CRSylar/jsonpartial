package jsonpartial

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sync"
)

const startDetectingCyclesAfter = 1000

type fieldInfo struct {
	Index     int
	JSONKey   string
	Anonymous bool
	FieldType reflect.Type
	Tag       FieldTag
}

type structInfo struct {
	Fields []fieldInfo
}

var structInfoCache sync.Map

func getStructInfo(rt reflect.Type) (*structInfo, error) {
	if cached, ok := structInfoCache.Load(rt); ok {
		return cached.(*structInfo), nil
	}

	n := rt.NumField()
	fields := make([]fieldInfo, 0, n)
	for i := range n {
		f := rt.Field(i)
		if !f.IsExported() {
			continue
		}
		ft, err := ParseTag(f.Tag)
		if err != nil {
			return nil, err
		}
		key := ft.Name
		if key == "" {
			key = f.Name
		}
		isStructPtr := f.Type.Kind() == reflect.Pointer && f.Type.Elem().Kind() == reflect.Struct
		fieldType := f.Type
		if isStructPtr {
			fieldType = f.Type.Elem()
		}
		fields = append(fields, fieldInfo{
			Index:     i,
			JSONKey:   key,
			Anonymous: f.Anonymous && (f.Type.Kind() == reflect.Struct || isStructPtr),
			FieldType: fieldType,
			Tag:       ft,
		})
	}

	info := &structInfo{Fields: fields}
	structInfoCache.Store(rt, info)
	return info, nil
}

type marshalContext struct {
	seen     map[uintptr]struct{}
	ptrLevel int
}

func newMarshalContext() *marshalContext {
	return &marshalContext{
		seen: make(map[uintptr]struct{}),
	}
}

func Marshal(v any) ([]byte, error) {
	ctx := newMarshalContext()
	result, err := marshalValue(reflect.ValueOf(v), ctx)
	if err != nil {
		return nil, err
	}
	return json.Marshal(result)
}

func MarshalIndent(v any, prefix, indent string) ([]byte, error) {
	ctx := newMarshalContext()
	result, err := marshalValue(reflect.ValueOf(v), ctx)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(result, prefix, indent)
}

func marshalValue(rv reflect.Value, ctx *marshalContext) (any, error) {
	if rv.CanInterface() {
		if m, ok := rv.Interface().(json.Marshaler); ok {
			data, err := m.MarshalJSON()
			if err != nil {
				return nil, err
			}
			return json.RawMessage(data), nil
		}
		if rv.CanAddr() {
			if m, ok := rv.Addr().Interface().(json.Marshaler); ok {
				data, err := m.MarshalJSON()
				if err != nil {
					return nil, err
				}
				return json.RawMessage(data), nil
			}
		}
	}

	switch rv.Kind() {
	case reflect.Struct:
		return marshalStruct(rv, ctx)
	case reflect.Slice, reflect.Array:
		return marshalSlice(rv, ctx)
	case reflect.Map:
		return marshalMap(rv, ctx)
	case reflect.Pointer, reflect.Interface:
		return marshalPointer(rv, ctx)
	default:
		return rv.Interface(), nil
	}
}

func marshalStruct(rv reflect.Value, ctx *marshalContext) (map[string]any, error) {
	info, err := getStructInfo(rv.Type())
	if err != nil {
		return nil, err
	}

	result := make(map[string]any)
	for _, fi := range info.Fields {
		if fi.Tag.MustBeIgnored || fi.Tag.HasUnmarshalOnly {
			continue
		}

		if fi.Anonymous {
			fieldVal := rv.Field(fi.Index)
			if fieldVal.Kind() == reflect.Pointer {
				if fieldVal.IsNil() {
					continue
				}
				fieldVal = fieldVal.Elem()
			}
			if err := marshalEmbeddedStruct(fieldVal, fi.Tag, result, ctx); err != nil {
				return nil, err
			}
			continue
		}

		fieldValue := rv.Field(fi.Index)
		marshaledValue, err := marshalValue(fieldValue, ctx)
		if err != nil {
			return nil, err
		}

		result[fi.JSONKey] = marshaledValue
	}

	return result, nil
}

func marshalEmbeddedStruct(rv reflect.Value, parentTag FieldTag, result map[string]any, ctx *marshalContext) error {
	info, err := getStructInfo(rv.Type())
	if err != nil {
		return err
	}

	for _, fi := range info.Fields {
		ft := fi.Tag
		// Inherit directional tags from parent; child's own tag takes precedence
		if parentTag.HasMarshalOnly {
			ft.HasMarshalOnly = true
		}
		if parentTag.HasUnmarshalOnly {
			ft.HasUnmarshalOnly = true
		}

		if fi.Anonymous {
			innerVal := rv.Field(fi.Index)
			if innerVal.Kind() == reflect.Pointer {
				if innerVal.IsNil() {
					continue
				}
				innerVal = innerVal.Elem()
			}
			if err := marshalEmbeddedStruct(innerVal, ft, result, ctx); err != nil {
				return err
			}
			continue
		}

		if ft.MustBeIgnored || ft.HasUnmarshalOnly {
			continue
		}

		fieldValue := rv.Field(fi.Index)
		marshaledValue, err := marshalValue(fieldValue, ctx)
		if err != nil {
			return err
		}

		result[fi.JSONKey] = marshaledValue
	}

	return nil
}

func marshalSlice(rv reflect.Value, ctx *marshalContext) ([]any, error) {
	length := rv.Len()
	result := make([]any, length)

	for i := range length {
		elem := rv.Index(i)
		marshaled, err := marshalValue(elem, ctx)
		if err != nil {
			return nil, err
		}
		result[i] = marshaled
	}

	return result, nil
}

func marshalMap(rv reflect.Value, ctx *marshalContext) (map[string]any, error) {
	result := make(map[string]any)

	for _, key := range rv.MapKeys() {
		keyStr := fmt.Sprintf("%v", key.Interface())

		value := rv.MapIndex(key)
		marshaled, err := marshalValue(value, ctx)
		if err != nil {
			return nil, err
		}

		result[keyStr] = marshaled
	}

	return result, nil
}

func marshalPointer(rv reflect.Value, ctx *marshalContext) (any, error) {
	if rv.IsNil() {
		return nil, nil
	}

	if rv.Kind() == reflect.Pointer {
		ctx.ptrLevel++
		defer func() { ctx.ptrLevel-- }()
		if ctx.ptrLevel > startDetectingCyclesAfter {
			ptr := rv.Pointer()
			if _, ok := ctx.seen[ptr]; ok {
				return nil, &json.UnsupportedValueError{
					Value: rv,
					Str:   fmt.Sprintf("encountered a cycle via %v", rv.Type()),
				}
			}
			ctx.seen[ptr] = struct{}{}
			defer delete(ctx.seen, ptr)
		}
	}

	return marshalValue(rv.Elem(), ctx)
}
