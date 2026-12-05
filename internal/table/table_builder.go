package table

type blockMetadata struct {
	firstKey []byte
	lastKey  []byte
	offset   uint16
}

type table struct {
	data           []byte
	blocksMetadata []blockMetadata
}

type tableBuilder struct {
	blockBuilder blockBuilder

	currentFirst []byte
	currentlast  []byte

	table table

	targetSize      int
	blockTargetSize int
}

func newTableBuilder(targetSize, blockTargetSize int) tableBuilder {
	return tableBuilder{
		blockBuilder:    newBlockBuilder(blockTargetSize),
		targetSize:      targetSize,
		blockTargetSize: blockTargetSize,
	}
}

func (tb *tableBuilder) add(k, v []byte) {
	if tb.blockBuilder.isEmpty() {
		tb.currentFirst = k
	}
	if tb.blockBuilder.add(k, v) {
		tb.currentlast = k
		return
	}

	// new block and retry
	tb.resetBlock()
	tb.blockBuilder.add(k, v)
	tb.currentFirst = k
	tb.currentlast = k
}

func (tb *tableBuilder) estimatedSize() int {
	return len(tb.table.data)
}

func (tb *tableBuilder) build() table {
	if !tb.blockBuilder.isEmpty() {
		tb.resetBlock()
	}
	return tb.table
}

func (tb *tableBuilder) resetBlock() {
	blockMetaData := blockMetadata{
		firstKey: tb.currentFirst,
		lastKey:  tb.currentlast,
		offset:   uint16(len(tb.table.data)),
	}

	tb.table.data = append(tb.table.data, encodeBlock(tb.blockBuilder.build())...)
	tb.table.blocksMetadata = append(tb.table.blocksMetadata, blockMetaData)
	tb.blockBuilder = newBlockBuilder(tb.blockTargetSize)
}
