package table

import (
	"bytes"
	"testing"
)

func TestTable_BuildEncodeDecode(t *testing.T) {
	builder := newTableBuilder((1 << 28), (1 << 12))
	builder.add([]byte("alice"), []byte("slop"))
	builder.add([]byte("bob"), []byte("caveman"))

	table := builder.build()
	var buf bytes.Buffer
	table.write(&buf)
	got := newInMemoryTableFromBytes(buf.Bytes())

	assertTableEqual(t, table, got)
}

func TestTable_BuildEncodeDecode_MultiBlock(t *testing.T) {
	builder := newTableBuilder((1 << 28), (1 << 0))
	builder.add([]byte("alice"), []byte("slop"))
	builder.add([]byte("bob"), []byte("caveman"))

	table := builder.build()
	var buf bytes.Buffer
	table.write(&buf)
	got := newInMemoryTableFromBytes(buf.Bytes())

	assertTableEqual(t, table, got)
}

func assertTableEqual(t *testing.T, a, b inMemoryTable) {
	t.Helper()

	if len(a.blocksMetadata) != len(b.blocksMetadata) || !bytes.Equal(a.data, b.data) {
		t.Fatalf("tables are not equal")
	}

	for i := range len(a.blocksMetadata) {
		if a.blocksMetadata[i].offset != b.blocksMetadata[i].offset {
			t.Fatalf("tables are not equal")
		}
		if !bytes.Equal(a.blocksMetadata[i].firstKey, b.blocksMetadata[i].firstKey) {
			t.Fatalf("tables are not equal")
		}
		if !bytes.Equal(a.blocksMetadata[i].lastKey, b.blocksMetadata[i].lastKey) {
			t.Fatalf("tables are not equal")
		}
	}
}
