// Package binary writes and reads values as bytes: variable-length integers, fixed-width
// integers and strings. A Reader never panics on bytes that are cut off or wrong: it keeps the
// first error and returns zero values after it, so a decoder reads everything it needs and looks at
// Err once. It imports nothing of the project.
package binary

import (
	stdbinary "encoding/binary"
	"errors"
)

// ErrShort is the error of a Reader that was asked for more bytes than there are.
var ErrShort = errors.New("codec/binary: the bytes end before the value does")

// ErrBadValue is the error of a Reader that found bytes that are not a value of the kind asked for.
var ErrBadValue = errors.New("codec/binary: the bytes are not a value of that kind")

// Writer appends values to a slice of bytes.
type Writer struct{ B []byte }

// Uint8 appends one byte.
func (writer *Writer) Uint8(v uint8) { writer.B = append(writer.B, v) }

// Bool appends one byte: 1 for true and 0 for false.
func (writer *Writer) Bool(v bool) {
	if v {
		writer.B = append(writer.B, 1)
		return
	}
	writer.B = append(writer.B, 0)
}

// Uvarint appends an unsigned integer in 1 to 10 bytes; small values take one.
func (writer *Writer) Uvarint(v uint64) { writer.B = stdbinary.AppendUvarint(writer.B, v) }

// Varint appends a signed integer in 1 to 10 bytes; values near zero take one.
func (writer *Writer) Varint(v int64) { writer.B = stdbinary.AppendVarint(writer.B, v) }

// Fixed64 appends an unsigned integer in 8 bytes, for values that are spread over all 64 bits, like
// a hash.
func (writer *Writer) Fixed64(v uint64) {
	writer.B = stdbinary.LittleEndian.AppendUint64(writer.B, v)
}

// String appends the length of the string and then its bytes.
func (writer *Writer) String(s string) {
	writer.Uvarint(uint64(len(s)))
	writer.B = append(writer.B, s...)
}

// Bytes appends the length of the bytes and then the bytes.
func (writer *Writer) Bytes(b []byte) {
	writer.Uvarint(uint64(len(b)))
	writer.B = append(writer.B, b...)
}

// Reader reads values from bytes.
type Reader struct {
	b   []byte
	err error
}

// NewReader makes a Reader of b.
func NewReader(b []byte) *Reader { return &Reader{b: b} }

// Err is the first error, or nil.
func (reader *Reader) Err() error { return reader.err }

// Left is how many bytes have not been read.
func (reader *Reader) Left() int { return len(reader.b) }

// Uint8 reads one byte.
func (reader *Reader) Uint8() uint8 {
	if len(reader.b) < 1 {
		reader.fail(ErrShort)
		return 0
	}
	v := reader.b[0]
	reader.b = reader.b[1:]
	return v
}

// Bool reads what Writer.Bool wrote. A byte that is neither 0 nor 1 is a bad value.
func (reader *Reader) Bool() bool {
	switch reader.Uint8() {
	case 0:
		return false
	case 1:
		return true
	}
	reader.fail(ErrBadValue)
	return false
}

// Uvarint reads what Writer.Uvarint wrote.
func (reader *Reader) Uvarint() uint64 {
	v, n := stdbinary.Uvarint(reader.b)
	if n == 0 {
		reader.fail(ErrShort)
		return 0
	}
	if n < 0 {
		reader.fail(ErrBadValue)
		return 0
	}
	reader.b = reader.b[n:]
	return v
}

// Varint reads what Writer.Varint wrote.
func (reader *Reader) Varint() int64 {
	v, n := stdbinary.Varint(reader.b)
	if n == 0 {
		reader.fail(ErrShort)
		return 0
	}
	if n < 0 {
		reader.fail(ErrBadValue)
		return 0
	}
	reader.b = reader.b[n:]
	return v
}

// Uint reads what Writer.Uvarint wrote as a T. A number that does not fit in T is a bad value: the
// data is wrong, and it is not cut down to the low bits.
func (reader *Reader) Uint[T ~uint8 | ~uint16 | ~uint32 | ~uint64]() T {
	v := reader.Uvarint()
	if t := T(v); uint64(t) != v {
		reader.fail(ErrBadValue)
		return 0
	}
	return T(v)
}

// Int reads what Writer.Varint wrote as a T. A number that does not fit in T is a bad value.
func (reader *Reader) Int[T ~int8 | ~int16 | ~int32 | ~int64]() T {
	v := reader.Varint()
	if t := T(v); int64(t) != v {
		reader.fail(ErrBadValue)
		return 0
	}
	return T(v)
}

// Fixed64 reads what Writer.Fixed64 wrote.
func (reader *Reader) Fixed64() uint64 {
	if len(reader.b) < 8 {
		reader.fail(ErrShort)
		return 0
	}
	v := stdbinary.LittleEndian.Uint64(reader.b)
	reader.b = reader.b[8:]
	return v
}

// String reads what Writer.String wrote.
func (reader *Reader) String() string {
	n := reader.Uvarint()
	if reader.err != nil {
		return ""
	}
	if n > uint64(len(reader.b)) {
		reader.fail(ErrShort)
		return ""
	}
	s := string(reader.b[:n])
	reader.b = reader.b[n:]
	return s
}

// Bytes reads what Writer.Bytes wrote, as a view of the bytes of the Reader, not a copy: it is good
// for as long as they are.
func (reader *Reader) Bytes() []byte {
	n := reader.Uvarint()
	if reader.err != nil {
		return nil
	}
	if n > uint64(len(reader.b)) {
		reader.fail(ErrShort)
		return nil
	}
	b := reader.b[:n:n]
	reader.b = reader.b[n:]
	return b
}

func (reader *Reader) fail(err error) {
	if reader.err == nil {
		reader.err = err
	}
	reader.b = nil
}
