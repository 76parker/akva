package resp_test

import (
	"bytes"
	"errors"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gokv/internal/resp"
)

type testWriter struct {
	err error
}

func (w testWriter) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	return len(p) - 1, nil
}

func TestEncoder(t *testing.T) {
	t.Run("SimpleString", func(t *testing.T) {
		type testCase struct {
			tcName string
			value  resp.Value
			output string
			err    error
		}
		t.Run("valid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "simple string", value: resp.Value{Type: resp.SimpleString, Data: []byte("OK")}, output: "+OK\r\n"},
				{tcName: "empty simple string", value: resp.Value{Type: resp.SimpleString}, output: "+\r\n"},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					var buf bytes.Buffer
					encoder := resp.NewEncoder(&buf)
					require.NoError(t, encoder.Encode(tc.value))
					assert.Equal(t, tc.output, buf.String())
				})
			}
		})
		t.Run("invalid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "carriage return in simple string", value: resp.Value{Type: resp.SimpleString, Data: []byte("a\rb")}, err: resp.ErrInvalidValueData},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					var buf bytes.Buffer
					encoder := resp.NewEncoder(&buf)
					require.ErrorIs(t, encoder.Encode(tc.value), tc.err)
					assert.Empty(t, buf.Bytes())
				})
			}
		})
	})
	t.Run("Error", func(t *testing.T) {
		type testCase struct {
			tcName string
			value  resp.Value
			output string
			err    error
		}
		t.Run("valid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "error", value: resp.Value{Type: resp.Error, Data: []byte("ERR failed")}, output: "-ERR failed\r\n"},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					var buf bytes.Buffer
					encoder := resp.NewEncoder(&buf)
					require.NoError(t, encoder.Encode(tc.value))
					assert.Equal(t, tc.output, buf.String())
				})
			}
		})
		t.Run("invalid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "newline in error", value: resp.Value{Type: resp.Error, Data: []byte("a\nb")}, err: resp.ErrInvalidValueData},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					var buf bytes.Buffer
					encoder := resp.NewEncoder(&buf)
					require.ErrorIs(t, encoder.Encode(tc.value), tc.err)
					assert.Empty(t, buf.Bytes())
				})
			}
		})
	})
	t.Run("Integer", func(t *testing.T) {
		type testCase struct {
			tcName string
			value  resp.Value
			output string
			err    error
		}
		t.Run("valid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "positive integer", value: resp.Value{Type: resp.Integer, Integer: 42}, output: ":42\r\n"},
				{tcName: "negative integer", value: resp.Value{Type: resp.Integer, Integer: -7}, output: ":-7\r\n"},
				{tcName: "zero integer", value: resp.Value{Type: resp.Integer, Integer: 0}, output: ":0\r\n"},
				{tcName: "minimum integer", value: resp.Value{Type: resp.Integer, Integer: math.MinInt64}, output: ":-9223372036854775808\r\n"},
				{tcName: "maximum integer", value: resp.Value{Type: resp.Integer, Integer: math.MaxInt64}, output: ":9223372036854775807\r\n"},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					var buf bytes.Buffer
					encoder := resp.NewEncoder(&buf)
					require.NoError(t, encoder.Encode(tc.value))
					assert.Equal(t, tc.output, buf.String())
				})
			}
		})
	})
	t.Run("BulkString", func(t *testing.T) {
		type testCase struct {
			tcName string
			value  resp.Value
			output string
			err    error
		}
		t.Run("valid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "bulk string", value: resp.Value{Type: resp.BulkString, Data: []byte("hello")}, output: "$5\r\nhello\r\n"},
				{tcName: "empty bulk string", value: resp.Value{Type: resp.BulkString, Data: []byte{}}, output: "$0\r\n\r\n"},
				{tcName: "null bulk string", value: resp.Value{Type: resp.BulkString, Null: true}, output: "$-1\r\n"},
				{tcName: "binary bulk string", value: resp.Value{Type: resp.BulkString, Data: []byte("a\r\n\x00")}, output: "$4\r\na\r\n\x00\r\n"},
				{tcName: "multibyte bulk string", value: resp.Value{Type: resp.BulkString, Data: []byte("ёж")}, output: "$4\r\nёж\r\n"},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					var buf bytes.Buffer
					encoder := resp.NewEncoder(&buf)
					require.NoError(t, encoder.Encode(tc.value))
					assert.Equal(t, tc.output, buf.String())
				})
			}
		})
	})
	t.Run("Array", func(t *testing.T) {
		type testCase struct {
			tcName string
			value  resp.Value
			output string
			err    error
		}
		t.Run("valid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "empty array", value: resp.Value{Type: resp.Array, Array: []resp.Value{}}, output: "*0\r\n"},
				{tcName: "null array", value: resp.Value{Type: resp.Array, Null: true}, output: "*-1\r\n"},
				{tcName: "command array", value: resp.Value{Type: resp.Array, Array: []resp.Value{
					{Type: resp.BulkString, Data: []byte("GET")},
					{Type: resp.BulkString, Data: []byte("name")},
				}}, output: "*2\r\n$3\r\nGET\r\n$4\r\nname\r\n"},
				{tcName: "nested array", value: resp.Value{Type: resp.Array, Array: []resp.Value{
					{Type: resp.Integer, Integer: 42},
					{Type: resp.Array, Array: []resp.Value{{Type: resp.SimpleString, Data: []byte("OK")}}},
				}}, output: "*2\r\n:42\r\n*1\r\n+OK\r\n"},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					var buf bytes.Buffer
					encoder := resp.NewEncoder(&buf)
					require.NoError(t, encoder.Encode(tc.value))
					assert.Equal(t, tc.output, buf.String())
				})
			}
		})
	})
	t.Run("Unknown", func(t *testing.T) {
		type testCase struct {
			tcName string
			value  resp.Value
			output string
			err    error
		}
		t.Run("invalid_inputs", func(t *testing.T) {
			suite := []testCase{
				{tcName: "unknown type", value: resp.Value{Type: '?'}, err: resp.ErrUnknownRespType},
			}
			for _, tc := range suite {
				t.Run(tc.tcName, func(t *testing.T) {
					var buf bytes.Buffer
					encoder := resp.NewEncoder(&buf)
					require.ErrorIs(t, encoder.Encode(tc.value), tc.err)
					assert.Empty(t, buf.Bytes())
				})
			}
		})
	})
	t.Run("writer_errors", func(t *testing.T) {
		writeErr := errors.New("write failed")
		type testCase struct {
			name   string
			writer io.Writer
			err    error
		}
		suite := []testCase{
			{name: "write error", writer: testWriter{err: writeErr}, err: writeErr},
			{name: "short write", writer: testWriter{}, err: io.ErrShortWrite},
		}
		for _, tc := range suite {
			t.Run(tc.name, func(t *testing.T) {
				encoder := resp.NewEncoder(tc.writer)
				err := encoder.Encode(resp.Value{Type: resp.SimpleString, Data: []byte("OK")})
				require.ErrorIs(t, err, tc.err)
			})
		}
	})

	t.Run("boundary_errors", func(t *testing.T) {
		type testCase struct {
			tcName string
			value  resp.Value
			output string
			err    error
		}
		suite := []testCase{
			{tcName: "bulk string exceeds size limit", value: resp.Value{Type: resp.BulkString, Data: make([]byte, 64*1024*1024+1)}, err: resp.ErrInvalidBulkLength},
			{tcName: "array element error", value: resp.Value{Type: resp.Array, Array: []resp.Value{{Type: '?'}}}, output: "*1\r\n", err: resp.ErrUnknownRespType},
		}
		for _, tc := range suite {
			t.Run(tc.tcName, func(t *testing.T) {
				var buf bytes.Buffer
				err := resp.NewEncoder(&buf).Encode(tc.value)
				require.ErrorIs(t, err, tc.err)
				assert.Equal(t, tc.output, buf.String())
			})
		}
	})
}

func TestEncoderArrayDepth(t *testing.T) {
	type testCase struct {
		name  string
		depth int
		err   error
	}
	suite := []testCase{
		{name: "accepts 128 nested arrays", depth: 128},
		{name: "rejects 129 nested arrays", depth: 129, err: resp.ErrArrayTooDeep},
	}
	for _, tc := range suite {
		t.Run(tc.name, func(t *testing.T) {
			value := resp.Value{Type: resp.Integer, Integer: 42}
			for i := 0; i < tc.depth; i++ {
				value = resp.Value{Type: resp.Array, Array: []resp.Value{value}}
			}
			var buf bytes.Buffer
			err := resp.NewEncoder(&buf).Encode(value)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, strings.Repeat("*1\r\n", tc.depth)+":42\r\n", buf.String())
		})
	}
}
