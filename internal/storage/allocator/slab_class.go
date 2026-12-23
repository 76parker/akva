package allocator

type slabClass struct {
	sizeClass    uint32
	slotsPerPage uint32
	pages        []*page
}

func newSlabClass(sizeClass uint32) (*slabClass, error) {
	if sizeClass == 0 ||
		sizeClass > maxSlotSize ||
		sizeClass < minSlotSize ||
		sizeClass%minAlignment != 0 {
		return nil, ErrInvalidSizeClass
	}

	return &slabClass{
		sizeClass:    sizeClass,
		slotsPerPage: pageSize / sizeClass,
	}, nil
}
