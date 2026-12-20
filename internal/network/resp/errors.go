package resp

import "errors"

var (
	ErrInputIsNotArray          = errors.New("input command is not array")
	ErrArrayIsTooLarge          = errors.New("array is too large, max elements in array is 1,048,576")
	ErrInvalidBulkStringLength  = errors.New("invalid bulk string array length")
	ErrBulkStringSizeIsTooLarge = errors.New("bulk string size is too large, max length is 2048 bytes")
	ErrInvalidLength            = errors.New("invalid RESP value size header")
	ErrNoCRLF                   = errors.New("no CRLF symbols")
	ErrInvalidBulkStringHeader  = errors.New("element of input array must be a bulk string")
	ErrDataTooLarge             = errors.New("data is too large")
	ErrCommandSizeTooLarge      = errors.New("command size too large")
	ErrKeySizeTooLarge          = errors.New("key size too large")
	ErrNullBulkStringNotAllowed = errors.New("null bulk string is not allowed")
)
