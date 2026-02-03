package jsonpartial

import (
	"io"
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
	// Apply our marshal logic with filtering
	var data []byte
	var err error

	// Use compact Marshal if no indentation is set
	if e.indent == "" {
		data, err = Marshal(v)
	} else {
		data, err = MarshalIndent(v, e.prefix, e.indent)
	}

	if err != nil {
		return err
	}

	// Write the data
	_, err = e.writer.Write(data)
	if err != nil {
		return err
	}

	// Write newline (standard library behavior)
	_, err = e.writer.Write([]byte("\n"))
	return err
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
