package table

import (
	"io"
)

type blockMetadata struct {
	firstKey []byte
	lastKey  []byte
	offset   uint32
}

type table struct {
	f          io.ReaderAt
	meta       []blockMetadata
	metaOffset uint32 // where meta starts
}

// readBlock parameter is 0-indexed
func (t *table) readBlock(index int) (block, error) {
	if index >= len(t.meta) {
		panic("index out of bound")
	}
	offset := t.meta[index].offset
	var endOffset uint32
	if index == len(t.meta)-1 {
		// last block
		endOffset = t.metaOffset
	} else {
		endOffset = t.meta[index+1].offset
	}

	data := make([]byte, endOffset)
	_, err := t.f.ReadAt(data, int64(offset))

	if err != nil {
		return block{}, err
	}
	return decodeBlock(data), nil
}
