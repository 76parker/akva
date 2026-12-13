package resp

import (
	"fmt"
	"io"
	"net"
	"strconv"
)

var (
	nullHeader = fmt.Appendf(nil, "%c-1\r\n", BulkStringHeader) // "$-1\r\n"
	errHeader  = fmt.Appendf(nil, "%cERR ", ErrorHeader)        // "-ERR "
)

type Encoder struct {
	responseWriter io.Writer
	bufs           net.Buffers
	bulkParts      [3][]byte
	headerBuf      [32]byte
}

func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{
		responseWriter: w,
	}
}

func (e *Encoder) WriteBulkString(bulkString []byte) error {
	header := append(e.headerBuf[:0], BulkStringHeader)
	header = strconv.AppendInt(header, int64(len(bulkString)), 10)
	header = append(header, crlfBytes...)

	// WriteTo advances the slice as it consumes the parts.
	e.bulkParts = [3][]byte{header, bulkString, crlfBytes}
	e.bufs = e.bulkParts[:]

	_, err := e.bufs.WriteTo(e.responseWriter)
	clear(e.bulkParts[:])
	return err
}

func (e *Encoder) WriteNullBulkString() error {
	_, err := e.responseWriter.Write(nullHeader)
	return err
}

func (e *Encoder) WriteError(message string) error {
	header := append(e.headerBuf[:0], errHeader...)
	header = append(header, []byte(message)...)
	header = append(header, crlfBytes...)
	_, err := e.responseWriter.Write(header)
	return err
}

func (e *Encoder) WriteSimpleString(value string) error {
	header := append(e.headerBuf[:0], SimpleStringHeader)
	header = append(header, []byte(value)...)
	header = append(header, crlfBytes...)
	_, err := e.responseWriter.Write(header)
	return err
}

func (e *Encoder) WriteInteger(value int64) error {
	header := append(e.headerBuf[:0], IntegerHeader)
	header = strconv.AppendInt(header, value, 10)
	header = append(header, crlfBytes...)
	_, err := e.responseWriter.Write(header)

	return err
}
