package resp

import (
	"io"
	"net"
	"strconv"
)

type Encoder struct {
	responseWriter io.Writer
	headerBuf      [32]byte
	nullHeader     [3]byte
}

func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{
		responseWriter: w,
		nullHeader:     [3]byte{'$', '-', '1'},
	}
}

func (e *Encoder) WriteBulkString(bulkString []byte) error {
	header := append(e.headerBuf[:0], BulkStringHeader)
	header = strconv.AppendInt(header, int64(len(bulkString)), 10)
	header = append(header, crlfBytes...)

	bufs := net.Buffers{
		header,
		bulkString,
		crlfBytes,
	}

	_, err := bufs.WriteTo(e.responseWriter)
	return err
}

func (e *Encoder) WriteNullBulkString() error {
	header := append(e.headerBuf[:0], e.nullHeader[:]...)
	header = append(header, crlfBytes...)

	_, err := e.responseWriter.Write(header)
	return err
}
