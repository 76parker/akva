package allocator

type SlabClass struct {
	sizeClass    uint32
	slotsPerPage uint32

	pages    [][]byte
	freeList []byte
}

func NewSlabClass(sizeClass uint32) (*SlabClass, error) {
	if sizeClass == 0 || sizeClass > maxSlotSize {
		return nil, ErrInvalidSizeClass
	}

	return &SlabClass{
		sizeClass:    sizeClass,
		slotsPerPage: pageSize / sizeClass,
	}, nil
}
