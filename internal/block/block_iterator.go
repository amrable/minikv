package sstmanager

import (
	"bytes"
	"encoding/binary"
)

type blockIterator struct {
	block block
	pos   int // points to the current entry
}

func newBlockIterator(block block) *blockIterator {
	return &blockIterator{block: block}
}

func (it *blockIterator) seekToFirst() {
	it.pos = 0
}

func (it *blockIterator) key() []byte {
	keyStart := int(it.block.offsets[it.pos])

	keyLength := binary.BigEndian.Uint16(it.block.data[keyStart : keyStart+2])
	return it.block.data[keyStart+2 : keyStart+2+int(keyLength)]
}

func (it *blockIterator) value() []byte {
	keyStart := int(it.block.offsets[it.pos])
	keyLength := binary.BigEndian.Uint16(it.block.data[keyStart : keyStart+2])

	valueStart := keyStart + 2 + int(keyLength)

	valueLength := binary.BigEndian.Uint16(it.block.data[valueStart : valueStart+2])
	return it.block.data[valueStart+2 : valueStart+2+int(valueLength)]
}

func (it *blockIterator) next() {
	it.pos++
}

func (it *blockIterator) isValid() bool {
	return it.pos < len(it.block.offsets)
}

func (it *blockIterator) seekToKey(target []byte) {
	s := 0
	e := len(it.block.offsets)
	for s < e {
		mid := s + (e-s)/2
		it.pos = mid
		k := it.key()
		if bytes.Compare(k, target) >= 0 {
			e = mid
		} else {
			s = mid + 1
		}
	}
	it.pos = s
}
