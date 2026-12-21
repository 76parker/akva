package hashtable

import xxhash "github.com/cespare/xxhash/v2"

type keyHash uint64

func calculateHash(key []byte) keyHash {
	return keyHash(xxhash.Sum64(key))
}

type index map[keyHash]offset

func (i index) add(h keyHash, startPosition offset) {
	i[h] = startPosition
}

func (i index) find(h keyHash) (offset, bool) {
	offset, bool := i[h]

	return offset, bool
}
