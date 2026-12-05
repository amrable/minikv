package memtable

import (
	"sync"
)

const MAX_MEMTABLE_SIZE = (1 << 28) // 256MB

type MemtableManager struct {
	mu      sync.RWMutex
	current *List

	immutable []*List
}

func New() *MemtableManager {
	return &MemtableManager{
		current: NewList(),
	}
}

func (m *MemtableManager) Put(k string, v []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.current.put(k, v)
	if m.current.size() > MAX_MEMTABLE_SIZE {
		m.rotateLocked()
	}
}

func (m *MemtableManager) Delete(k string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.current.put(k, nil)
	if m.current.size() > MAX_MEMTABLE_SIZE {
		m.rotateLocked()
	}
}

func (m *MemtableManager) rotateLocked() {
	old := m.current

	m.immutable = append(m.immutable, old)
	m.current = NewList()
}

func (m *MemtableManager) Iterators() []Iterator {
	m.mu.RLock()
	defer m.mu.RUnlock()

	itrs := make([]Iterator, 0, 1+len(m.immutable))
	itrs = append(itrs, NewIterator(m.current))

	for i := len(m.immutable) - 1; i >= 0; i-- {
		itrs = append(itrs, NewIterator(m.immutable[i]))
	}
	return itrs
}
