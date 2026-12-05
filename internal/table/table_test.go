package table

import (
	"bytes"
	"os"
	"path/filepath"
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

func TestTable_BuildEncodeDecode_MultiBlock_WriteThenSeek(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "table.sst")

	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	builder := newTableBuilder((1 << 28), (1 << 0))
	builder.add([]byte("alice"), []byte("slop"))
	builder.add([]byte("bob"), []byte("caveman"))

	table := builder.build()
	table.write(f)

	newTable, err := openTable(path)
	if err != nil {
		t.Fatal(err)
	}

	tableItr, err := newTableIterator(&newTable)
	if err != nil {
		t.Fatal(err)
	}
	tableItr.seekToKey([]byte("alice"))
	v := tableItr.value()
	if !bytes.Equal(v, []byte("slop")) {
		t.Fatal("not equal values")
	}

	tableItr.next()
	v = tableItr.value()

	if !bytes.Equal(v, []byte("caveman")) {
		t.Fatal("not equal values")
	}

	tableItr.next()
	if tableItr.isValid() {
		t.Fatal("iterator should be invalid")
	}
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
