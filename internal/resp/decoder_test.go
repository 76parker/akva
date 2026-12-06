package resp_test

import (
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gokv/internal/resp"
)

func TestDecoder(t *testing.T) {
	t.Run("SimpleString", func(t *testing.T) {
		type testCase struct {
			tcName   string
			input    string
			expected resp.Value
			err      error
		}
		t.Run("valid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "simple string", input: "+OK\r\n", expected: resp.Value{Type: resp.SimpleString, Data: []byte("OK")}},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					decoder := resp.NewDecoder(strings.NewReader(tc.input))
					value, err := decoder.Decode()
					require.NoError(t, err)
					assert.Equal(t, tc.expected, value)
				})
			}
		})
		t.Run("invalid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "missing carriage return", input: "+OK\n", err: resp.ErrNoCRLF},
				{tcName: "truncated string", input: "+OK", err: io.ErrUnexpectedEOF},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					decoder := resp.NewDecoder(strings.NewReader(tc.input))
					_, err := decoder.Decode()
					require.ErrorIs(t, err, tc.err)
				})
			}
		})
	})
	t.Run("Error", func(t *testing.T) {
		type testCase struct {
			tcName   string
			input    string
			expected resp.Value
			err      error
		}
		t.Run("valid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "error", input: "-ERR failed\r\n", expected: resp.Value{Type: resp.Error, Data: []byte("ERR failed")}},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					decoder := resp.NewDecoder(strings.NewReader(tc.input))
					value, err := decoder.Decode()
					require.NoError(t, err)
					assert.Equal(t, tc.expected, value)
				})
			}
		})
		t.Run("invalid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "truncated error", input: "-ERR", err: io.ErrUnexpectedEOF},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					decoder := resp.NewDecoder(strings.NewReader(tc.input))
					_, err := decoder.Decode()
					require.ErrorIs(t, err, tc.err)
				})
			}
		})
	})
	t.Run("Integer", func(t *testing.T) {
		type testCase struct {
			tcName   string
			input    string
			expected resp.Value
			err      error
		}
		t.Run("valid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "positive integer", input: ":42\r\n", expected: resp.Value{Type: resp.Integer, Integer: 42}},
				{tcName: "negative integer", input: ":-7\r\n", expected: resp.Value{Type: resp.Integer, Integer: -7}},
				{tcName: "large integer", input: ":10000000\r\n", expected: resp.Value{Type: resp.Integer, Integer: 10000000}},
				{tcName: "larger integer", input: ":9999999999\r\n", expected: resp.Value{Type: resp.Integer, Integer: 9999999999}},
				{tcName: "large negative integer", input: ":-9999999999\r\n", expected: resp.Value{Type: resp.Integer, Integer: -9999999999}},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					decoder := resp.NewDecoder(strings.NewReader(tc.input))
					value, err := decoder.Decode()
					require.NoError(t, err)
					assert.Equal(t, tc.expected, value)
				})
			}
		})
		t.Run("invalid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "truncated integer", input: ":42\r", err: io.ErrUnexpectedEOF},
				{tcName: "invalid integer", input: ":abc\r\n", err: strconv.ErrSyntax},
				{tcName: "empty integer", input: ":\r\n", err: strconv.ErrSyntax},
				{tcName: "integer overflow", input: ":9223372036854775808\r\n", err: strconv.ErrRange},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					decoder := resp.NewDecoder(strings.NewReader(tc.input))
					_, err := decoder.Decode()
					require.ErrorIs(t, err, tc.err)
				})
			}
		})
	})
	t.Run("BulkString", func(t *testing.T) {
		type testCase struct {
			tcName   string
			input    string
			expected resp.Value
			err      error
		}
		t.Run("valid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "bulk string", input: "$5\r\nhello\r\n", expected: resp.Value{Type: resp.BulkString, Data: []byte("hello")}},
				{tcName: "empty bulk string", input: "$0\r\n\r\n", expected: resp.Value{Type: resp.BulkString, Data: []byte{}}},
				{tcName: "null bulk string", input: "$-1\r\n", expected: resp.Value{Type: resp.BulkString, Null: true}},
				{tcName: "bulk string with CRLF and null byte", input: "$4\r\na\r\n\x00\r\n", expected: resp.Value{Type: resp.BulkString, Data: []byte("a\r\n\x00")}},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					decoder := resp.NewDecoder(strings.NewReader(tc.input))
					value, err := decoder.Decode()
					require.NoError(t, err)
					assert.Equal(t, tc.expected, value)
				})
			}
		})
		t.Run("invalid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "invalid bulk length", input: "$abc\r\n", err: strconv.ErrSyntax},
				{tcName: "negative bulk length", input: "$-2\r\n", err: resp.ErrInvalidBulkLength},
				{tcName: "bulk length too large", input: "$67108865\r\n", err: resp.ErrInvalidBulkLength},
				{tcName: "truncated bulk data", input: "$5\r\nhel", err: io.ErrUnexpectedEOF},
				{tcName: "missing bulk terminator", input: "$3\r\nabc", err: io.ErrUnexpectedEOF},
				{tcName: "truncated bulk terminator", input: "$3\r\nabc\r", err: io.ErrUnexpectedEOF},
				{tcName: "invalid bulk terminator", input: "$3\r\nabcXX", err: resp.ErrNoCRLF},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					decoder := resp.NewDecoder(strings.NewReader(tc.input))
					_, err := decoder.Decode()
					require.ErrorIs(t, err, tc.err)
				})
			}
		})
	})
	t.Run("Array", func(t *testing.T) {
		type testCase struct {
			tcName   string
			input    string
			expected resp.Value
			err      error
		}
		t.Run("valid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "empty array", input: "*0\r\n", expected: resp.Value{Type: resp.Array, Array: []resp.Value{}}},
				{tcName: "null array", input: "*-1\r\n", expected: resp.Value{Type: resp.Array, Null: true}},
				{tcName: "array with command", input: "*2\r\n$3\r\nGET\r\n$4\r\nname\r\n", expected: resp.Value{Type: resp.Array, Array: []resp.Value{
					{Type: resp.BulkString, Data: []byte("GET")},
					{Type: resp.BulkString, Data: []byte("name")},
				}}},
				{tcName: "nested array", input: "*2\r\n:42\r\n*1\r\n+OK\r\n", expected: resp.Value{Type: resp.Array, Array: []resp.Value{
					{Type: resp.Integer, Integer: 42},
					{Type: resp.Array, Array: []resp.Value{{Type: resp.SimpleString, Data: []byte("OK")}}},
				}}},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					decoder := resp.NewDecoder(strings.NewReader(tc.input))
					value, err := decoder.Decode()
					require.NoError(t, err)
					assert.Equal(t, tc.expected, value)
				})
			}
		})
		t.Run("invalid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "invalid array length", input: "*abc\r\n", err: strconv.ErrSyntax},
				{tcName: "negative array length", input: "*-2\r\n", err: resp.ErrInvalidArray},
				{tcName: "array length too large", input: "*1000001\r\n", err: resp.ErrInvalidArray},
				{tcName: "truncated array", input: "*1\r\n", err: io.ErrUnexpectedEOF},
				{tcName: "truncated nested array", input: "*1\r\n*1\r\n", err: io.ErrUnexpectedEOF},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					decoder := resp.NewDecoder(strings.NewReader(tc.input))
					_, err := decoder.Decode()
					require.ErrorIs(t, err, tc.err)
				})
			}
		})
	})
	t.Run("Unknown", func(t *testing.T) {
		type testCase struct {
			tcName   string
			input    string
			expected resp.Value
			err      error
		}
		t.Run("invalid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "unknown prefix", input: "?value\r\n", err: resp.ErrUnknownRespType},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					decoder := resp.NewDecoder(strings.NewReader(tc.input))
					_, err := decoder.Decode()
					require.ErrorIs(t, err, tc.err)
				})
			}
		})
	})
}

