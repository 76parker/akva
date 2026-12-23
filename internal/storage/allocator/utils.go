package allocator

import "encoding/binary"

func readUint32(data []byte) uint32 {
	return binary.LittleEndian.Uint32(data)
}

func putUint32(data []byte, num uint32) {
	binary.LittleEndian.PutUint32(data, num)
}
