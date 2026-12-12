package resp

import (
	"io"
	"net"
	"strconv"
)

type Encoder struct {
	responseWriter io.Writer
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

	bufs := net.Buffers{
		header,
		bulkString,
		crlfBytes,
	}
	if _, err := bufs.WriteTo(e.responseWriter); err != nil {
		return err
	}
	return nil
}
