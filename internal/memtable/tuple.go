package memtable

import (
	"encoding/binary"
	"errors"
)

type Tuple struct {
	Key   string
	Value []byte
}

// NewTupleFromBytes decodes the first tuple in bytes. Any bytes after that
// tuple are left for the caller to decode as the next tuple.
func NewTupleFromBytes(bytes []byte) (Tuple, error) {
	t, _, err := DecodeTuple(bytes)
	return t, err
}

// DecodeTuple decodes the first tuple and returns the number of bytes consumed.
func DecodeTuple(bytes []byte) (Tuple, int, error) {
	t := Tuple{}
	if len(bytes) < 8 {
		return t, 0, errors.New("decode tuple: header is incomplete")
	}
	keyLength := binary.BigEndian.Uint32(bytes[0:4])
	valueLength := binary.BigEndian.Uint32(bytes[4:8])
	totalLength := uint64(8) + uint64(keyLength) + uint64(valueLength)
	if totalLength > uint64(len(bytes)) {
		return t, 0, errors.New("decode tuple: payload is incomplete")
	}

	keyEnd := 8 + int(keyLength)
	valueEnd := keyEnd + int(valueLength)
	t.Key = string(bytes[8:keyEnd])
	t.Value = append([]byte(nil), bytes[keyEnd:valueEnd]...)
	return t, int(totalLength), nil
}

// MarshalBinary encodes a tuple as a two big-endian uint32 lengths, then the
// key and value bytes.
func (t Tuple) MarshalBinary() ([]byte, error) {
	keyLength := len(t.Key)
	valueLength := len(t.Value)
	if uint64(keyLength) > uint64(^uint32(0)) || uint64(valueLength) > uint64(^uint32(0)) {
		return nil, errors.New("encode tuple: key or value exceeds uint32 length limit")
	}

	b := make([]byte, 0, 8+keyLength+valueLength)
	b = binary.BigEndian.AppendUint32(b, uint32(keyLength))
	b = binary.BigEndian.AppendUint32(b, uint32(valueLength))
	b = append(b, t.Key...)
	b = append(b, t.Value...)
	return b, nil
}
