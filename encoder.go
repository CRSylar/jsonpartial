package jsonpartial

import (
	"encoding/json"
	"io"
	"reflect"
)

// Encoder is a streaming JSON encoder that applies partial filtering
type Encoder struct {
	writer     io.Writer
	prefix     string
	indent     string
	escapeHTML bool
}

// NewEncoder creates a new Encoder that writes to w
func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{
		writer:     w,
		escapeHTML: true,
	}
}

// Encode writes the JSON encoding of v to the stream
// It applies partial filtering based on struct tags
func (e *Encoder) Encode(v any) error {
	ctx := newMarshalContext()
	result, err := marshalValue(reflect.ValueOf(v), ctx)
	if err != nil {
		return err
	}

	enc := json.NewEncoder(e.writer)
	enc.SetEscapeHTML(e.escapeHTML)
	if e.indent != "" {
		enc.SetIndent(e.prefix, e.indent)
	}
	return enc.Encode(result)
}

// SetIndent instructs the encoder to format each subsequent encoded value
// as if indented by the given string and prefix
func (e *Encoder) SetIndent(prefix, indent string) {
	e.prefix = prefix
	e.indent = indent
}

// SetEscapeHTML specifies whether to escape HTML characters
func (e *Encoder) SetEscapeHTML(on bool) {
	e.escapeHTML = on
}
