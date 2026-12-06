package resp

import "errors"

var (
	ErrUnknownRespType   = errors.New("unknown RESP type")
	ErrNoCRLF            = errors.New("no CRLF in input end")
	ErrInvalidBulkLength = errors.New("invalid BulkString length")
)
