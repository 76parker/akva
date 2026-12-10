package resp

import (
	"bufio"
	"bytes"
	"errors"
	"io"
)

type Args struct {
	Command Command
	Data    []byte
}

const (
	maxSimpleStringSizeBytes = 1024
	maxHeaderSizeBytes       = 64 * 1024
	maxBulkSizeBytes         = 64 * 1024 * 1024
	maxArrayDepth            = 128
)

var (
	crlfBytes = []byte{'\r', '\n'}
)

type Decoder struct {
	reader *bufio.Reader
}

func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{reader: bufio.NewReader(r)}
}

// Decode reads and decodes the next RESP value from the input stream.
func (d *Decoder) Decode() (Args, error) {
	return d.decode()
}

func (d *Decoder) decode() (Args, error) {
	prefix, err := d.reader.ReadByte()
	if err != nil {
		return Args{}, err
	}
	switch Type(prefix) {
	case SimpleString, Integer:
		return d.decodeSimpleString()
	default:
		return Args{}, ErrUnknownRespType
	}
}

func trimCRLF(data []byte) []byte {
	return bytes.TrimSuffix(data, crlfBytes)
}

func hasCRLFEnding(data []byte) bool {
	return bytes.HasSuffix(data, crlfBytes)
}

func (d *Decoder) decodeSimpleString() (Args, error) {
	rawBuf, err := d.reader.ReadSlice('\n')
	if err != nil {
		if errors.Is(err, io.EOF) {
			return Args{}, io.ErrUnexpectedEOF
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			return Args{}, ErrDataTooLarge
		}
		return Args{}, err
	}
	if !hasCRLFEnding(rawBuf) {
		return Args{}, ErrNoCRLFEnding
	}
	simpleStringData := trimCRLF(rawBuf)

	if len(simpleStringData) > maxSimpleStringSizeBytes {
		return Args{}, ErrDataTooLarge
	}

	return Args{
		Command: NoCommand,
		Data:    bytes.Clone(simpleStringData),
	}, nil
}
