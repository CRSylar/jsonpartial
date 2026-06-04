package jsonpartial

import (
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func TestDecoderBasicStruct(t *testing.T) {
	jsonData := `{"id": "123", "name": "Test Task", "description": "This is a test"}`
	decoder := NewDecoder(strings.NewReader(jsonData))

	var simple Simple
	err := decoder.Decode(&simple)
	if err != nil {
		t.Fatalf("Decoder.Decode failed: %v", err)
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

func TestDecoderArray(t *testing.T) {
	jsonData := `[
		{"id": "1", "name": "First", "description": "Desc 1"},
		{"id": "2", "name": "Second", "description": "Desc 2"}
	]`
	decoder := NewDecoder(strings.NewReader(jsonData))

	var items []Simple
	err := decoder.Decode(&items)
	if err != nil {
		t.Fatalf("Decoder.Decode failed: %v", err)
	}

	if len(items) != 2 {
		t.Fatalf("Expected 2 items, got %d", len(items))
	}

	// Check first item
	if items[0].ID != "" {
		t.Errorf("Expected first item ID to be empty, got %q", items[0].ID)
	}
	if items[0].Name != "First" {
		t.Errorf("Expected first item Name to be 'First', got %q", items[0].Name)
	}
	if items[0].Description != "Desc 1" {
		t.Errorf("Expected first item Description to be 'Desc 1', got %q", items[0].Description)
	}

	// Check second item
	if items[1].ID != "" {
		t.Errorf("Expected second item ID to be empty, got %q", items[1].ID)
	}
}

func TestDecoderToken(t *testing.T) {
	jsonData := `{"id": "123", "name": "Test"}`
	decoder := NewDecoder(strings.NewReader(jsonData))

	// Read first token (should be Delim: {)
	token, err := decoder.Token()
	if err != nil {
		t.Fatalf("Decoder.Token failed: %v", err)
	}

	delim, ok := token.(json.Delim)
	if !ok || delim != '{' {
		t.Errorf("Expected opening brace, got %v", token)
	}

	// Read "id" key
	token, err = decoder.Token()
	if err != nil {
		t.Fatalf("Decoder.Token failed: %v", err)
	}
	if token != "id" {
		t.Errorf("Expected 'id', got %v", token)
	}

	// Read "123" value
	token, err = decoder.Token()
	if err != nil {
		t.Fatalf("Decoder.Token failed: %v", err)
	}
	if token != "123" {
		t.Errorf("Expected '123', got %v", token)
	}
}

func TestDecoderMore(t *testing.T) {
	jsonData := `{"items": [{"id": "1", "name": "First", "description": "Desc 1"}]}`
	decoder := NewDecoder(strings.NewReader(jsonData))

	// Read opening brace
	_, err := decoder.Token()
	if err != nil {
		t.Fatalf("Decoder.Token failed: %v", err)
	}

	// Read "items" key
	_, err = decoder.Token()
	if err != nil {
		t.Fatalf("Decoder.Token failed: %v", err)
	}

	// Read opening bracket
	_, err = decoder.Token()
	if err != nil {
		t.Fatalf("Decoder.Token failed: %v", err)
	}

	// Check More()
	if !decoder.More() {
		t.Error("Expected More() to return true for non-empty array")
	}

	// Decode the array element
	var item Simple
	err = decoder.Decode(&item)
	if err != nil {
		t.Fatalf("Decoder.Decode failed: %v", err)
	}

	if item.Name != "First" {
		t.Errorf("Expected item Name to be 'First', got %q", item.Name)
	}

	// Now More() should return false (end of array)
	if decoder.More() {
		t.Error("Expected More() to return false for end of array")
	}
}

func TestDecoderUseNumber(t *testing.T) {
	jsonData := `{"value": 12345678901234567890}`
	decoder := NewDecoder(strings.NewReader(jsonData))
	decoder.UseNumber()

	// Use Token() to read the JSON structure
	// Read opening brace
	_, err := decoder.Token()
	if err != nil {
		t.Fatalf("Decoder.Token failed: %v", err)
	}

	// Read "value" key
	_, err = decoder.Token()
	if err != nil {
		t.Fatalf("Decoder.Token failed: %v", err)
	}

	// Read the number value
	token, err := decoder.Token()
	if err != nil {
		t.Fatalf("Decoder.Token failed: %v", err)
	}

	// Should be a json.Number, not float64
	num, ok := token.(json.Number)
	if !ok {
		t.Errorf("Expected json.Number, got %T", token)
	} else {
		// Verify we can get the string representation
		numStr := num.String()
		if numStr != "12345678901234567890" {
			t.Errorf("Expected number string '12345678901234567890', got %q", numStr)
		}
	}
}

type KnownFields struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

func TestDecoderDisallowUnknownFields(t *testing.T) {
	t.Run("unknown_field_returns_error", func(t *testing.T) {
		jsonData := `{"name": "Test", "value": 42, "unknown": "should-fail"}`
		decoder := NewDecoder(strings.NewReader(jsonData))
		decoder.DisallowUnknownFields()

		var v KnownFields
		err := decoder.Decode(&v)
		if err == nil {
			t.Error("Expected error for unknown field with DisallowUnknownFields, got nil")
		}
	})

	t.Run("no_unknown_field_succeeds", func(t *testing.T) {
		jsonData := `{"name": "Test", "value": 42}`
		decoder := NewDecoder(strings.NewReader(jsonData))
		decoder.DisallowUnknownFields()

		var v KnownFields
		err := decoder.Decode(&v)
		if err != nil {
			t.Fatalf("Decode failed: %v", err)
		}
		if v.Name != "Test" || v.Value != 42 {
			t.Errorf("Expected {Test, 42}, got {%q, %d}", v.Name, v.Value)
		}
	})

	t.Run("without_flag_unknown_field_allowed", func(t *testing.T) {
		jsonData := `{"name": "Test", "value": 42, "unknown": "fine"}`
		decoder := NewDecoder(strings.NewReader(jsonData))

		var v KnownFields
		err := decoder.Decode(&v)
		if err != nil {
			t.Fatalf("Decode failed: %v", err)
		}
		if v.Name != "Test" || v.Value != 42 {
			t.Errorf("Expected {Test, 42}, got {%q, %d}", v.Name, v.Value)
		}
	})
}

func TestDecoderNestedStruct(t *testing.T) {
	jsonData := `{
		"simple": {"id": "456", "name": "Nested Task", "description": "Nested description"},
		"count": 42
	}`
	decoder := NewDecoder(strings.NewReader(jsonData))

	var nested Nested
	err := decoder.Decode(&nested)
	if err != nil {
		t.Fatalf("Decoder.Decode failed: %v", err)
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

func TestDecoderMultipleValues(t *testing.T) {
	jsonData := `{"id": "1", "name": "First"}{"id": "2", "name": "Second"}`
	decoder := NewDecoder(strings.NewReader(jsonData))

	var first Simple
	err := decoder.Decode(&first)
	if err != nil {
		t.Fatalf("First Decode failed: %v", err)
	}
	if first.Name != "First" {
		t.Errorf("Expected first Name to be 'First', got %q", first.Name)
	}

	var second Simple
	err = decoder.Decode(&second)
	if err != nil {
		t.Fatalf("Second Decode failed: %v", err)
	}
	if second.Name != "Second" {
		t.Errorf("Expected second Name to be 'Second', got %q", second.Name)
	}
}

func TestDecoderMap(t *testing.T) {
	jsonData := `{
		"data": {
			"task1": {"id": "1", "name": "Task 1", "description": "Desc 1"},
			"task2": {"id": "2", "name": "Task 2", "description": "Desc 2"}
		}
	}`
	decoder := NewDecoder(strings.NewReader(jsonData))

	var withMap WithMap
	err := decoder.Decode(&withMap)
	if err != nil {
		t.Fatalf("Decoder.Decode failed: %v", err)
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
}

func TestDecoderPointer(t *testing.T) {
	jsonData := `{"item": {"id": "123", "name": "Test", "description": "Desc"}}`
	decoder := NewDecoder(strings.NewReader(jsonData))

	var withPointer WithPointer
	err := decoder.Decode(&withPointer)
	if err != nil {
		t.Fatalf("Decoder.Decode failed: %v", err)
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
}

func TestDecoderBuffered(t *testing.T) {
	jsonData := `{"id": "123", "name": "Test"}{"id": "456", "name": "Second"}`
	decoder := NewDecoder(strings.NewReader(jsonData))

	// Decode first value
	var first Simple
	err := decoder.Decode(&first)
	if err != nil {
		t.Fatalf("First Decode failed: %v", err)
	}

	// Check if there's buffered data remaining
	buffered := decoder.Buffered()
	if buffered == nil {
		t.Fatal("Expected Buffered() to return remaining data")
	}

	// Read remaining data
	remaining, err := io.ReadAll(buffered)
	if err != nil {
		t.Fatalf("Failed to read buffered data: %v", err)
	}

	// Should contain the second JSON object
	if !strings.Contains(string(remaining), `"id": "456"`) {
		t.Errorf("Expected buffered data to contain second object, got: %s", string(remaining))
	}
}

func TestDecoderEmptyJSON(t *testing.T) {
	jsonData := `{}`
	decoder := NewDecoder(strings.NewReader(jsonData))

	var simple Simple
	err := decoder.Decode(&simple)
	if err != nil {
		t.Fatalf("Decoder.Decode of empty JSON failed: %v", err)
	}

	// All fields should remain at zero values
	if simple.ID != "" || simple.Name != "" || simple.Description != "" {
		t.Error("Expected all fields to be empty after decoding empty JSON")
	}
}

func TestDecoderPrimitive(t *testing.T) {
	jsonData := `{"string_field": "test", "int_field": 42, "bool_field": true}`
	decoder := NewDecoder(strings.NewReader(jsonData))

	var prim Primitive
	err := decoder.Decode(&prim)
	if err != nil {
		t.Fatalf("Decoder.Decode failed: %v", err)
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
}

func TestDecoderInputOffset(t *testing.T) {
	jsonData := `{"name": "first"}{"name": "second"}`
	decoder := NewDecoder(strings.NewReader(jsonData))

	if offset := decoder.InputOffset(); offset != 0 {
		t.Errorf("Expected initial offset 0, got %d", offset)
	}

	var s1 Simple
	if err := decoder.Decode(&s1); err != nil {
		t.Fatalf("First Decode failed: %v", err)
	}

	offset := decoder.InputOffset()
	if offset <= 0 {
		t.Errorf("Expected offset > 0 after decode, got %d", offset)
	}

	if !decoder.More() {
		t.Error("Expected more data after first decode")
	}
}
