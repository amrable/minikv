package table

import "encoding/binary"

func decode(b []byte) table {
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

	return table{
		data:           b[:blocksEnd],
		blocksMetadata: meta,
	}
}

func encode(b table) []byte {
	buf := make([]byte, 0, len(b.data))
	buf = append(buf, b.data...)

	for _, meta := range b.blocksMetadata {
		buf = binary.BigEndian.AppendUint16(buf, meta.offset)
		buf = binary.BigEndian.AppendUint16(buf, uint16(len(meta.firstKey)))
		buf = append(buf, meta.firstKey...)
		buf = binary.BigEndian.AppendUint16(buf, uint16(len(meta.lastKey)))
		buf = append(buf, meta.lastKey...)
	}

	// offset
	buf = binary.BigEndian.AppendUint16(buf, uint16(len(b.data)))
	return buf
}
