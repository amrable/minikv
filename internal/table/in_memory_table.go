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
	blocksEnd := int(binary.BigEndian.Uint16(b[len(b)-2:]))
	meta := make([]blockMetadata, 0)
	metaItr := blocksEnd
	for metaItr+2 <= len(b)-2 {
		blockStart := binary.BigEndian.Uint16(b[metaItr : metaItr+2])
		metaItr += 2

		if metaItr+2 > len(b)-2 {
			panic("corrupted data")
		}
		firstKeyLength := int(binary.BigEndian.Uint16(b[metaItr : metaItr+2]))
		metaItr += 2

		if metaItr+firstKeyLength > len(b)-2 {
			panic("corrupted data")
		}
		firstKey := b[metaItr : metaItr+firstKeyLength]
		metaItr += firstKeyLength
		if metaItr+2 > len(b)-2 {
			panic("corrupted data")
		}
		lastKLength := int(binary.BigEndian.Uint16(b[metaItr : metaItr+2]))
		metaItr += 2

		if metaItr+lastKLength > len(b)-2 {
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

	return inMemoryTable{
		data:           b[:blocksEnd],
		blocksMetadata: meta,
	}
}

func (t inMemoryTable) encode() []byte {
	buf := make([]byte, 0, len(t.data))
	buf = append(buf, t.data...)

	for _, meta := range t.blocksMetadata {
		buf = binary.BigEndian.AppendUint16(buf, meta.offset)
		buf = binary.BigEndian.AppendUint16(buf, uint16(len(meta.firstKey)))
		buf = append(buf, meta.firstKey...)
		buf = binary.BigEndian.AppendUint16(buf, uint16(len(meta.lastKey)))
		buf = append(buf, meta.lastKey...)
	}

	// offset
	buf = binary.BigEndian.AppendUint16(buf, uint16(len(t.data)))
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
