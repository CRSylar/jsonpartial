package jsonpartial

import (
	"encoding/json"
	"errors"
	"testing"
)

// Test structs
type Simple struct {
	ID          string `json:"id,marshalonly"`
	Name        string `json:"name"`
	Description string `json:"description,unmarshalonly"`
}

type Nested struct {
	Simple Simple `json:"simple"`
	Count  int    `json:"count,marshalonly"`
}

type WithSlice struct {
	Items []Simple `json:"items"`
}

type WithMap struct {
	Data map[string]Simple `json:"data"`
}

type WithPointer struct {
	Item *Simple `json:"item"`
}

type Base struct {
	ID   string `json:"id,marshalonly"`
	Name string `json:"name"`
}

type Embedded struct {
	Base
	Description string `json:"description,unmarshalonly"`
}

type Ignored struct {
	Public  string `json:"public"`
	Private string `json:"-"`
}

type Primitive struct {
	StringField string         `json:"string_field"`
	IntField    int            `json:"int_field"`
	BoolField   bool           `json:"bool_field"`
	SliceField  []string       `json:"slice_field"`
	MapField    map[string]int `json:"map_field"`
}

func TestMarshalBasicStruct(t *testing.T) {
	simple := Simple{
		ID:          "123",
		Name:        "Test Task",
		Description: "This is a test",
	}

	data, err := Marshal(simple)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	// Should only contain id and name (description has unmarshalonly tag, should be excluded)
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if _, ok := result["id"]; !ok {
		t.Error("Expected 'id' field to be present")
	}
	if _, ok := result["name"]; !ok {
		t.Error("Expected 'name' field to be present")
	}
	if _, ok := result["description"]; ok {
		t.Error("Expected 'description' field to be excluded (unmarshalonly-only)")
	}
}

func TestMarshalNestedStruct(t *testing.T) {
	nested := Nested{
		Simple: Simple{
			ID:          "456",
			Name:        "Nested Task",
			Description: "Nested description",
		},
		Count: 42,
	}

	data, err := Marshal(nested)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	// Check nested struct
	simple, ok := result["simple"].(map[string]any)
	if !ok {
		t.Fatal("Expected 'simple' to be a nested object")
	}

	if _, ok := simple["id"]; !ok {
		t.Error("Expected nested 'id' field to be present")
	}
	if _, ok := simple["name"]; !ok {
		t.Error("Expected nested 'name' field to be present")
	}
	if _, ok := simple["description"]; ok {
		t.Error("Expected nested 'description' field to be excluded")
	}

	// Check top-level fields
	if _, ok := result["count"]; !ok {
		t.Error("Expected 'count' field to be present")
	}
}

func TestMarshalSlice(t *testing.T) {
	withSlice := WithSlice{
		Items: []Simple{
			{ID: "1", Name: "First", Description: "Desc 1"},
			{ID: "2", Name: "Second", Description: "Desc 2"},
		},
	}

	data, err := Marshal(withSlice)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	items, ok := result["items"].([]any)
	if !ok {
		t.Fatal("Expected 'items' to be an array")
	}

	if len(items) != 2 {
		t.Fatalf("Expected 2 items, got %d", len(items))
	}

	// Check first item
	first := items[0].(map[string]any)
	if _, ok := first["id"]; !ok {
		t.Error("Expected first item 'id' field")
	}
	if _, ok := first["description"]; ok {
		t.Error("Expected first item 'description' to be excluded")
	}
}

func TestMarshalMap(t *testing.T) {
	withMap := WithMap{
		Data: map[string]Simple{
			"task1": {ID: "1", Name: "Task 1", Description: "Desc 1"},
			"task2": {ID: "2", Name: "Task 2", Description: "Desc 2"},
		},
	}

	data, err := Marshal(withMap)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	dataMap, ok := result["data"].(map[string]any)
	if !ok {
		t.Fatal("Expected 'data' to be a map")
	}

	task1, ok := dataMap["task1"].(map[string]any)
	if !ok {
		t.Fatal("Expected 'task1' to be an object")
	}

	if _, ok := task1["id"]; !ok {
		t.Error("Expected task1 'id' field")
	}
	if _, ok := task1["description"]; ok {
		t.Error("Expected task1 'description' to be excluded")
	}
}

func TestMarshalPointer(t *testing.T) {
	// Test with pointer
	item := &Simple{ID: "123", Name: "Test", Description: "Desc"}
	withPointer := WithPointer{Item: item}

	data, err := Marshal(withPointer)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	itemMap, ok := result["item"].(map[string]any)
	if !ok {
		t.Fatal("Expected 'item' to be an object")
	}

	if _, ok := itemMap["id"]; !ok {
		t.Error("Expected 'id' field in pointer struct")
	}
	if _, ok := itemMap["description"]; ok {
		t.Error("Expected 'description' to be excluded in pointer struct")
	}

	// Test with nil pointer
	withNilPointer := WithPointer{Item: nil}
	data, err = Marshal(withNilPointer)
	if err != nil {
		t.Fatalf("Marshal with nil pointer failed: %v", err)
	}

	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal nil result: %v", err)
	}

	if result["item"] != nil {
		t.Error("Expected nil item to be marshaled as null")
	}
}

