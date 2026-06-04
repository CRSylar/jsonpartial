package jsonpartial

import (
	"encoding/json"
	"io"
)

// Decoder is a streaming JSON decoder that applies partial filtering
type Decoder struct {
	reader    io.Reader
	decoder   *json.Decoder
	useNumber bool
}

// NewDecoder creates a new Decoder that reads from r
func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{
		reader:  r,
		decoder: json.NewDecoder(r),
	}
}

// UseNumber causes the Decoder to unmarshal a number into an any as a Number
// instead of as a float64
func (d *Decoder) UseNumber() {
	d.useNumber = true
	d.decoder.UseNumber()
}

// Decode reads the next JSON-encoded value from its unmarshalonly and stores it in v
// It applies partial filtering based on struct tags
func (d *Decoder) Decode(v any) error {
	// For structs and collections containing structs, we need to filter
	// For primitives, we can use the standard decoder

	// Read the raw JSON
	var rawData json.RawMessage
	if err := d.decoder.Decode(&rawData); err != nil {
		return err
	}

	// Apply our unmarshal logic with filtering
	return Unmarshal(rawData, v)
}

// InputOffset returns the input stream byte offset of the current decoder position
func (d *Decoder) InputOffset() int64 {
	return d.decoder.InputOffset()
}

// Token returns the next JSON token in the unmarshalonly stream
// This provides low-level access for advanced use cases
func (d *Decoder) Token() (json.Token, error) {
	return d.decoder.Token()
}

// More reports whether there are more elements in the current array or object being parsed
func (d *Decoder) More() bool {
	return d.decoder.More()
}

// Buffered returns a reader of the data remaining in the Decoder's buffer
func (d *Decoder) Buffered() io.Reader {
	return d.decoder.Buffered()
}

// DisallowUnknownFields causes the Decoder to return an error when the destination
// is a struct and the unmarshalonly contains object keys which do not match any non-ignored
// exported fields in the destination
func (d *Decoder) DisallowUnknownFields() {
	d.decoder.DisallowUnknownFields()
}
