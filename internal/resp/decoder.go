package resp

import (
	"bufio"
	"bytes"
	"io"
	"strconv"
)

var crlf = []byte("\r\n")

const (
	maxHeaderSizeBytes = 64 * 1024
	maxBulkSizeBytes   = 64 * 1024 * 1024
	maxArrayDepth      = 128
)

type Decoder struct {
	reader *bufio.Reader
}

func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{reader: bufio.NewReader(r)}
}

// Decode reads and decodes the next RESP value from the input stream
func (d *Decoder) Decode() (Value, error) {
	return d.decode(0)
}

// TODO: refactor this method (use "Extract Method" and extract type parsing logic into smaller methods)
func (d *Decoder) decode(depth int) (Value, error) {
	prefix, err := d.reader.ReadByte()
	if err != nil {
		return Value{}, err
	}

	switch Type(prefix) {
	case SimpleString, Error:
		line, err := d.readLine()
		if err != nil {
			return Value{}, err
		}
		return Value{
			Type: Type(prefix),
			Data: line,
		}, nil
	case Integer:
		line, err := d.readLine()
		if err != nil {
			return Value{}, err
		}
		number, err := strconv.ParseInt(string(line), 10, 64)
		if err != nil {
			return Value{}, err
		}
		return Value{
			Type:    Integer,
			Integer: number,
		}, nil
	case BulkString:
		line, err := d.readLine()
		if err != nil {
			return Value{}, err
		}
		length, err := strconv.ParseInt(string(line), 10, 64)
		if err != nil {
			return Value{}, err
		}
		if length == -1 {
			return Value{Type: BulkString, Null: true}, nil
		}
		if length < 0 || length > maxBulkSizeBytes {
			return Value{}, ErrInvalidBulkLength
		}

		data := make([]byte, int(length))
		if _, err = io.ReadFull(d.reader, data); err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				return Value{}, io.ErrUnexpectedEOF
			}
			return Value{}, err
		}
		cr, err := d.reader.ReadByte()
		if err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				return Value{}, io.ErrUnexpectedEOF
			}
			return Value{}, err
		}
		lf, err := d.reader.ReadByte()
		if err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				return Value{}, io.ErrUnexpectedEOF
			}
			return Value{}, err
		}
		if !hasCRLF([]byte{cr, lf}) {
			return Value{}, ErrNoCRLF
		}
		return Value{
			Type: BulkString,
			Data: data,
		}, err
	case Array:
		if depth >= maxArrayDepth {
			return Value{}, ErrArrayTooDeep
		}
		line, err := d.readLine()
		if err != nil {
			return Value{}, err
		}
		argCount, err := strconv.ParseInt(string(line), 10, 64)
		if err != nil {
			return Value{}, err
		}

		isNullArray := argCount == -1
		if isNullArray {
			return Value{Type: Array, Null: true}, nil
		}

		isInvalidArray := argCount < 0 || argCount > 1_000_000
		if isInvalidArray {
			return Value{}, ErrInvalidArray
		}

		elements := make([]Value, int(argCount))

		for i := range elements {
			element, err := d.decode(depth + 1)
			if err != nil {
				if err == io.EOF {
					return Value{}, io.ErrUnexpectedEOF
				}
				return Value{}, err
			}

			elements[i] = element
		}
		return Value{
			Type:  Array,
			Array: elements,
		}, nil

	default:
		return Value{}, ErrUnknownRespType
	}
}

func trimCRLF(data []byte) []byte {
	return bytes.TrimSuffix(data, crlf)
}

func hasCRLF(data []byte) bool {
	return bytes.HasSuffix(data, crlf)
}

func (d *Decoder) readLine() ([]byte, error) {
	part, err := d.reader.ReadSlice('\n')
	if err == nil {
		if len(part) < 2 || part[len(part)-2] != '\r' {
			return nil, ErrNoCRLF
		}
		line := part[:len(part)-2]
		if len(line) > maxHeaderSizeBytes {
			return nil, ErrHeaderLineIsTooBig
		}
		return line, nil
	}
	if err != bufio.ErrBufferFull {
		if err == io.EOF {
			return nil, io.ErrUnexpectedEOF
		}
		return nil, err
	}
	if len(part) > maxHeaderSizeBytes+2 {
		return nil, ErrHeaderLineIsTooBig
	}
	line := make([]byte, len(part))
	copy(line, part)
	for {
		part, err := d.reader.ReadSlice('\n')
		if len(line)+len(part) > maxHeaderSizeBytes+2 {
			return nil, ErrHeaderLineIsTooBig
		}
		line = append(line, part...)

		if err == bufio.ErrBufferFull {
			continue
		}
		if err == io.EOF {
			return nil, io.ErrUnexpectedEOF
		}
		if err != nil {
			return nil, err
		}

		if !hasCRLF(line) {
			return nil, ErrNoCRLF
		}

		line = trimCRLF(line)
		if len(line) > maxHeaderSizeBytes {
			return nil, ErrHeaderLineIsTooBig
		}
		return line, nil
	}
}
