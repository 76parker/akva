package allocator

type page struct {
	data       [pageSize]byte
	slotSize   uint32
	freeHead   uint32
	bumpCursor uint32
	usedCount  uint32
}

func newPage(slotSize uint32) *page {
	return &page{
		slotSize:   slotSize,
		freeHead:   null,
		bumpCursor: 0,
		usedCount:  0,
	}
}

func (p *page) Alloc() (slotIdx uint32, slot []byte, allocated bool) {

	hasFreeSlots := p.freeHead != null

	if hasFreeSlots {
		slotIdx, slot = p.reuseFreeSlot()
		p.usedCount++
		return slotIdx, slot, true
	}

	pageCapacity := uint32(len(p.data) / int(p.slotSize))
	noAvailableMemoryInPage := p.bumpCursor >= pageCapacity

	if noAvailableMemoryInPage {
		return 0, nil, false
	}

	slotIdx, slot = p.allocNewSlot()
	p.usedCount++

	return slotIdx, slot, true
}

func (p *page) allocNewSlot() (slotIdx uint32, slot []byte) {
	slotIdx = p.bumpCursor

	slot = p.slot(slotIdx)

	p.bumpCursor++
	return slotIdx, slot
}

func (p *page) reuseFreeSlot() (slotIdx uint32, slot []byte) {
	slotIdx = p.freeHead
	slot = p.slot(slotIdx)
	p.freeHead = readUint32(slot[:4])
	return slotIdx, slot
}
func (p *page) slot(idx uint32) []byte {
	start := idx * p.slotSize
	end := start + p.slotSize
	return p.data[start:end:end]
}

func (p *page) Free(slotIdx uint32) bool {
	slot := p.slot(slotIdx)

	putUint32(slot[:4], p.freeHead)

	p.freeHead = slotIdx
	p.usedCount--

	return true
}
