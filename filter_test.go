package jsonpartial

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestProcessNestedMap(t *testing.T) {
	input := json.RawMessage(`{"id":"123","name":"test","description":"desc"}`)

	got, err := processNestedMap(input, reflect.TypeOf(Simple{}))
	if err != nil {
		t.Fatalf("processNestedMap() unexpected error: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(got, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if _, ok := result["id"]; ok {
		t.Error("Expected 'id' to be removed (marshalonly)")
	}
	if result["name"] != "test" {
		t.Errorf("Expected 'name' to be 'test', got %v", result["name"])
	}
	if _, ok := result["description"]; !ok {
		t.Error("Expected 'description' to be kept (unmarshalonly, not filtered out)")
	}
}

func TestProcessNestedMap_InvalidJSON(t *testing.T) {
	input := json.RawMessage(`{invalid}`)

	_, err := processNestedMap(input, reflect.TypeOf(Simple{}))
	if err == nil {
		t.Error("Expected error for invalid JSON, got none")
	}
}

func TestFilterNestedStructField(t *testing.T) {
	rawMap := map[string]json.RawMessage{
		"item": json.RawMessage(`{"id":"123","name":"test","description":"desc"}`),
	}

	err := filterNestedStructField(rawMap, "item", reflect.TypeOf(Simple{}))
	if err != nil {
		t.Fatalf("filterNestedStructField() unexpected error: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(rawMap["item"], &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if _, ok := result["id"]; ok {
		t.Error("Expected 'id' to be removed (marshalonly)")
	}
}

func TestFilterNestedStructField_MissingKey(t *testing.T) {
	rawMap := map[string]json.RawMessage{}

	err := filterNestedStructField(rawMap, "nonexistent", reflect.TypeOf(Simple{}))
	if err != nil {
		t.Errorf("Expected no error for missing key, got %v", err)
	}
}

func TestFilterSliceField_StructSlice(t *testing.T) {
	rawMap := map[string]json.RawMessage{
		"items": json.RawMessage(`[
			{"id":"1","name":"A","description":"desc1"},
			{"id":"2","name":"B","description":"desc2"}
		]`),
	}

	err := filterSliceField(rawMap, "items", reflect.TypeOf([]Simple{}))
	if err != nil {
		t.Fatalf("filterSliceField() unexpected error: %v", err)
	}

	var items []map[string]any
	if err := json.Unmarshal(rawMap["items"], &items); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	for i, item := range items {
		if item["name"] == "" {
			t.Errorf("Item %d: expected name to be present", i)
		}
		if _, ok := item["id"]; ok {
			t.Errorf("Item %d: expected 'id' to be removed (marshalonly)", i)
		}
	}
}

func TestFilterSliceField_PointerSlice(t *testing.T) {
	rawMap := map[string]json.RawMessage{
		"items": json.RawMessage(`[
			{"id":"1","name":"A","description":"desc1"},
			null,
			{"id":"3","name":"C","description":"desc3"}
		]`),
	}

	err := filterSliceField(rawMap, "items", reflect.TypeOf([]*Simple{}))
	if err != nil {
		t.Fatalf("filterSliceField() unexpected error: %v", err)
	}

	var items []map[string]any
	if err := json.Unmarshal(rawMap["items"], &items); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if len(items) != 3 {
		t.Fatalf("Expected 3 items, got %d", len(items))
	}

	if items[1] != nil {
		t.Error("Expected second item to be null")
	}

	for i := 0; i < len(items); i += 2 {
		if _, ok := items[i]["id"]; ok {
			t.Errorf("Item %d: expected 'id' to be removed (marshalonly)", i)
		}
	}
}

func TestFilterSliceField_PrimitiveSlice(t *testing.T) {
	rawMap := map[string]json.RawMessage{
		"items": json.RawMessage(`["a","b","c"]`),
	}

	err := filterSliceField(rawMap, "items", reflect.TypeOf([]string{}))
	if err != nil {
		t.Fatalf("filterSliceField() unexpected error: %v", err)
	}

	var items []string
	if err := json.Unmarshal(rawMap["items"], &items); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if len(items) != 3 {
		t.Errorf("Expected 3 items, got %d", len(items))
	}
}

func TestFilterSliceField_MissingKey(t *testing.T) {
	rawMap := map[string]json.RawMessage{}

	err := filterSliceField(rawMap, "nonexistent", reflect.TypeOf([]Simple{}))
	if err != nil {
		t.Errorf("Expected no error for missing key, got %v", err)
	}
}

func TestFilterMapField_StructMap(t *testing.T) {
	rawMap := map[string]json.RawMessage{
		"data": json.RawMessage(`{
			"a": {"id":"1","name":"A","description":"desc1"},
			"b": {"id":"2","name":"B","description":"desc2"}
		}`),
	}

	err := filterMapField(rawMap, "data", reflect.TypeOf(map[string]Simple{}))
	if err != nil {
		t.Fatalf("filterMapField() unexpected error: %v", err)
	}

	var data map[string]map[string]any
	if err := json.Unmarshal(rawMap["data"], &data); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	for k, v := range data {
		if v["name"] == "" {
			t.Errorf("Key %q: expected name to be present", k)
		}
		if _, ok := v["id"]; ok {
			t.Errorf("Key %q: expected 'id' to be removed (marshalonly)", k)
		}
	}
}

func TestFilterMapField_PointerMap(t *testing.T) {
	rawMap := map[string]json.RawMessage{
		"data": json.RawMessage(`{
			"a": {"id":"1","name":"A","description":"desc1"},
			"b": null,
			"c": {"id":"3","name":"C","description":"desc3"}
		}`),
	}

	err := filterMapField(rawMap, "data", reflect.TypeOf(map[string]*Simple{}))
	if err != nil {
		t.Fatalf("filterMapField() unexpected error: %v", err)
	}

	var data map[string]map[string]any
	if err := json.Unmarshal(rawMap["data"], &data); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if data["b"] != nil {
		t.Error("Expected key 'b' to be null")
	}

	for k, v := range data {
		if v == nil {
			continue
		}
		if _, ok := v["id"]; ok {
			t.Errorf("Key %q: expected 'id' to be removed (marshalonly)", k)
		}
	}
}

func TestFilterMapField_PrimitiveMap(t *testing.T) {
	rawMap := map[string]json.RawMessage{
		"data": json.RawMessage(`{"x":1,"y":2}`),
	}

	err := filterMapField(rawMap, "data", reflect.TypeOf(map[string]int{}))
	if err != nil {
		t.Fatalf("filterMapField() unexpected error: %v", err)
	}

	var data map[string]int
	if err := json.Unmarshal(rawMap["data"], &data); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if data["x"] != 1 {
		t.Errorf("Expected data['x'] to be 1, got %d", data["x"])
	}
}

func TestFilterMapField_MissingKey(t *testing.T) {
	rawMap := map[string]json.RawMessage{}

	err := filterMapField(rawMap, "nonexistent", reflect.TypeOf(map[string]Simple{}))
	if err != nil {
		t.Errorf("Expected no error for missing key, got %v", err)
	}
}

func TestFilterPointerField_NonNull(t *testing.T) {
	rawMap := map[string]json.RawMessage{
		"item": json.RawMessage(`{"id":"123","name":"test","description":"desc"}`),
	}

	err := filterPointerField(rawMap, "item", reflect.TypeOf(&Simple{}))
	if err != nil {
		t.Fatalf("filterPointerField() unexpected error: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(rawMap["item"], &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if _, ok := result["id"]; ok {
		t.Error("Expected 'id' to be removed (marshalonly)")
	}
	if result["name"] != "test" {
		t.Errorf("Expected 'name' to be 'test', got %v", result["name"])
	}
}

func TestFilterPointerField_Null(t *testing.T) {
	rawMap := map[string]json.RawMessage{
		"item": json.RawMessage(`null`),
	}

	err := filterPointerField(rawMap, "item", reflect.TypeOf(&Simple{}))
	if err != nil {
		t.Fatalf("filterPointerField() unexpected error: %v", err)
	}

	var result *map[string]any
	if err := json.Unmarshal(rawMap["item"], &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}
	if result != nil {
		t.Error("Expected result to remain null")
	}
}

func TestFilterPointerField_NonStructPointer(t *testing.T) {
	rawMap := map[string]json.RawMessage{
		"item": json.RawMessage(`42`),
	}

	err := filterPointerField(rawMap, "item", reflect.TypeOf((*int)(nil)))
	if err != nil {
		t.Fatalf("filterPointerField() unexpected error: %v", err)
	}

	var result int
	if err := json.Unmarshal(rawMap["item"], &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}
	if result != 42 {
		t.Errorf("Expected result to be 42, got %d", result)
	}
}

func TestFilterPointerField_MissingKey(t *testing.T) {
	rawMap := map[string]json.RawMessage{}

	err := filterPointerField(rawMap, "nonexistent", reflect.TypeOf(&Simple{}))
	if err != nil {
		t.Errorf("Expected no error for missing key, got %v", err)
	}
}

type FilterFieldTest struct {
	Name     string `json:"name"`
	Password string `json:"password,marshalonly"`
}

type FilterContainerFields struct {
	Item Simple `json:"item,marshalonly"`
}

func TestFilterFieldByKind_NonContainerDeletesMarshalonly(t *testing.T) {
	rawMap := map[string]json.RawMessage{
		"name":     json.RawMessage(`"test"`),
		"password": json.RawMessage(`"secret"`),
	}

	ft := reflect.TypeOf(FilterFieldTest{})
	passwordField, _ := ft.FieldByName("Password")

	err := filterFieldByKind(rawMap, "password", passwordField.Type, FieldTag{HasMarshalOnly: true})
	if err != nil {
		t.Fatalf("filterFieldByKind() unexpected error: %v", err)
	}

	if _, ok := rawMap["password"]; ok {
		t.Error("Expected 'password' to be deleted (marshalonly)")
	}
	if _, ok := rawMap["name"]; !ok {
		t.Error("Expected 'name' to remain")
	}
}

func TestFilterFieldByKind_NonContainerKeepsNormal(t *testing.T) {
	rawMap := map[string]json.RawMessage{
		"name": json.RawMessage(`"test"`),
	}

	ft := reflect.TypeOf(FilterFieldTest{})
	nameField, _ := ft.FieldByName("Name")

	err := filterFieldByKind(rawMap, "name", nameField.Type, FieldTag{Name: "name"})
	if err != nil {
		t.Fatalf("filterFieldByKind() unexpected error: %v", err)
	}

	if _, ok := rawMap["name"]; !ok {
		t.Error("Expected 'name' to remain (normal field)")
	}
}

func TestFilterFieldByKind_StructFieldWithMarshalonlyDeletes(t *testing.T) {
	rawMap := map[string]json.RawMessage{
		"item": json.RawMessage(`{"id":"1","name":"test","description":"desc"}`),
	}

	ft := reflect.TypeOf(FilterContainerFields{})
	itemField, _ := ft.FieldByName("Item")

	err := filterFieldByKind(rawMap, "item", itemField.Type, FieldTag{Name: "item", HasMarshalOnly: true})
	if err != nil {
		t.Fatalf("filterFieldByKind() unexpected error: %v", err)
	}

	// Struct field with marshalonly: key should be deleted entirely
	if _, ok := rawMap["item"]; ok {
		t.Error("Expected 'item' to be deleted (marshalonly on struct field)")
	}
}

func TestFilterFieldByKind_ContainerWithMarshalonlyDeletesKey(t *testing.T) {
	tests := []struct {
		name     string
		ft       reflect.Type
		key      string
		rawValue string
	}{
		{"struct", reflect.TypeOf(struct{ Name string }{}), "field", `{"name":"test"}`},
		{"slice", reflect.TypeOf([]struct{ Name string }{}), "field", `[{"name":"test"}]`},
		{"map", reflect.TypeOf(map[string]struct{ Name string }{}), "field", `{"k":{"name":"test"}}`},
		{"pointer", reflect.TypeOf(&struct{ Name string }{}), "field", `{"name":"test"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rawMap := map[string]json.RawMessage{
				tt.key: json.RawMessage(tt.rawValue),
			}

			err := filterFieldByKind(rawMap, tt.key, tt.ft, FieldTag{HasMarshalOnly: true})
			if err != nil {
				t.Fatalf("filterFieldByKind() unexpected error: %v", err)
			}
			if _, ok := rawMap[tt.key]; ok {
				t.Errorf("Expected '%s' key to be deleted (marshalonly tag)", tt.key)
			}
		})
	}
}

func TestFilterFieldByKind_ContainerWithIgnoredDeletesKey(t *testing.T) {
	tests := []struct {
		name     string
		ft       reflect.Type
		rawValue string
	}{
		{"struct", reflect.TypeOf(struct{ Name string }{}), `{"name":"test"}`},
		{"slice", reflect.TypeOf([]struct{ Name string }{}), `[{"name":"test"}]`},
		{"map", reflect.TypeOf(map[string]struct{ Name string }{}), `{"k":{"name":"test"}}`},
		{"pointer", reflect.TypeOf(&struct{ Name string }{}), `{"name":"test"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rawMap := map[string]json.RawMessage{
				"field": json.RawMessage(tt.rawValue),
			}

			err := filterFieldByKind(rawMap, "field", tt.ft, FieldTag{MustBeIgnored: true})
			if err != nil {
				t.Fatalf("filterFieldByKind() unexpected error: %v", err)
			}
			if _, ok := rawMap["field"]; ok {
				t.Errorf("Expected 'field' key to be deleted (json:\"-\" tag)")
			}
		})
	}
}

func TestParseOptions(t *testing.T) {
	tests := []struct {
		name    string
		options []string
		want    FieldTag
	}{
		{
			name:    "marshalonly",
			options: []string{"marshalonly"},
			want:    FieldTag{HasMarshalOnly: true},
		},
		{
			name:    "unmarshalonly",
			options: []string{"unmarshalonly"},
			want:    FieldTag{HasUnmarshalOnly: true},
		},
		{
			name:    "omitempty",
			options: []string{"omitempty"},
			want:    FieldTag{HasOmitempty: true},
		},
		{
			name:    "omitzero",
			options: []string{"omitzero"},
			want:    FieldTag{HasOmitzero: true},
		},
		{
			name:    "multiple options",
			options: []string{"unmarshalonly", "marshalonly"},
			want:    FieldTag{HasUnmarshalOnly: true, HasMarshalOnly: true},
		},
		{
			name:    "unknown option ignored",
			options: []string{"unknown"},
			want:    FieldTag{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got FieldTag
			parseOptions(&got, tt.options)
			if got != tt.want {
				t.Errorf("parseOptions() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
