package table

import "bytes"

type Iterator struct {
	table         *table
	blockIterator *blockIterator
	blockIdx      int
}

func NewTableIterator(table *table) (*Iterator, error) {
	itr := &Iterator{table: table}
	if err := itr.seekToFirst(); err != nil {
		return nil, err
	}
	return itr, nil
}

func (it *Iterator) seekToFirst() error {
	if len(it.table.meta) == 0 {
		it.blockIterator = nil
		return nil
	}

	return it.setBlock(0)
}

func (it *Iterator) Key() []byte {
	if !it.IsValid() {
		return nil
	}
	return it.blockIterator.key()
}

func (it *Iterator) Value() []byte {
	if !it.IsValid() {
		return nil
	}
	return it.blockIterator.value()
}

func (it *Iterator) IsValid() bool {
	return it.blockIterator != nil && it.blockIterator.isValid()
}

func (it *Iterator) Next() error {
	if !it.IsValid() {
		return nil
	}

	it.blockIterator.next()
	if !it.blockIterator.isValid() {
		// advance
		if it.blockIdx+1 < len(it.table.meta) {
			return it.setBlock(it.blockIdx + 1)
		}
		return nil
	}
	return nil
}

func (it *Iterator) setBlock(idx int) error {
	b, err := it.table.readBlock(idx)
	if err != nil {
		return err
	}
	it.blockIterator = newBlockIterator(b)
	it.blockIterator.seekToFirst()
	it.blockIdx = idx
	return nil
}

func (it *Iterator) Seek(target []byte) error {
	if len(it.table.meta) == 0 {
		it.blockIterator = nil
		return nil
	}
	// select block
	s := 0
	e := len(it.table.meta)
	for s < e {
		mid := s + (e-s)/2
		if bytes.Compare(it.table.meta[mid].firstKey, target) <= 0 {
			s = mid + 1
		} else {
			e = mid
		}
	}
	idx := max(s-1, 0)
	if bytes.Compare(it.table.meta[idx].lastKey, target) < 0 {
		idx++
		if idx == len(it.table.meta) {
			it.blockIterator = nil // target is after the last block
			return nil
		}
	}
	if err := it.setBlock(idx); err != nil {
		it.blockIterator = nil
		return err
	}
	it.blockIterator.seekToKey(target)
	return nil
}
