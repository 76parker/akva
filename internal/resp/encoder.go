package resp

import (
	"bytes"
	"io"
	"strconv"
)

type Encoder struct {
	writer io.Writer
}

func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{writer: w}
}

func (e *Encoder) Encode(value Value) error {
	return e.encode(value, 0)
}

func (e *Encoder) encode(value Value, depth int) error {
	switch value.Type {
	case SimpleString, Error:

		isInvalidValueData := bytes.ContainsAny(value.Data, "\r") || bytes.ContainsAny(value.Data, "\n")
		if isInvalidValueData {
			return ErrInvalidValueData
		}
		responseBuf := make([]byte, 0, len(value.Data)+3)
		responseBuf = append(responseBuf, byte(value.Type))
		responseBuf = append(responseBuf, value.Data...)
		responseBuf = append(responseBuf, '\r', '\n')

		if err := e.writeResponse(responseBuf); err != nil {
			return err
		}
		return nil
	case Integer:
		number := strconv.FormatInt(value.Integer, 10)
		responseBuf := make([]byte, 0, 4)
		responseBuf = append(responseBuf, ':')
		responseBuf = append(responseBuf, number...)
		responseBuf = append(responseBuf, '\r', '\n')
		if err := e.writeResponse(responseBuf); err != nil {
			return err
		}
		return nil
	case BulkString:
		if value.Null {
			return e.writeResponse([]byte("$-1\r\n"))
		}
		if len(value.Data) > maxBulkSizeBytes {
			return ErrInvalidBulkLength
		}
		length := strconv.Itoa(len(value.Data))
		responseBuf := make([]byte, 0, len(value.Data)+len(length)+5)
		responseBuf = append(responseBuf, '$')
		responseBuf = append(responseBuf, length...)
		responseBuf = append(responseBuf, '\r', '\n')
		responseBuf = append(responseBuf, value.Data...)
		responseBuf = append(responseBuf, '\r', '\n')
		if err := e.writeResponse(responseBuf); err != nil {
			return err
		}
		return nil
	case Array:
		if depth >= maxArrayDepth {
			return ErrArrayTooDeep
		}
		if value.Null {
			return e.writeResponse([]byte("*-1\r\n"))
		}
		if len(value.Array) > 1_000_000 {
			return ErrInvalidArray
		}
		length := strconv.Itoa(len(value.Array))
		header := make([]byte, 0, len(length)+3)
		header = append(header, '*')
		header = append(header, length...)
		header = append(header, '\r', '\n')
		if err := e.writeResponse(header); err != nil {
			return err
		}
		for _, element := range value.Array {
			if err := e.encode(element, depth+1); err != nil {
				return err
			}
		}
		return nil
	default:
		return ErrUnknownRespType
	}
}

func (e *Encoder) writeResponse(buf []byte) error {
	n, err := e.writer.Write(buf)
	if err != nil {
		return err
	}
	if n != len(buf) {
		return io.ErrShortWrite
	}
	return nil
}
