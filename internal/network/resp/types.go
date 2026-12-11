package resp

// Type it's one byte which represents RESP data type in accordance with RESP specification protocol by Redis.io
//
// # Links
//
// https://redis.io/docs/latest/develop/reference/protocol-spec
type HeaderType = byte

const (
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
)
