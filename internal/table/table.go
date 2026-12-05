package table

import (
	"os"
)

type blockMetadata struct {
	firstKey []byte
	lastKey  []byte
	offset   uint16
}

type table struct {
	f    *os.File
	meta []blockMetadata
}

func (t *table) readBlock(index int) (block, error) {

	return block{}, nil
}
