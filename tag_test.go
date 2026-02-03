package jsonpartial

import (
	"reflect"
	"testing"
)

func TestParseTag(t *testing.T) {
	tests := []struct {
		name    string
		field   reflect.StructField
		want    FieldTag
		wantErr bool
		errType error
	}{
		{
			name: "no json tag",
			field: reflect.StructField{
				Name: "ID",
				Tag:  "",
			},
			want: FieldTag{},
		},
		{
			name: "ignore tag",
			field: reflect.StructField{
				Name: "Secret",
				Tag:  reflect.StructTag(`json:"-"`),
			},
			want: FieldTag{MustBeIgnored: true},
		},
		{
			name: "normal tag - both directions",
			field: reflect.StructField{
				Name: "Name",
				Tag:  reflect.StructTag(`json:"name"`),
			},
			want: FieldTag{Name: "name"},
		},
		{
			name: "output only",
			field: reflect.StructField{
				Name: "ID",
				Tag:  reflect.StructTag(`json:"id,output"`),
			},
			want: FieldTag{
				Name:      "id",
				HasOutput: true,
			},
		},
		{
			name: "input only",
			field: reflect.StructField{
				Name: "Description",
				Tag:  reflect.StructTag(`json:"description,input"`),
			},
			want: FieldTag{
				Name:     "description",
				HasInput: true,
			},
		},
		{
			name: "both input and output - should cancel out",
			field: reflect.StructField{
				Name: "Status",
				Tag:  reflect.StructTag(`json:"status,input,output"`),
			},
			want: FieldTag{
				Name:      "status",
				HasInput:  false, // reset because both present
				HasOutput: false, // reset because both present
			},
		},
		{
			name: "output with omitempty - should error",
			field: reflect.StructField{
				Name: "ID",
				Tag:  reflect.StructTag(`json:"id,output,omitempty"`),
			},
			wantErr: true,
			errType: ErrConflictingTags,
		},
		{
			name: "input with omitzero - should error",
			field: reflect.StructField{
				Name: "ID",
				Tag:  reflect.StructTag(`json:"id,input,omitzero"`),
			},
			wantErr: true,
			errType: ErrConflictingTags,
		},
		{
			name: "multiple options",
			field: reflect.StructField{
				Name: "CreatedAt",
				Tag:  reflect.StructTag(`json:"created_at,output"`),
			},
			want: FieldTag{
				Name:      "created_at",
				HasOutput: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseTag(tt.field.Tag)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ParseTag() expected error but got none")
					return
				}
				if tt.errType != nil && err != tt.errType {
					t.Errorf("ParseTag() error = %v, want %v", err, tt.errType)
				}
				return
			}

			if err != nil {
				t.Errorf("ParseTag() unexpected error = %v", err)
				return
			}

			if got != tt.want {
				t.Errorf("ParseTag() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestShouldMarshal(t *testing.T) {
	tests := []struct {
		name string
		ft   FieldTag
		want bool
	}{
		{
			name: "normal field - should marshal",
			ft:   FieldTag{Name: "name"},
			want: true,
		},
		{
			name: "output only - should marshal",
			ft:   FieldTag{Name: "id", HasOutput: true},
			want: true,
		},
		{
			name: "input only - should NOT marshal",
			ft:   FieldTag{Name: "description", HasInput: true},
			want: false,
		},
		{
			name: "ignored field - should NOT marshal",
			ft:   FieldTag{MustBeIgnored: true},
			want: false,
		},
		{
			name: "both input and output (canceled) - should marshal normally",
			ft:   FieldTag{Name: "status", HasInput: false, HasOutput: false},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.ft.ShouldMarshal(); got != tt.want {
				t.Errorf("ShouldMarshal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestShouldUnmarshal(t *testing.T) {
	tests := []struct {
		name string
		ft   FieldTag
		want bool
	}{
		{
			name: "normal field - should unmarshal",
			ft:   FieldTag{Name: "name"},
			want: true,
		},
		{
			name: "input only - should unmarshal",
			ft:   FieldTag{Name: "description", HasInput: true},
			want: true,
		},
		{
			name: "output only - should NOT unmarshal",
			ft:   FieldTag{Name: "id", HasOutput: true},
			want: false,
		},
		{
			name: "ignored field - should NOT unmarshal",
			ft:   FieldTag{MustBeIgnored: true},
			want: false,
		},
		{
			name: "both input and output (canceled) - should unmarshal normally",
			ft:   FieldTag{Name: "status", HasInput: false, HasOutput: false},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.ft.ShouldUnmarshal(); got != tt.want {
				t.Errorf("ShouldUnmarshal() = %v, want %v", got, tt.want)
			}
		})
	}
}