func TestMarshalEmbeddedStruct(t *testing.T) {
	embedded := Embedded{
		Base: Base{
			ID:   "embedded-id",
			Name: "Embedded Name",
		},
		Description: "Embedded Desc",
	}

	data, err := Marshal(embedded)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	// Embedded fields should be flattened and inherit tags
	if _, ok := result["id"]; !ok {
		t.Error("Expected embedded 'id' field to be present")
	}
	if _, ok := result["name"]; !ok {
		t.Error("Expected embedded 'name' field to be present")
	}
	if _, ok := result["description"]; ok {
		t.Error("Expected embedded 'description' to be excluded (unmarshalonly-only)")
	}
}

func TestMarshalIgnored(t *testing.T) {
	ignored := Ignored{
		Public:  "visible",
		Private: "hidden",
	}

	data, err := Marshal(ignored)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if _, ok := result["public"]; !ok {
		t.Error("Expected 'public' field to be present")
	}
	if _, ok := result["private"]; ok {
		t.Error("Expected 'private' field to be excluded (json:\"-\")")
	}
}

func TestMarshalPrimitives(t *testing.T) {
	prim := Primitive{
		StringField: "test",
		IntField:    42,
		BoolField:   true,
		SliceField:  []string{"a", "b", "c"},
		MapField:    map[string]int{"x": 1, "y": 2},
	}

	data, err := Marshal(prim)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if result["string_field"] != "test" {
		t.Error("Expected 'string_field' to be 'test'")
	}
	if result["int_field"] != float64(42) {
		t.Error("Expected 'int_field' to be 42")
	}
	if result["bool_field"] != true {
		t.Error("Expected 'bool_field' to be true")
	}

	slice, ok := result["slice_field"].([]any)
	if !ok || len(slice) != 3 {
		t.Error("Expected 'slice_field' to be an array with 3 elements")
	}

	mapField, ok := result["map_field"].(map[string]any)
	if !ok {
		t.Error("Expected 'map_field' to be a map")
	}
	if mapField["x"] != float64(1) {
		t.Error("Expected map['x'] to be 1")
	}
}

func TestMarshalIndent(t *testing.T) {
	simple := Simple{
		ID:          "123",
		Name:        "Test Task",
		Description: "This is a test",
	}

	data, err := MarshalIndent(simple, "", "  ")
	if err != nil {
		t.Fatalf("MarshalIndent failed: %v", err)
	}

	// Check that it's formatted with indentation
	if string(data[0]) != "{" {
		t.Error("Expected formatted JSON to start with '{'")
	}

	// Verify content
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if _, ok := result["description"]; ok {
		t.Error("Expected 'description' to be excluded even in indented marshalonly")
	}
}

func TestMarshalEmptyStruct(t *testing.T) {
	type Empty struct{}

	empty := Empty{}
	data, err := Marshal(empty)
	if err != nil {
		t.Fatalf("Marshal empty struct failed: %v", err)
	}

	expected := "{}"
	if string(data) != expected {
		t.Errorf("Expected empty struct to marshal to %s, got %s", expected, string(data))
	}
}

type marshalerValue struct {
	Value string
}

func (m marshalerValue) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]string{"custom": m.Value})
}

type marshalerPointer struct {
	Value string
}

func (m *marshalerPointer) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]string{"custom_ptr": m.Value})
}

type WithMarshaler struct {
	Item *marshalerPointer `json:"item"`
}

func TestMarshalerInterfaceValueReceiver(t *testing.T) {
	v := marshalerValue{Value: "test"}
	data, err := Marshal(v)
	if err != nil {
		t.Fatalf("Marshal with Marshaler failed: %v", err)
	}

	var result map[string]string
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if result["custom"] != "test" {
		t.Errorf("Expected custom field 'test', got %q", result["custom"])
	}
}

func TestMarshalerInterfacePointerReceiver(t *testing.T) {
	v := &marshalerPointer{Value: "test"}
	data, err := Marshal(v)
	if err != nil {
		t.Fatalf("Marshal with Marshaler pointer failed: %v", err)
	}

	var result map[string]string
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if result["custom_ptr"] != "test" {
		t.Errorf("Expected custom_ptr field 'test', got %q", result["custom_ptr"])
	}
}

