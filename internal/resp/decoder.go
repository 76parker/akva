package resp

import (
	"bufio"
	"bytes"
	"io"
	"strconv"
)

var crlf = []byte("\r\n")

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
