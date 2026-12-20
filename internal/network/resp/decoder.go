package resp

import (
	"bufio"
	"bytes"
	"errors"
	"io"
)

// Args contains the elements of a RESP command, including its name at index 0.
type Args [][]byte

type Decoder struct {
	reader *bufio.Reader
	buf    decoderBuffer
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

	args, err := d.readBulkStringArray(arrayLen)
	if err != nil {
		return nil, err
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

func (d *Decoder) readBulkStringSize() (int, bool, error) {

	var isNullBulkString bool
	header, err := d.reader.ReadByte()
	if err != nil {
		return 0, false, err
	}
	isBulkString := header == BulkStringHeader
	if !isBulkString {
		return 0, false, ErrInvalidBulkStringHeader
	}
	sizeBytes, err := d.readSizeFromBytes()
	if err != nil {
		return 0, false, err
	}
	size, err := parseSizeFromBytes(sizeBytes)
	if err != nil {
		return 0, false, err
	}
	isNull := size == -1
	if isNull {
		return 0, true, nil
	}
	size += crlfSize
	if size > maxValueSize {
		return 0, false, ErrBulkStringSizeIsTooLarge
	}

	return size, isNullBulkString, nil
}

// read from io.Reader (in particular, TCP socket) to buf.
func read(r io.Reader, buf []byte) error {
	if _, err := io.ReadFull(r, buf); err != nil {
		if errors.Is(err, io.EOF) {
			return io.ErrUnexpectedEOF
		}
		return err
	}
	if !bytes.HasSuffix(buf, crlfBytes) {
		return ErrNoCRLF
	}
	return nil
}

func (d *Decoder) readBulkStringArray(arrayLen int) (Args, error) {
	args := make(Args, arrayLen)
	var command Command
	for i := range arrayLen {
		size, isNull, err := d.readBulkStringSize()
		if err != nil {
			return nil, err
		}
		if isNull {
			return nil, ErrInvalidBulkStringLength
		}
		buf, err := d.buf.new(command, i, size)
		if err != nil {
			return nil, err
		}
		if err := read(d.reader, buf); err != nil {
			return nil, err
		}
		args[i] = buf[:size-crlfSize]
		if i == 0 {
			command = Command(string(args[i]))
		}
	}
	return args, nil
}

func (d *Decoder) Buffered() int {
	return d.reader.Buffered()
}
