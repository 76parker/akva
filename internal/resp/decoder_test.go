package resp_test

import (
	"gokv/internal/resp"
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type decoderTestSuite struct {
	Name    string
	Type    resp.Type
	Input   string
	Data    []byte
	Integer int64
	Null    bool
	Err     error
}

var validTestSuite = []decoderTestSuite{
	{Name: "simple string", Type: resp.SimpleString, Input: "+OK\r\n", Data: []byte("OK")},
	{Name: "error", Type: resp.Error, Input: "-ERR failed\r\n", Data: []byte("ERR failed")},
	{Name: "positive integer", Type: resp.Integer, Input: ":42\r\n", Integer: 42},
	{Name: "negative integer", Type: resp.Integer, Input: ":-7\r\n", Integer: -7},
	{Name: "large integer", Type: resp.Integer, Input: ":10000000\r\n", Integer: 10000000},
	{Name: "larger integer", Type: resp.Integer, Input: ":9999999999\r\n", Integer: 9999999999},
	{Name: "large negative integer", Type: resp.Integer, Input: ":-9999999999\r\n", Integer: -9999999999},
	{Name: "bulk string", Type: resp.BulkString, Input: "$5\r\nhello\r\n", Data: []byte("hello")},
	{Name: "empty bulk string", Type: resp.BulkString, Input: "$0\r\n\r\n", Data: []byte{}},
	{Name: "null bulk string", Type: resp.BulkString, Input: "$-1\r\n", Null: true},
	{Name: "bulk string with CRLF and null byte", Type: resp.BulkString, Input: "$4\r\na\r\n\x00\r\n", Data: []byte("a\r\n\x00")},
}

var invalidTestSuite = []decoderTestSuite{
	{Name: "unknown prefix", Input: "?value\r\n", Err: resp.ErrUnknownRespType},
	{Name: "missing carriage return", Input: "+OK\n", Err: resp.ErrNoCRLF},
	{Name: "truncated string", Input: "+OK", Err: io.ErrUnexpectedEOF},
	{Name: "truncated error", Input: "-ERR", Err: io.ErrUnexpectedEOF},
	{Name: "truncated integer", Input: ":42\r", Err: io.ErrUnexpectedEOF},
	{Name: "invalid integer", Input: ":abc\r\n", Err: strconv.ErrSyntax},
	{Name: "empty integer", Input: ":\r\n", Err: strconv.ErrSyntax},
	{Name: "integer overflow", Input: ":9223372036854775808\r\n", Err: strconv.ErrRange},
	{Name: "invalid bulk length", Input: "$abc\r\n", Err: strconv.ErrSyntax},
	{Name: "negative bulk length", Input: "$-2\r\n", Err: resp.ErrInvalidBulkLength},
	{Name: "bulk length too large", Input: "$67108865\r\n", Err: resp.ErrInvalidBulkLength},
	{Name: "truncated bulk data", Input: "$5\r\nhel", Err: io.ErrUnexpectedEOF},
	{Name: "missing bulk terminator", Input: "$3\r\nabc", Err: io.ErrUnexpectedEOF},
	{Name: "truncated bulk terminator", Input: "$3\r\nabc\r", Err: io.ErrUnexpectedEOF},
	{Name: "invalid bulk terminator", Input: "$3\r\nabcXX", Err: resp.ErrNoCRLF},
}

func TestDecoder(t *testing.T) {

	t.Run("valid_inputs", func(t *testing.T) {
		for _, expected := range validTestSuite {
			t.Run(expected.Name, func(t *testing.T) {
				reader := strings.NewReader(expected.Input)
				decoder := resp.NewDecoder(reader)
				value, err := decoder.Decode()
				require.NoError(t, err)
				assert.Equal(t, expected.Type, value.Type)
				assert.Equal(t, expected.Data, value.Data)
				assert.Equal(t, expected.Integer, value.Integer)
				assert.Equal(t, expected.Null, value.Null)
			})
		}
	})
	t.Run("invalid_inputs", func(t *testing.T) {
		for _, tc := range invalidTestSuite {
			t.Run(tc.Name, func(t *testing.T) {
				decoder := resp.NewDecoder(strings.NewReader(tc.Input))
				_, err := decoder.Decode()
				require.ErrorIs(t, err, tc.Err)
			})
		}
	})

}
