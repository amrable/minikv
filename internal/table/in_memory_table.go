package table

import (
	"encoding/binary"
	"io"
)

type inMemoryTable struct {
	data           []byte
	blocksMetadata []blockMetadata
}

func newInMemoryTableFromBytes(b []byte) inMemoryTable {
	blocksEnd := int(binary.BigEndian.Uint32(b[len(b)-4:]))
	return inMemoryTable{
		data:           b[:blocksEnd],
		blocksMetadata: metaDataFromBytes(b[blocksEnd : len(b)-4]),
	}
}

func (t inMemoryTable) encode() []byte {
	buf := make([]byte, 0, len(t.data))
	buf = append(buf, t.data...)

	for _, meta := range t.blocksMetadata {
		buf = binary.BigEndian.AppendUint32(buf, meta.offset)
		buf = binary.BigEndian.AppendUint16(buf, uint16(len(meta.firstKey)))
		buf = append(buf, meta.firstKey...)
		buf = binary.BigEndian.AppendUint16(buf, uint16(len(meta.lastKey)))
		buf = append(buf, meta.lastKey...)
	}

	// offset
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(t.data)))
	return buf
}

func (t inMemoryTable) write(out io.Writer) error {
	data := t.encode()

	for len(data) > 0 {
		n, err := out.Write(data)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		data = data[n:]
	}

	return nil
}

func metaDataFromBytes(b []byte) []blockMetadata {
	meta := make([]blockMetadata, 0)
	metaItr := 0
	for metaItr+4 <= len(b) {
		blockStart := binary.BigEndian.Uint32(b[metaItr : metaItr+4])
		metaItr += 4

		if metaItr+2 > len(b) {
			panic("corrupted data")
		}
		firstKeyLength := int(binary.BigEndian.Uint16(b[metaItr : metaItr+2]))
		metaItr += 2

		if metaItr+firstKeyLength > len(b) {
			panic("corrupted data")
		}
		firstKey := b[metaItr : metaItr+firstKeyLength]
		metaItr += firstKeyLength
		if metaItr+2 > len(b) {
			panic("corrupted data")
		}
		lastKLength := int(binary.BigEndian.Uint16(b[metaItr : metaItr+2]))
		metaItr += 2

		if metaItr+lastKLength > len(b) {
			panic("corrupted data")
		}
		lastKey := b[metaItr : metaItr+lastKLength]
		metaItr += lastKLength

		meta = append(meta, blockMetadata{
			offset:   blockStart,
			firstKey: firstKey,
			lastKey:  lastKey,
		})
	}
	return meta
}
