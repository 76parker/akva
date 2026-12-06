package resp

import (
	"bufio"
	"bytes"
	"io"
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
		line, err := d.reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				return Value{}, io.ErrUnexpectedEOF
			}
			return Value{}, err
		}
		if !hasCRLF(line) {
			return Value{}, ErrNoCRLF
		}
		return Value{
			Type: Type(prefix),
			Data: trimCRLF(line),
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
