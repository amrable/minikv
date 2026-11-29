package sstmanager

import (
	"bytes"
	"testing"
)

func TestBlock_EncodeThenDecode_Iterator(t *testing.T) {
	builder := newBlockBuilder(4096)
	builder.add([]byte("alice"), []byte("slop"))
	builder.add([]byte("bob"), []byte("caveman"))

	block := builder.build()
	got := decode(encode(block))
	if !assertBlockEqual(t, block, got) {
		t.Fatalf("blocks are not equal")
	}

	itr := newBlockIterator(block)
	itr.seekToKey([]byte("bob"))

	if !itr.isValid() {
		t.Fatalf("invalid iterator")
	}

	if !bytes.Equal(itr.value(), []byte("caveman")) {
		t.Fatalf("value are not equal, got %s", string(itr.value()))
	}
}

func assertBlockEqual(t *testing.T, a, b block) bool {
	t.Helper()

	if len(a.offsets) != len(b.offsets) || !bytes.Equal(a.data, b.data) {
		return false
	}

	for i := range len(a.offsets) {
		if a.offsets[i] != b.offsets[i] {
			return false
		}
	}
	return true
}
