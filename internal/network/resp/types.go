package resp

// Type it's one byte which represents RESP data type in accordance with RESP specification protocol by redis.io
//
// # Links
//
// https://redis.io/docs/latest/develop/reference/protocol-spec
type HeaderType = byte

const (
	// BulkStringHeader marks a binary-safe RESP string. The byte length is
	// followed by CRLF, the payload, and a final CRLF. In RESP2, $-1\r\n
	// represents a null bulk string.
	//
	// # Links
	//
	// https://redis.io/docs/latest/develop/reference/protocol-spec/#bulk-strings
	//
	// # Examples
	//
	//	input: $4\r\nIvan\r\n
	//	value: Ivan
	BulkStringHeader HeaderType = '$'

	// Array represents an ordered sequence of RESP values, which may be nested.
	// In RESP2, a length of -1 represents a null array.
	//
	// # Links
	//
	// https://redis.io/docs/latest/develop/reference/protocol-spec/#arrays
	//
	// # Examples
	//
	//  input: *3\r\n$3\r\nSET\r\n$6\r\nuser:1\r\n$4\r\nIvan\r\n
	//  command: SET user:1 Ivan
	ArrayHeader HeaderType = '*'

	// ErrorHeader marks a RESP simple error. The message ends with CRLF and
	// cannot contain CR or LF. Redis uses ERR as a generic error prefix.
	//
	// # Links
	//
	// https://redis.io/docs/latest/develop/reference/protocol-spec/#simple-errors
	//
	// # Examples
	//
	//	input: -ERR unknown command\r\n
	//	message: ERR unknown command
	ErrorHeader HeaderType = '-'

	// SimpleStringHeader marks a RESP simple string. The value ends with
	// CRLF and cannot contain CR or LF.
	//
	// # Links
	//
	// https://redis.io/docs/latest/develop/reference/protocol-spec/#simple-strings
	//
	// # Examples
	//
	//	input: +PONG\r\n
	//	value: PONG
	SimpleStringHeader HeaderType = '+'

	// IntegerHeader marks a signed 64-bit RESP integer written in base 10
	// and terminated by CRLF.
	//
	// # Links
	//
	// https://redis.io/docs/latest/develop/reference/protocol-spec/#integers
	//
	// # Examples
	//
	//	input: :2\r\n
	//	value: 2
	IntegerHeader HeaderType = ':'
)
