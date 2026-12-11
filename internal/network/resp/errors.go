package resp

import "errors"

var (
	ErrInputIsNotArray             = errors.New("input command is not array")
	ErrArrayIsTooLarge             = errors.New("array is too large, max elements in array is 1,048,576")
	ErrInvalidBulkStringLength     = errors.New("invalid bulk string array length")
	ErrBulkStringLengthIsTooLarge  = errors.New("bulk string length is too large, max length is 536,870,912 bytes")
	ErrInvalidLength               = errors.New("invalid RESP value length")
	ErrNoCRLF                      = errors.New("no CRLF symbols")
	ErrArrayElementIsNotBulkString = errors.New("element of input array must be a bulk string")
	ErrDataTooLarge                = errors.New("data is too large")
)
