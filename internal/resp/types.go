package resp

// Type it's one byte which represents RESP data type in accordance with RESP specification protocol by Redis.io
//
// # Links
//
// https://redis.io/docs/latest/develop/reference/protocol-spec
type Type byte

const (
	// SimpleString represents a string that cannot contain CR or LF.
	//
	// # Links
	//
	// https://redis.io/docs/latest/develop/reference/protocol-spec/#simple-strings
	//
	// # Examples
	//
	//	+OK\r\n
	SimpleString Type = '+'

	// Error represents a simple error message.
	//
	// # Links
	//
	// https://redis.io/docs/latest/develop/reference/protocol-spec/#simple-errors
	//
	// # Examples
	//
	//	-ERR unknown command\r\n
	Error Type = '-'

	// Integer represents a signed 64-bit integer.
	//
	// # Links
	//
	// https://redis.io/docs/latest/develop/reference/protocol-spec/#integers
	//
	// # Examples
	//
	//	:42\r\n
	Integer Type = ':'

	// BulkString represents binary-safe data prefixed by its length in bytes.
	// In RESP2, a length of -1 represents a null bulk string.
	//
	// # Links
	//
	// https://redis.io/docs/latest/develop/reference/protocol-spec/#bulk-strings
	//
	// # Examples
	//
	//	$5\r\nhello\r\n
	//	$-1\r\n
	BulkString Type = '$'

	// Array represents an ordered sequence of RESP values, which may be nested.
	// In RESP2, a length of -1 represents a null array.
	//
	// # Links
	//
	// https://redis.io/docs/latest/develop/reference/protocol-spec/#arrays
	//
	// # Examples
	//
	//	*2\r\n:1\r\n:2\r\n
	//	*-1\r\n
	Array Type = '*'
)

type Value struct {
	Type    Type
	Data    []byte
	Integer int64
	Array   []Value
	Null    bool
}
