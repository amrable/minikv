// table.go handles reading table metadata and its blocks efficiently
package table

import (
	"encoding/binary"
	"fmt"
	"os"
)

type blockMetadata struct {
	firstKey []byte
	lastKey  []byte
	offset   uint32
}

type table struct {
	f          *os.File
	meta       []blockMetadata
	metaOffset uint32 // where meta starts
}

func openTable(path string) (table, error) {
	f, err := os.Open(path)
	if err != nil {
		return table{}, err
	}

	info, err := f.Stat()
	if err != nil {
		f.Close()
		return table{}, err
	}
	if info.Size() < 4 {
		f.Close()
		return table{}, fmt.Errorf("SST too small")
	}

	footer := make([]byte, 4)
	if _, err := f.ReadAt(footer, info.Size()-4); err != nil {
		f.Close()
		return table{}, err
	}
	metaOffset := binary.BigEndian.Uint32(footer)

	if int64(metaOffset) > info.Size()-4 {
		f.Close()
		return table{}, fmt.Errorf("incorrect metaOffset")
	}
	metaBytes := make([]byte, info.Size()-4-int64(metaOffset))
	if _, err = f.ReadAt(metaBytes, int64(metaOffset)); err != nil {
		f.Close()
		return table{}, err
	}

	return table{
		f:          f,
		metaOffset: metaOffset,
		meta:       metaDataFromBytes(metaBytes),
	}, nil
}

func (t *table) Close() error {
	return t.f.Close()
}

// readBlock parameter is 0-indexed
func (t *table) readBlock(index int) (block, error) {
	if index < 0 || index >= len(t.meta) {
		return block{}, fmt.Errorf("index out of bounds")
	}
	offset := t.meta[index].offset
	var endOffset uint32
	if index == len(t.meta)-1 {
		// last block
		endOffset = t.metaOffset
	} else {
		endOffset = t.meta[index+1].offset
	}

	data := make([]byte, endOffset-offset)
	_, err := t.f.ReadAt(data, int64(offset))

	if err != nil {
		return block{}, err
	}
	return decodeBlock(data), nil
}
