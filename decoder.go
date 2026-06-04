package jsonpartial

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
)

// Decoder is a streaming JSON decoder that applies partial filtering
type Decoder struct {
	reader                io.Reader
	decoder               *json.Decoder
	useNumber             bool
	disallowUnknownFields bool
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
	var rawData json.RawMessage
	if err := d.decoder.Decode(&rawData); err != nil {
		return err
	}

	if d.disallowUnknownFields {
		return decodeWithUnknownCheck(rawData, v)
	}
	return Unmarshal(rawData, v)
}

func decodeWithUnknownCheck(data []byte, v any) error {
	if u, ok := v.(json.Unmarshaler); ok {
		return u.UnmarshalJSON(data)
	}

	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("jsonpartial: Decode requires a non-nil pointer, got %T", v)
	}

	elem := rv.Elem()
	switch elem.Kind() {
	case reflect.Struct:
		return unmarshalStruct(data, elem, true)
	case reflect.Slice:
		return unmarshalSlice(data, elem, true)
	case reflect.Map:
		return unmarshalMap(data, elem, true)
	default:
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		return dec.Decode(v)
	}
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
	d.disallowUnknownFields = true
	d.decoder.DisallowUnknownFields()
}
