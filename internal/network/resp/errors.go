package resp

import "errors"

var (
	ErrUnknownRespType    = errors.New("unknown RESP type")
	ErrNoCRLFEnding       = errors.New("no CRLF in input ending")
	ErrInvalidBulkLength  = errors.New("invalid BulkString length")
	ErrInvalidArray       = errors.New("invalid Array length")
	ErrArrayTooDeep       = errors.New("array nesting is too deep")
	ErrHeaderLineIsTooBig = errors.New("header line is too big")
	ErrInvalidValueData   = errors.New("invalid returning value data")

	ErrDataTooLarge = errors.New("data is too large")
)
