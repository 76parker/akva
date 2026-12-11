package resp

import (
	"bufio"
	"bytes"
	"errors"
	"io"
)

type Request [][]byte

var (
	crlfBytes = []byte{'\r', '\n'}
)

const (
	maxArrayElements  = 1024 * 1024
	maxBulkStringSize = 536_870_912 // 512 MB
)

type Decoder struct {
	reader *bufio.Reader
}

func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{reader: bufio.NewReader(r)}
}

// Decode reads and decodes the RESP values from the input stream.
func (d *Decoder) Decode() (Request, error) {
	header, err := d.reader.ReadByte()
	if err != nil {
		return nil, err
	}
	isArray := header == ArrayHeader
	if !isArray {
		return nil, ErrInputIsNotArray
	}
	arrayLengthBytes, err := d.readLengthBytes()
	if err != nil {
		return nil, err
	}
	arrayLength, err := parseLengthFromBytes(arrayLengthBytes)
	if err != nil {
		return nil, err
	}
	isNullArray := arrayLength == -1
	if isNullArray {
		return nil, nil
	}
	if arrayLength > maxArrayElements || arrayLength <= 0 {
		return nil, ErrInvalidLength
	}
	elements := make([][]byte, arrayLength)
	for i := range arrayLength {
		bulkString, err := d.readNextBulkString()
		if err != nil {
			return nil, err
		}
		elements[i] = bytes.TrimSuffix(bulkString, crlfBytes)
	}
	return elements, nil
}

func parseLengthFromBytes(data []byte) (int, error) {
	if len(data) == 0 {
		return 0, ErrInvalidLength
	}
	if len(data) == 2 && data[0] == '-' && data[1] == '1' {
		return -1, nil
	}
	if len(data) > 10 {
		return 0, ErrInvalidLength
	}
	var length int
	for _, c := range data {
		if c < '0' || c > '9' {
			return 0, ErrInvalidLength
		}
		length = length*10 + int(c-'0')
	}
	if length <= 0 {
		return 0, ErrInvalidLength
	}
	return length, nil
}

func (d *Decoder) readLengthBytes() ([]byte, error) {
	h, err := d.reader.ReadSlice('\n')
	if err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, io.ErrUnexpectedEOF
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			return nil, ErrInvalidLength
		}
		return nil, err
	}
	if !bytes.HasSuffix(h, crlfBytes) {
		return nil, ErrNoCRLF
	}
	return bytes.TrimSuffix(h, crlfBytes), nil
}

func (d *Decoder) readNextBulkString() ([]byte, error) {
	header, err := d.reader.ReadByte()
	if err != nil {
		return nil, err
	}
	isBulkString := header == BulkStringHeader
	if !isBulkString {
		return nil, ErrInvalidBulkStringHeader
	}
	lengthBytes, err := d.readLengthBytes()
	if err != nil {
		return nil, err
	}
	bulkStringLength, err := parseLengthFromBytes(lengthBytes)
	if err != nil {
		return nil, err
	}
	if bulkStringLength > maxBulkStringSize {
		return nil, ErrBulkStringLengthIsTooLarge
	}
	bulkString := make([]byte, bulkStringLength+2)
	if _, err := io.ReadFull(d.reader, bulkString); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, io.ErrUnexpectedEOF
		}
		return nil, err
	}
	if !bytes.HasSuffix(bulkString, crlfBytes) {
		return nil, ErrNoCRLF
	}
	return bulkString, nil
}
