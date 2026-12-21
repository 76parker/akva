package hashtable

import "math"

const (
	chunkSize = 64 * 1024 // 64 kB

	keyMaxSize   = math.MaxUint16
	valueMaxSize = math.MaxUint16
)
