package memtable

import (
	"bytes"
	"math/rand/v2"
	"sync"
	"unsafe"
)

const (
	MAX_LEVEL = 16
)

type List struct {
	mu   sync.RWMutex
	head *node
}

type node struct {
	Key     []byte
	Value   []byte
	forward []*node
}

func newNode() *node {
	return &node{forward: make([]*node, MAX_LEVEL)}
}

func NewList() *List {
	return &List{head: newNode()}
}

func (l *List) put(k, v []byte) {
	l.mu.Lock()
	defer l.mu.Unlock()

	update := make([]*node, MAX_LEVEL)
	curr := l.head
	for level := MAX_LEVEL - 1; level >= 0; level-- {
		for curr.forward[level] != nil && bytes.Compare(curr.forward[level].Key, k) == -1 {
			curr = curr.forward[level]
		}
		update[level] = curr
	}
	if curr.forward[0] != nil && bytes.Equal(curr.forward[0].Key, k) {
		curr.forward[0].Key = k
		curr.forward[0].Value = append([]byte(nil), v...)
		return
	}
	n := newNode()
	n.Key = k
	n.Value = append([]byte(nil), v...)
	for level := range MAX_LEVEL {
		n.forward[level] = update[level].forward[level]
		update[level].forward[level] = n
		if level > 0 && rand.IntN(2) == 0 {
			break
		}
	}
}

func (l *List) size() int {
	l.mu.RLock()
	defer l.mu.RUnlock()

	s := 0
	curr := l.head
	for curr != nil {
		s += int(unsafe.Sizeof(node{})) +
			len(curr.Key) +
			len(curr.Value) +
			len(curr.forward)*int(unsafe.Sizeof((*node)(nil)))
		curr = curr.forward[0]
	}
	return s
}
