package sstmanager

import "testing"

func TestBlock_EncodeThenDecode(t *testing.T) {
	b := block{
		// "alice": "slop", 2 + 5 + 2 + 4 = 13
		// "bob": "caveman", 2 + 3 + 2 + 7 = 14

		data: []byte{
			0, 5, // key length
			'a', 'l', 'i', 'c', 'e', // key
			0, 4, // value length
			's', 'l', 'o', 'p', // value

			0, 3, // key length
			'b', 'o', 'b', // key
			0, 7, // value length
			'c', 'a', 'v', 'e', 'm', 'a', 'n', // value
		},
		offsets: []uint16{0, 13},
	}
	got := decode(encode(b))
	if !assertBlockEqual(b, got) {
		t.Fatalf("blocks are not equal")
	}
}

func assertBlockEqual(a, b block) bool {
	if len(a.data) != len(b.data) || len(a.offsets) != len(b.offsets) {
		return false
	}

	for i := range len(a.data) {
		if a.data[i] != b.data[i] {
			return false
		}
	}

	for i := range len(a.offsets) {
		if a.offsets[i] != b.offsets[i] {
			return false
		}
	}
	return true
}
