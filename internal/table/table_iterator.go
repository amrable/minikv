package table

type tableIterator struct {
}

func newTableIterator() *tableIterator {
	return &tableIterator{}
}

func (it *tableIterator) seekToFirst() {
	panic("not implemented")
}

func (it *tableIterator) key() []byte {
	panic("not implemented")
}

func (it *tableIterator) value() []byte {
	panic("not implemented")
}

func (it *tableIterator) next() {
	panic("not implemented")
}

func (it *tableIterator) isValid() bool {
	panic("not implemented")
}

func (it *tableIterator) seekToKey(target []byte) {
	panic("not implemented")

}
