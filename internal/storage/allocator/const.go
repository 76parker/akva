package allocator

const (
	minAlignment  uint32 = 8
	pageAlignment uint32 = minAlignment * 2 // metadata size in page structure, uses for alignment
	null          uint32 = ^uint32(0)       // null index for freeList
)

const (
	pageSize    uint32 = 128*1024 - pageAlignment       // 128 kB - 16 bytes
	maxSlotSize uint32 = (128*1024 - pageAlignment) / 2 // 64 kB - 8 bytes
	minSlotSize uint32 = 32                             // 32 bytes
)

const (
	minClassSize = minSlotSize
	maxClassSize = maxSlotSize
	growthFactor = 1.125
)
