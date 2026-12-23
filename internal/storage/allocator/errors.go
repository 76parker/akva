package allocator

import "errors"

var (
	ErrInvalidSizeClass = errors.New("invalid size class in slab class")
)
