// iterator is the lsm engine to coordinate other iterators and
// deliver results
package iterator

import (
	"bytes"
)

type StorageIterator interface {
	Key() []byte
	Value() []byte
	IsValid() bool
	Next() error
}

type Merger struct {
	itrs []StorageIterator
	err  error
}

func NewMerger(itrs ...StorageIterator) Merger {
	return Merger{itrs: itrs}
}

func (m *Merger) Key() []byte {
	found := false
	var result []byte
	for _, itr := range m.itrs {
		if !itr.IsValid() {
			continue
		}
		key := itr.Key()
		if !found {
			result = key
			found = true
		} else if bytes.Compare(key, result) == -1 {
			result = key
		}
	}
	return result
}
func (m *Merger) Value() []byte {
	k := m.Key()
	for _, itr := range m.itrs {
		if !itr.IsValid() {
			continue
		}
		key := itr.Key()
		if bytes.Equal(k, key) {
			return itr.Value()
		}
	}
	return nil
}

func (m *Merger) IsValid() bool {
	if m.err != nil {
		return false
	}
	for _, itr := range m.itrs {
		if itr.IsValid() {
			return true
		}
	}
	return false
}
func (m *Merger) Next() error {
	if m.err != nil {
		return m.err
	}

	k := bytes.Clone(m.Key()) // can change mid loop
	for _, itr := range m.itrs {
		if !itr.IsValid() {
			continue
		}
		key := itr.Key()
		if bytes.Equal(k, key) {
			if err := itr.Next(); err != nil {
				m.err = err
				return err
			}
		}
	}
	return nil
}
