package allocator

import (
	"math"
)

type slabIndex []uint8

type Allocator struct {
	classes []*slabClass
	index   slabIndex
}

func newSlabClassTable(sizeClasses []uint32) ([]*slabClass, error) {
	table := make([]*slabClass, 0, len(sizeClasses))

	for _, sizeClass := range sizeClasses {
		slabClass, err := newSlabClass(sizeClass)
		if err != nil {
			return nil, err
		}
		table = append(table, slabClass)
	}
	return table, nil
}

func generateSizeClasses() []uint32 {

	currentClassSize := minClassSize

	sizes := make([]uint32, 0, math.MaxUint8)

	for currentClassSize < maxClassSize {
		sizes = append(sizes, currentClassSize)

		nextClassSize := uint32(float64(currentClassSize) * growthFactor)

		nextClassSize = (nextClassSize + minAlignment - 1) &^ (minAlignment - 1)

		currentClassSize = nextClassSize
	}

	sizes = append(sizes, maxClassSize)

	return sizes

}
