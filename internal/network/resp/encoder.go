package resp

import (
	"fmt"
	"io"
	"strconv"
)

var (
	nullHeader = fmt.Appendf(nil, "%c-1\r\n", BulkStringHeader)
	errHeader  = fmt.Appendf(nil, "%cERR ", ErrorHeader)
)

// Encoder buffers RESP responses in order. Flush forwards pending responses to
// the underlying writer. An encoder must not be reused after a write error.
type Encoder struct {
	responseWriter io.Writer
	encoderBuffer
	err error
}

func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{responseWriter: w}
}

func (e *Encoder) write(data []byte) error {
	if e.err != nil {
		return e.err
	}
	for len(data) > 0 {
		if e.writtenBytes == 0 && len(data) >= len(e.buf) {
			n, err := e.responseWriter.Write(data)
			if err == nil && n != len(data) {
				err = io.ErrShortWrite
			}
			e.err = err
			return err
		}
		n := copy(e.buf[e.writtenBytes:], data)
		e.writtenBytes += n
		data = data[n:]
		if e.writtenBytes == len(e.buf) {
			if err := e.Flush(); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e *Encoder) WriteBulkString(bulkString []byte) error {
	header := append(e.headerBuf[:0], BulkStringHeader)
	header = strconv.AppendInt(header, int64(len(bulkString)), 10)
	header = append(header, crlfBytes...)
	if err := e.write(header); err != nil {
		return err
	}
	if err := e.write(bulkString); err != nil {
		return err
	}
	return e.write(crlfBytes)
}

func (e *Encoder) Flush() error {
	if e.err != nil {
		return e.err
	}
	if e.writtenBytes == 0 {
		return nil
	}
	n, err := e.responseWriter.Write(e.buf[:e.writtenBytes])
	if err == nil && n != e.writtenBytes {
		err = io.ErrShortWrite
	}
	if err != nil {
		e.err = err
		return err
	}
	e.writtenBytes = 0
	return nil
}

func (e *Encoder) WriteNullBulkString() error {
	return e.write(nullHeader)
}

func (e *Encoder) WriteError(message string) error {
	if err := e.write(errHeader); err != nil {
		return err
	}
	if err := e.write([]byte(message)); err != nil {
		return err
	}
	return e.write(crlfBytes)
}

func (e *Encoder) WriteSimpleString(value string) error {
	if err := e.write([]byte{SimpleStringHeader}); err != nil {
		return err
	}
	if err := e.write([]byte(value)); err != nil {
		return err
	}
	return e.write(crlfBytes)
}

func (e *Encoder) WriteInteger(value int64) error {
	header := append(e.headerBuf[:0], IntegerHeader)
	header = strconv.AppendInt(header, value, 10)
	header = append(header, crlfBytes...)
	return e.write(header)
}
