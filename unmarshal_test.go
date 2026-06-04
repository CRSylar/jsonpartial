package jsonpartial

import (
	"encoding/json"
	"testing"
)

func TestUnmarshalBasicStruct(t *testing.T) {
	// JSON with all fields including unmarshalonly-only
	data := []byte(`{
		"id": "123",
		"name": "Test Task",
		"description": "This is a test"
	}`)

	var simple Simple
	err := Unmarshal(data, &simple)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	// ID should NOT be set (marshalonly-only field)
	if simple.ID != "" {
		t.Errorf("Expected ID to be empty (marshalonly-only), got %q", simple.ID)
	}

	// Name should be set (normal field)
	if simple.Name != "Test Task" {
		t.Errorf("Expected Name to be 'Test Task', got %q", simple.Name)
	}

	// Description should be set (unmarshalonly-only field)
	if simple.Description != "This is a test" {
		t.Errorf("Expected Description to be 'This is a test', got %q", simple.Description)
	}
}

func TestUnmarshalNestedStruct(t *testing.T) {
	data := []byte(`{
		"simple": {
			"id": "456",
			"name": "Nested Task",
			"description": "Nested description"
		},
		"count": 42
	}`)

	var nested Nested
	err := Unmarshal(data, &nested)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	// Nested struct fields
	if nested.Simple.ID != "" {
		t.Errorf("Expected nested ID to be empty (marshalonly-only), got %q", nested.Simple.ID)
	}
	if nested.Simple.Name != "Nested Task" {
		t.Errorf("Expected nested Name to be 'Nested Task', got %q", nested.Simple.Name)
	}
	if nested.Simple.Description != "Nested description" {
		t.Errorf("Expected nested Description to be 'Nested description', got %q", nested.Simple.Description)
	}

	// Top-level field
	if nested.Count != 0 {
		t.Errorf("Expected Count to be 0 (marshalonly-only), got %d", nested.Count)
	}
}

func TestUnmarshalSlice(t *testing.T) {
	data := []byte(`{
		"items": [
			{"id": "1", "name": "First", "description": "Desc 1"},
			{"id": "2", "name": "Second", "description": "Desc 2"}
		]
	}`)

	var withSlice WithSlice
	err := Unmarshal(data, &withSlice)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if len(withSlice.Items) != 2 {
		t.Fatalf("Expected 2 items, got %d", len(withSlice.Items))
	}

	// First item
	if withSlice.Items[0].ID != "" {
		t.Errorf("Expected first item ID to be empty, got %q", withSlice.Items[0].ID)
	}
	if withSlice.Items[0].Name != "First" {
		t.Errorf("Expected first item Name to be 'First', got %q", withSlice.Items[0].Name)
	}
	if withSlice.Items[0].Description != "Desc 1" {
		t.Errorf("Expected first item Description to be 'Desc 1', got %q", withSlice.Items[0].Description)
	}

	// Second item
	if withSlice.Items[1].ID != "" {
		t.Errorf("Expected second item ID to be empty, got %q", withSlice.Items[1].ID)
	}
}

func TestUnmarshalMap(t *testing.T) {
	data := []byte(`{
		"data": {
			"task1": {"id": "1", "name": "Task 1", "description": "Desc 1"},
			"task2": {"id": "2", "name": "Task 2", "description": "Desc 2"}
		}
	}`)

	var withMap WithMap
	err := Unmarshal(data, &withMap)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if len(withMap.Data) != 2 {
		t.Fatalf("Expected 2 entries in map, got %d", len(withMap.Data))
	}

	task1, ok := withMap.Data["task1"]
	if !ok {
		t.Fatal("Expected task1 in map")
	}
	if task1.ID != "" {
		t.Errorf("Expected task1 ID to be empty, got %q", task1.ID)
	}
	if task1.Name != "Task 1" {
		t.Errorf("Expected task1 Name to be 'Task 1', got %q", task1.Name)
	}
	if task1.Description != "Desc 1" {
		t.Errorf("Expected task1 Description to be 'Desc 1', got %q", task1.Description)
	}
}

func TestUnmarshalPointer(t *testing.T) {
	data := []byte(`{
		"item": {"id": "123", "name": "Test", "description": "Desc"}
	}`)

	var withPointer WithPointer
	err := Unmarshal(data, &withPointer)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if withPointer.Item == nil {
		t.Fatal("Expected Item to be non-nil")
	}

	if withPointer.Item.ID != "" {
		t.Errorf("Expected Item ID to be empty (marshalonly-only), got %q", withPointer.Item.ID)
	}
	if withPointer.Item.Name != "Test" {
		t.Errorf("Expected Item Name to be 'Test', got %q", withPointer.Item.Name)
	}
	if withPointer.Item.Description != "Desc" {
		t.Errorf("Expected Item Description to be 'Desc', got %q", withPointer.Item.Description)
	}

	// Test with null pointer
	dataNull := []byte(`{"item": null}`)
	var withNull WithPointer
	err = Unmarshal(dataNull, &withNull)
	if err != nil {
		t.Fatalf("Unmarshal with null failed: %v", err)
	}
	if withNull.Item != nil {
		t.Error("Expected Item to be nil after unmarshaling null")
	}
}

