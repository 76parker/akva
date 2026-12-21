package hashtable

import xxhash "github.com/cespare/xxhash/v2"

type keyHash uint64

func calculateHash(key []byte) keyHash {
	return keyHash(xxhash.Sum64(key))
}

type position uint64

type index map[keyHash]position
