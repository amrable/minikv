package table

import (
	"bytes"
	"testing"
)

func TestBlock_EncodeThenDecode_Iterator(t *testing.T) {
	builder := newBlockBuilder(4096)
	builder.add([]byte("alice"), []byte("slop"))
	builder.add([]byte("bob"), []byte("caveman"))

	block := builder.build()
	got := decodeBlock(encodeBlock(block))

	assertBlockEqual(t, block, got)
	assertBlockValue(t, block, []byte("alice"), []byte("slop"))
	assertBlockValue(t, block, []byte("bob"), []byte("caveman"))
}

func assertBlockEqual(t *testing.T, a, b block) {
	t.Helper()

	if len(a.offsets) != len(b.offsets) || !bytes.Equal(a.data, b.data) {
		t.Fatalf("blocks are not equal")

	}

	for i := range len(a.offsets) {
		if a.offsets[i] != b.offsets[i] {
			t.Fatalf("blocks are not equal")
		}
	}
}

func assertBlockValue(t *testing.T, b block, k, v []byte) {
	t.Helper()

	itr := newBlockIterator(b)
	itr.seekToKey(k)

	if !itr.isValid() {
		t.Fatalf("invalid iterator")
	}

	if !bytes.Equal(itr.value(), v) {
		t.Fatalf("expected %s, got %s", string(v), string(itr.value()))
	}
}
