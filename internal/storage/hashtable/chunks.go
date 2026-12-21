package hashtable

import "encoding/binary"

type chunks [][]byte

func (chunks chunks) write(chunkID, chunkOffset uint64, k, v []byte) (written uint64) {

	keyLen, valueLen := len(k), len(v)

	chunk := chunks[chunkID][chunkOffset:]

	binary.LittleEndian.PutUint16(chunk[:2], uint16(keyLen))
	binary.LittleEndian.PutUint16(chunk[2:4], uint16(valueLen))

	chunk = chunk[4:]

	written += 4
	written += uint64(copy(chunk[:], k))
	written += uint64(copy(chunk[keyLen:], v))

	return written
}

func (chunks chunks) read(chunkID, chunkOffset uint64) (k []byte, v []byte) {

	chunk := chunks[chunkID][chunkOffset:]

	keyLenBytes := chunk[:2]
	valueLenBytes := chunk[2:4]

	keyLen := binary.LittleEndian.Uint16(keyLenBytes)
	valueLen := binary.LittleEndian.Uint16(valueLenBytes)

	chunk = chunk[4:]

	k = chunk[:keyLen]

	v = chunk[keyLen : valueLen+keyLen]

	return k, v
}
