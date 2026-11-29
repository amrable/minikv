package sstmanager

import "encoding/binary"

type blockBuilder struct {
	data       []byte
	offsets    []uint16
	targetSize int
}

func newBlockBuilder(targetSize int) blockBuilder {
	return blockBuilder{
		targetSize: targetSize,
	}
}

func (b *blockBuilder) add(key, value []byte) bool {
	currentSize := len(b.data) + 2*len(b.offsets) + 2
	entrySize := len(key) + len(value) + 6
	if currentSize+entrySize > b.targetSize && !b.isEmpty() {
		return false
	}

	b.offsets = append(b.offsets, uint16(len(b.data)))

	b.data = binary.BigEndian.AppendUint16(b.data, uint16(len(key)))
	b.data = append(b.data, key...)

	b.data = binary.BigEndian.AppendUint16(b.data, uint16(len(value)))
	b.data = append(b.data, value...)

	return true
}

func (b *blockBuilder) build() block {
	return block{
		data:    b.data,
		offsets: b.offsets,
	}
}

func (b *blockBuilder) isEmpty() bool {
	return len(b.offsets) == 0
}