func TestUnmarshalEmbeddedStruct(t *testing.T) {
	data := []byte(`{
		"id": "embedded-id",
		"name": "Embedded Name",
		"description": "Embedded Desc"
	}`)

	var embedded Embedded
	err := Unmarshal(data, &embedded)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	// Embedded ID should NOT be set (inherited marshalonly tag from Base)
	if embedded.ID != "" {
		t.Errorf("Expected embedded ID to be empty (marshalonly-only), got %q", embedded.ID)
	}

	// Name should be set (no directional tag)
	if embedded.Name != "Embedded Name" {
		t.Errorf("Expected embedded Name to be 'Embedded Name', got %q", embedded.Name)
	}

	// Description should be set (unmarshalonly-only)
	if embedded.Description != "Embedded Desc" {
		t.Errorf("Expected embedded Description to be 'Embedded Desc', got %q", embedded.Description)
	}
}

func TestUnmarshalIgnored(t *testing.T) {
	data := []byte(`{
		"public": "visible",
		"private": "should-be-ignored"
	}`)

	var ignored Ignored
	err := Unmarshal(data, &ignored)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if ignored.Public != "visible" {
		t.Errorf("Expected Public to be 'visible', got %q", ignored.Public)
	}
	if ignored.Private != "" {
		t.Errorf("Expected Private to be empty (json:\"-\"), got %q", ignored.Private)
	}
}

func TestUnmarshalPrimitives(t *testing.T) {
	data := []byte(`{
		"string_field": "test",
		"int_field": 42,
		"bool_field": true,
		"slice_field": ["a", "b", "c"],
		"map_field": {"x": 1, "y": 2}
	}`)

	var prim Primitive
	err := Unmarshal(data, &prim)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if prim.StringField != "test" {
		t.Errorf("Expected StringField to be 'test', got %q", prim.StringField)
	}
	if prim.IntField != 42 {
		t.Errorf("Expected IntField to be 42, got %d", prim.IntField)
	}
	if prim.BoolField != true {
		t.Errorf("Expected BoolField to be true, got %v", prim.BoolField)
	}
	if len(prim.SliceField) != 3 {
		t.Errorf("Expected SliceField to have 3 elements, got %d", len(prim.SliceField))
	}
	if prim.MapField["x"] != 1 {
		t.Errorf("Expected MapField['x'] to be 1, got %d", prim.MapField["x"])
	}
}

func TestUnmarshalInvalidunmarshalonly(t *testing.T) {
	// Test with non-pointer
	var simple Simple
	err := Unmarshal([]byte(`{}`), simple)
	if err == nil {
		t.Error("Expected error for non-pointer unmarshalonly, got none")
	}

	// Test with nil pointer
	var nilPtr *Simple
	err = Unmarshal([]byte(`{}`), nilPtr)
	if err == nil {
		t.Error("Expected error for nil pointer unmarshalonly, got none")
	}
}

func TestUnmarshalConflictingTags(t *testing.T) {
	data := []byte(`{"field": "test"}`)

	var bad BadStruct
	err := Unmarshal(data, &bad)
	if err == nil {
		t.Error("Expected error for conflicting tags, got none")
	}
	if err != ErrConflictingTags {
		t.Errorf("Expected ErrConflictingTags, got %v", err)
	}
}

type PtrEmbedTarget struct {
	*PtrBase
	Description string `json:"description,unmarshalonly"`
}

func TestUnmarshalPtrEmbeddedStruct(t *testing.T) {
	data := []byte(`{
		"id": "embedded-id",
		"name": "Embedded Name",
		"description": "Embedded Desc"
	}`)

	var v PtrEmbedTarget
	err := Unmarshal(data, &v)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if v.PtrBase == nil {
		t.Fatal("Expected PtrBase to be non-nil (embedded pointer created)")
	}

	// ID should NOT be set (marshalonly-only)
	if v.ID != "" {
		t.Errorf("Expected ID to be empty (marshalonly-only), got %q", v.ID)
	}

	// Name should be set (normal field)
	if v.Name != "Embedded Name" {
		t.Errorf("Expected Name to be 'Embedded Name', got %q", v.Name)
	}

	// Description should be set (unmarshalonly-only)
	if v.Description != "Embedded Desc" {
		t.Errorf("Expected Description to be 'Embedded Desc', got %q", v.Description)
	}
}

type InnerStruct struct {
	ID   string `json:"id,marshalonly"`
	Name string `json:"name"`
}

type WithContainerMarshalonly struct {
	Item InnerStruct `json:"item,marshalonly"`
}

func TestUnmarshalContainerWithMarshalonly(t *testing.T) {
	data := []byte(`{"item": {"id": "123", "name": "test"}}`)

	var v WithContainerMarshalonly
	err := Unmarshal(data, &v)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	// The entire 'item' field is marshalonly, so it should NOT be unmarshaled
	if v.Item.Name != "" {
		t.Error("Expected Item to be zero-valued (marshalonly tag on container field)")
	}
}

