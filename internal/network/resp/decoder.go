package resp

import (
	"bufio"
	"bytes"
	"errors"
	"io"
)

// Args contains the elements of a RESP command, including its name at index 0.
type Args [][]byte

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
func (d *Decoder) Decode() (Args, error) {
	header, err := d.reader.ReadByte()
	if err != nil {
		return nil, err
	}
	arrayLen, err := d.parseArraySize(header)
	if err != nil {
		return nil, err
	}
	isNullArray := arrayLen == -1
	if isNullArray {
		return nil, nil
	}
	if arrayLen > maxArrayElements || arrayLen <= 0 {
		return nil, ErrInvalidLength
	}
	args := make(Args, arrayLen)
	for i := range args {
		bulkString, err := d.readNextBulkString()
		if err != nil {
			return nil, err
		}
		args[i] = bulkString
	}
	return args, nil
}

func parseSizeFromBytes(data []byte) (int, error) {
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
	if length < 0 {
		return 0, ErrInvalidLength
	}
	return length, nil
}

func (d *Decoder) readSizeFromBytes() ([]byte, error) {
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
	sizeBytes, err := d.readSizeFromBytes()
	if err != nil {
		return nil, err
	}
	bulkStringSize, err := parseSizeFromBytes(sizeBytes)
	if err != nil {
		return nil, err
	}
	if bulkStringSize > maxBulkStringSize {
		return nil, ErrBulkStringSizeIsTooLarge
	}
	bulkString := make([]byte, bulkStringSize+2)
	if _, err := io.ReadFull(d.reader, bulkString); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, io.ErrUnexpectedEOF
		}
		return nil, err
	}
	if !bytes.HasSuffix(bulkString, crlfBytes) {
		return nil, ErrNoCRLF
	}
	return bytes.TrimSuffix(bulkString, crlfBytes), nil
}

// parse array size from raw header (*3\r\n -> 3).
func (d *Decoder) parseArraySize(header HeaderType) (int, error) {
	isArray := header == ArrayHeader
	if !isArray {
		return 0, ErrInputIsNotArray
	}
	arraySizeBytes, err := d.readSizeFromBytes()
	if err != nil {
		return 0, err
	}
	size, err := parseSizeFromBytes(arraySizeBytes)
	if err != nil {
		return 0, err
	}
	return size, nil
}
