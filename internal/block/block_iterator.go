package sstmanager

// TODO
type blockIterator struct{}

func (it *blockIterator) key() []byte
func (it *blockIterator) value() []byte
func (it *blockIterator) isValid() bool
func (it *blockIterator) next()
func (it *blockIterator) seekToFirst()
func (it *blockIterator) seekToKey(key []byte)
