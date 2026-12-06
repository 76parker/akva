package resp

import (
	"bufio"
	"bytes"
	"io"
	"strconv"
)

var crlf = []byte("\r\n")

const (
	maxLengthBytesSize = 64 * 1024 * 1024
)

type Decoder struct {
	reader *bufio.Reader
}

func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{reader: bufio.NewReader(r)}
}

// Decode read first byte and define type of value
func (d *Decoder) Decode() (Value, error) {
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
		if length < 0 || length > maxLengthBytesSize {
			return Value{}, ErrInvalidBulkLength
		}

		data := make([]byte, int(length))
		if _, err = io.ReadFull(d.reader, data); err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				return Value{}, io.ErrUnexpectedEOF
			}
			return Value{}, err
		}
		var ending [2]byte
		if _, err := io.ReadFull(d.reader, ending[:]); err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				return Value{}, io.ErrUnexpectedEOF
			}
			return Value{}, err
		}
		if ending != [2]byte{'\r', '\n'} {
			return Value{}, ErrNoCRLF
		}
		return Value{
			Type: BulkString,
			Data: data,
		}, err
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
	line, err := d.reader.ReadBytes('\n')
	if err != nil {
		if err == io.EOF {
			return nil, io.ErrUnexpectedEOF
		}
		return nil, err
	}
	if !hasCRLF(line) {
		return nil, ErrNoCRLF
	}
	return trimCRLF(line), nil
}