func TestUnmarshalContainerWithIgnored(t *testing.T) {
	type WithContainerIgnored struct {
		Item InnerStruct `json:"-"`
	}
	// For json:"-", the JSONKey is the Go field name "Item"
	data := []byte(`{"Item": {"name": "test"}}`)

	var v WithContainerIgnored
	err := Unmarshal(data, &v)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if v.Item.Name != "" {
		t.Error("Expected Item to be zero-valued (json:\"-\" tag on container field)")
	}
}

// BadStruct for testing error cases
type BadStruct struct {
	Field string `json:"field,marshalonly,omitempty"`
}

// Special struct for testing both marshal and unmarshal together
type RoundTripStruct struct {
	ID          string `json:"id,marshalonly"`
	Name        string `json:"name"`
	Description string `json:"description,unmarshalonly"`
	Secret      string `json:"secret,marshalonly"` // marshalonly-only field
}

func TestMarshalUnmarshalRoundTrip(t *testing.T) {
	original := RoundTripStruct{
		ID:          "123",
		Name:        "Test",
		Description: "Desc",
		Secret:      "hidden",
	}

	// Marshal
	data, err := Marshal(original)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	// Verify marshaled content
	var marshaled map[string]any
	if err := json.Unmarshal(data, &marshaled); err != nil {
		t.Fatalf("Failed to parse marshaled data: %v", err)
	}

	// Should have id, name, secret (all marshalonly or normal)
	if _, ok := marshaled["id"]; !ok {
		t.Error("Expected 'id' in marshaled marshalonly")
	}
	if _, ok := marshaled["name"]; !ok {
		t.Error("Expected 'name' in marshaled marshalonly")
	}
	if _, ok := marshaled["secret"]; !ok {
		t.Error("Expected 'secret' in marshaled marshalonly")
	}
	// Should NOT have description (unmarshalonly-only)
	if _, ok := marshaled["description"]; ok {
		t.Error("Expected 'description' NOT in marshaled marshalonly")
	}

	// Verify secret value
	if marshaled["secret"] != "hidden" {
		t.Errorf("Expected 'secret' to be 'hidden', got %v", marshaled["secret"])
	}

	// Now unmarshal back
	var roundTrip RoundTripStruct
	err = Unmarshal(data, &roundTrip)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	// ID should NOT be set (was in marshalonly but not allowed in unmarshalonly)
	if roundTrip.ID != "" {
		t.Errorf("Expected ID to be empty after unmarshal, got %q", roundTrip.ID)
	}
	// Name should be set
	if roundTrip.Name != "Test" {
		t.Errorf("Expected Name to be 'Test', got %q", roundTrip.Name)
	}
	// Description should be empty (wasn't in the JSON)
	if roundTrip.Description != "" {
		t.Errorf("Expected Description to be empty, got %q", roundTrip.Description)
	}
	// Secret should be empty (marshalonly-only with dash tag)
	if roundTrip.Secret != "" {
		t.Errorf("Expected Secret to be empty (marshalonly-only), got %q", roundTrip.Secret)
	}
}

func TestUnmarshalEmptyJSON(t *testing.T) {
	data := []byte(`{}`)

	var simple Simple
	err := Unmarshal(data, &simple)
	if err != nil {
		t.Fatalf("Unmarshal of empty JSON failed: %v", err)
	}

	// All fields should remain at zero values
	if simple.ID != "" || simple.Name != "" || simple.Description != "" {
		t.Error("Expected all fields to be empty after unmarshaling empty JSON")
	}
}

type unmarshalerStruct struct {
	Value string
}

func (u *unmarshalerStruct) UnmarshalJSON(data []byte) error {
	var m map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	u.Value = m["custom"]
	return nil
}

func TestUnmarshalerInterface(t *testing.T) {
	data := []byte(`{"custom": "from-marshalonly"}`)

	var u unmarshalerStruct
	err := Unmarshal(data, &u)
	if err != nil {
		t.Fatalf("Unmarshal with Unmarshaler failed: %v", err)
	}

	if u.Value != "from-marshalonly" {
		t.Errorf("Expected Value 'from-marshalonly', got %q", u.Value)
	}
}

func TestUnmarshalPartialFields(t *testing.T) {
	// JSON with only some fields
	data := []byte(`{
		"name": "Only Name"
	}`)

	var simple Simple
	simple.ID = "existing-id"
	simple.Description = "existing-desc"

	err := Unmarshal(data, &simple)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	// ID should remain unchanged (marshalonly-only, not in JSON)
	if simple.ID != "existing-id" {
		t.Errorf("Expected ID to remain 'existing-id', got %q", simple.ID)
	}
	// Name should be updated
	if simple.Name != "Only Name" {
		t.Errorf("Expected Name to be 'Only Name', got %q", simple.Name)
	}
	// Description should remain unchanged
	if simple.Description != "existing-desc" {
		t.Errorf("Expected Description to remain 'existing-desc', got %q", simple.Description)
	}
}
