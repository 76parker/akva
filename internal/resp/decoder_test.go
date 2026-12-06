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
	Name  string
	Input string
	Err   error
	resp.Value
}

var validTestSuite = []decoderTestSuite{
	{Name: "simple string", Input: "+OK\r\n", Value: resp.Value{Type: resp.SimpleString, Data: []byte("OK")}},
	{Name: "error", Input: "-ERR failed\r\n", Value: resp.Value{Type: resp.Error, Data: []byte("ERR failed")}},
	{Name: "positive integer", Input: ":42\r\n", Value: resp.Value{Type: resp.Integer, Integer: 42}},
	{Name: "negative integer", Input: ":-7\r\n", Value: resp.Value{Type: resp.Integer, Integer: -7}},
	{Name: "large integer", Input: ":10000000\r\n", Value: resp.Value{Type: resp.Integer, Integer: 10000000}},
	{Name: "larger integer", Input: ":9999999999\r\n", Value: resp.Value{Type: resp.Integer, Integer: 9999999999}},
	{Name: "large negative integer", Input: ":-9999999999\r\n", Value: resp.Value{Type: resp.Integer, Integer: -9999999999}},
	{Name: "bulk string", Input: "$5\r\nhello\r\n", Value: resp.Value{Type: resp.BulkString, Data: []byte("hello")}},
	{Name: "empty bulk string", Input: "$0\r\n\r\n", Value: resp.Value{Type: resp.BulkString, Data: []byte{}}},
	{Name: "null bulk string", Input: "$-1\r\n", Value: resp.Value{Type: resp.BulkString, Null: true}},
	{Name: "bulk string with CRLF and null byte", Input: "$4\r\na\r\n\x00\r\n", Value: resp.Value{Type: resp.BulkString, Data: []byte("a\r\n\x00")}},
	{Name: "empty array", Input: "*0\r\n", Value: resp.Value{Type: resp.Array, Array: []resp.Value{}}},
	{Name: "null array", Input: "*-1\r\n", Value: resp.Value{Type: resp.Array, Null: true}},
	{Name: "array with command", Input: "*2\r\n$3\r\nGET\r\n$4\r\nname\r\n", Value: resp.Value{Type: resp.Array, Array: []resp.Value{
		{Type: resp.BulkString, Data: []byte("GET")},
		{Type: resp.BulkString, Data: []byte("name")},
	}}},
	{Name: "nested array", Input: "*2\r\n:42\r\n*1\r\n+OK\r\n", Value: resp.Value{Type: resp.Array, Array: []resp.Value{
		{Type: resp.Integer, Integer: 42},
		{Type: resp.Array, Array: []resp.Value{{Type: resp.SimpleString, Data: []byte("OK")}}},
	}}},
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
	{Name: "invalid array length", Input: "*abc\r\n", Err: strconv.ErrSyntax},
	{Name: "negative array length", Input: "*-2\r\n", Err: resp.ErrInvalidArray},
	{Name: "array length too large", Input: "*1000001\r\n", Err: resp.ErrInvalidArray},
	{Name: "truncated array", Input: "*1\r\n", Err: io.ErrUnexpectedEOF},
	{Name: "truncated nested array", Input: "*1\r\n*1\r\n", Err: io.ErrUnexpectedEOF},
}

func TestDecoder(t *testing.T) {

	t.Run("valid_inputs", func(t *testing.T) {
		for _, expected := range validTestSuite {
			t.Run(expected.Name, func(t *testing.T) {
				reader := strings.NewReader(expected.Input)
				decoder := resp.NewDecoder(reader)
				value, err := decoder.Decode()
				require.NoError(t, err)
				assert.Equal(t, expected.Value, value)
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

func TestDecoderArrayDepth(t *testing.T) {
	t.Run("accepts 128 nested arrays", func(t *testing.T) {
		input := strings.Repeat("*1\r\n", 128) + ":42\r\n"
		decoder := resp.NewDecoder(strings.NewReader(input))
		value, err := decoder.Decode()
		require.NoError(t, err)

		for i := 0; i < 128; i++ {
			require.Equal(t, resp.Array, value.Type)
			require.Len(t, value.Array, 1)
			value = value.Array[0]
		}
		assert.Equal(t, resp.Value{Type: resp.Integer, Integer: 42}, value)
	})

	t.Run("rejects 129 nested arrays", func(t *testing.T) {
		input := strings.Repeat("*1\r\n", 129) + ":42\r\n"
		decoder := resp.NewDecoder(strings.NewReader(input))
		_, err := decoder.Decode()
		require.ErrorIs(t, err, resp.ErrArrayTooDeep)
	})
}
