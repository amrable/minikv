// iterator.go is for exporting iterators for memtables
// iterator merger can later use them for assemblying query results
package memtable

type Iterator struct {
	l *List
	n *node
}

func NewIterator(l *List) Iterator {
	itr := Iterator{l: l}

	itr.l.mu.RLock()
	defer itr.l.mu.RUnlock()
	itr.n = itr.l.head.forward[0] // seek first node
	return itr
}

func (itr *Iterator) Key() []byte {
	itr.l.mu.RLock()
	defer itr.l.mu.RUnlock()

	return []byte(itr.n.tuple.Key)
}
func (itr *Iterator) Value() []byte {
	itr.l.mu.RLock()
	defer itr.l.mu.RUnlock()

	buf := make([]byte, len(itr.n.tuple.Value))
	copy(buf, itr.n.tuple.Value)

	return buf
}
func (itr *Iterator) IsValid() bool {
	return itr.n != nil
}
func (itr *Iterator) Next() error {
	if !itr.IsValid() {
		return nil
	}
	itr.l.mu.RLock()
	defer itr.l.mu.RUnlock()

	itr.n = itr.n.forward[0]
	return nil
}

func (itr *Iterator) Seek(target []byte) {
	itr.l.mu.RLock()
	defer itr.l.mu.RUnlock()

	curr := itr.l.head
	for i := MAX_LEVEL - 1; i >= 0; i-- {
		for curr.forward[i] != nil && string(target) > curr.forward[i].tuple.Key {
			curr = curr.forward[i]
		}
	}
	itr.n = curr.forward[0]
}
