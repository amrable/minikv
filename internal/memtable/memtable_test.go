package memtable_test

import (
	"bytes"
	"testing"

	"github.com/amrable/minikv/internal/memtable"
)

func Test_Memtable(t *testing.T) {
	m := memtable.New()

	k := []byte("alice")
	v := []byte("slop")
	m.Put(memtable.Tuple{Key: string(k), Value: v})

	itrs := m.Iterators()
	itr := itrs[0]
	itr.Seek(k)
	got := itr.Value()
	if !bytes.Equal(got, v) {
		t.Fatalf("expected %s, got %s", v, got)
	}
}