func TestDecoderArrayDepth(t *testing.T) {
	type testCase struct {
		tcName string
		depth  int
		err    error
	}
	suite := []testCase{
		{tcName: "accepts 128 nested arrays", depth: 128},
		{tcName: "rejects 129 nested arrays", depth: 129, err: resp.ErrArrayTooDeep},
	}
	for _, tc := range suite {
		t.Run(tc.tcName, func(t *testing.T) {
			input := strings.Repeat("*1\r\n", tc.depth) + ":42\r\n"
			value, err := resp.NewDecoder(strings.NewReader(input)).Decode()
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			for i := 0; i < tc.depth; i++ {
				require.Equal(t, resp.Array, value.Type)
				require.Len(t, value.Array, 1)
				value = value.Array[0]
			}
			assert.Equal(t, resp.Value{Type: resp.Integer, Integer: 42}, value)
		})
	}
}

func TestDecoderHeaderSizeLimit(t *testing.T) {
	const limit = 64 * 1024
	type testCase struct {
		tcName   string
		input    string
		expected resp.Value
		err      error
	}
	data := strings.Repeat("a", limit)
	suite := []testCase{
		{tcName: "accepts header at limit", input: "+" + data + "\r\n", expected: resp.Value{Type: resp.SimpleString, Data: []byte(data)}},
		{tcName: "rejects header above limit", input: "+" + strings.Repeat("a", limit+1) + "\r\n", err: resp.ErrHeaderLineIsTooBig},
		{tcName: "rejects oversized unterminated header", input: "+" + strings.Repeat("a", limit+3), err: resp.ErrHeaderLineIsTooBig},
	}
	for _, tc := range suite {
		t.Run(tc.tcName, func(t *testing.T) {
			value, err := resp.NewDecoder(strings.NewReader(tc.input)).Decode()
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.expected, value)
		})
	}
}