func TestMarshalerInStructField(t *testing.T) {
	v := WithMarshaler{
		Item: &marshalerPointer{Value: "nested"},
	}
	data, err := Marshal(v)
	if err != nil {
		t.Fatalf("Marshal with nested Marshaler failed: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	item, ok := result["item"]
	if !ok {
		t.Fatal("Expected 'item' in output")
	}

	itemMap, ok := item.(map[string]any)
	if !ok {
		t.Fatalf("Expected item to be an object, got %T", item)
	}

	if itemMap["custom_ptr"] != "nested" {
		t.Errorf("Expected custom_ptr 'nested', got %q", itemMap["custom_ptr"])
	}
}

func TestMarshalErrorConflictingTags(t *testing.T) {
	type BadStruct struct {
		Field string `json:"field,marshalonly,omitempty"`
	}

	bad := BadStruct{Field: "test"}
	_, err := Marshal(bad)
	if err == nil {
		t.Error("Expected error for conflicting tags, got none")
	}
	if err != ErrConflictingTags {
		t.Errorf("Expected ErrConflictingTags, got %v", err)
	}
}

// Types for testing pointer-to-struct embedded fields
type PtrBase struct {
	ID   string `json:"id,marshalonly"`
	Name string `json:"name"`
}

type WithPtrEmbed struct {
	*PtrBase
	Description string `json:"description,unmarshalonly"`
}

type WithPtrEmbedNested struct {
	WithPtrEmbed
	Extra string `json:"extra"`
}

func TestMarshalPtrEmbeddedStruct(t *testing.T) {
	v := WithPtrEmbed{
		PtrBase: &PtrBase{
			ID:   "embedded-id",
			Name: "Embedded Name",
		},
		Description: "Embedded Desc",
	}

	data, err := Marshal(v)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	// Embedded fields should be promoted, not nested under "PtrBase"
	if _, ok := result["PtrBase"]; ok {
		t.Error("Expected embedded fields to be promoted, not nested")
	}

	// ID should be present (marshalonly)
	if _, ok := result["id"]; !ok {
		t.Error("Expected promoted 'id' field to be present")
	}

	// Name should be present
	if _, ok := result["name"]; !ok {
		t.Error("Expected promoted 'name' field to be present")
	}

	// Description should be excluded (unmarshalonly)
	if _, ok := result["description"]; ok {
		t.Error("Expected 'description' to be excluded (unmarshalonly-only)")
	}
}

func TestMarshalNilPtrEmbeddedStruct(t *testing.T) {
	v := WithPtrEmbed{
		PtrBase:     nil,
		Description: "Desc",
	}

	data, err := Marshal(v)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if _, ok := result["id"]; ok {
		t.Error("Expected no 'id' field from nil embedded pointer")
	}
	if _, ok := result["name"]; ok {
		t.Error("Expected no 'name' field from nil embedded pointer")
	}
}

func TestMarshalNestedPtrEmbeddedStruct(t *testing.T) {
	v := WithPtrEmbedNested{
		WithPtrEmbed: WithPtrEmbed{
			PtrBase: &PtrBase{
				ID:   "nested-id",
				Name: "Nested Name",
			},
			Description: "Nested Desc",
		},
		Extra: "extra",
	}

	data, err := Marshal(v)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if _, ok := result["id"]; !ok {
		t.Error("Expected promoted 'id' field from nested embedded struct")
	}
	if _, ok := result["name"]; !ok {
		t.Error("Expected promoted 'name' field from nested embedded struct")
	}
	if _, ok := result["description"]; ok {
		t.Error("Expected 'description' to be excluded from nested embed")
	}
	if _, ok := result["extra"]; !ok {
		t.Error("Expected 'extra' field to be present")
	}
}

type CycleNode struct {
	Name string     `json:"name"`
	Next *CycleNode `json:"next"`
}

func TestMarshalCycleDetection(t *testing.T) {
	a := &CycleNode{Name: "a"}
	b := &CycleNode{Name: "b"}
	a.Next = b
	b.Next = a // cycle

	_, err := Marshal(a)
	if err == nil {
		t.Fatal("expected error for cyclic pointer, got nil")
	}
	var target *json.UnsupportedValueError
	if !errors.As(err, &target) {
		t.Errorf("expected json.UnsupportedValueError, got %T: %v", err, err)
	}
}

type WithUnexported struct {
	Public  string `json:"public"`
	private string
}

func TestMarshalStructWithUnexportedFields(t *testing.T) {
	v := WithUnexported{
		Public:  "visible",
		private: "hidden",
	}

	// This should not panic
	data, err := Marshal(v)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if _, ok := result["public"]; !ok {
		t.Error("Expected 'public' field to be present")
	}
	if _, ok := result["private"]; ok {
		t.Error("Expected unexported 'private' field to be excluded")
	}
	if len(result) != 1 {
		t.Errorf("Expected exactly 1 field in output, got %d", len(result))
	}
}

func TestMarshalNoCycleForDAG(t *testing.T) {
	a := &CycleNode{Name: "a"}
	b := &CycleNode{Name: "b"}
	c := &CycleNode{Name: "c"}
	a.Next = b
	b.Next = c

	data, err := Marshal(a)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if result["name"] != "a" {
		t.Errorf("expected name 'a', got %v", result["name"])
	}
}
