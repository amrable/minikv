package table

import "encoding/binary"

type block struct {
	data    []byte
	offsets []uint16
}

func decodeBlock(b []byte) block {
	count := int(binary.BigEndian.Uint16(b[len(b)-2:]))
	offsetsStart := len(b) - 2 - count*2

	offsets := make([]uint16, count)
	for i := range count {
		pos := offsetsStart + i*2
		offsets[i] = binary.BigEndian.Uint16(b[pos : pos+2])
	}

	return block{
		data:    b[:offsetsStart],
		offsets: offsets,
	}
}

func encodeBlock(b block) []byte {
	buf := make([]byte, 0, len(b.data)+2*len(b.offsets)+2)
	buf = append(buf, b.data...)

	for _, offset := range b.offsets {
		buf = binary.BigEndian.AppendUint16(buf, offset)
	}
	buf = binary.BigEndian.AppendUint16(buf, uint16(len(b.offsets)))
	return buf
}
