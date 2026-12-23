package hashtable

import "bytes"

type offset uint64

func (o offset) chunkID() uint64 {
	return uint64(o) / chunkSize
}

func (o offset) chunkOffset() uint64 {
	return uint64(o) % chunkSize
}

type bucket struct {
	index index

	chunks chunks
	offset offset
}

func (b *bucket) set(k, v []byte) {

	position := b.offset

	chunkID := b.offset.chunkID()
	offset := b.offset.chunkOffset()

	writtenBytes := b.chunks.write(chunkID, offset, k, v)

	b.shiftWriteOffset(writtenBytes)
	hash := calculateHash(k)
	b.index.add(hash, position)
}

func (b *bucket) get(k []byte) ([]byte, bool) {

	hash := calculateHash(k)

	position, found := b.index.find(hash)
	if !found {
		return nil, false
	}

	chunkID := position.chunkID()
	offset := position.chunkOffset()

	storedKey, v := b.chunks.read(chunkID, offset)

	if !bytes.Equal(k, storedKey) {
		// TODO: handle collision
	}
	return v, true
}

func (b bucket) shiftWriteOffset(size uint64) {
	b.offset = b.offset + offset(size)
}
