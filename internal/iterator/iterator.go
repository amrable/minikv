// iterator is the lsm engine to coordinate other iterators and
// deliver results
package iterator

type StorageIterator interface {
	Key() []byte
	Value() []byte
	IsValid() bool
	Next() error
}
