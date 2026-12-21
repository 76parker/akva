package hashtable

type bucket struct {
	index       index
	writeOffset uint64
}
