package resp_test

import (
	"akva/internal/network/resp"
	"bytes"
	"io"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type closedWriter struct{}

func (closedWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

//nolint:gocognit
func TestEncoder(t *testing.T) {
	t.Parallel()

	type validTestCase struct {
		name     string
		input    string
		expected string
	}
	type invalidTestCase struct {
		name        string
		input       string
		expectedErr error
	}

	newValidTestCase := func(name, input, expected string) validTestCase {
		return validTestCase{name: name, input: input, expected: expected}
	}
	newInvalidTestCase := func(name, input string, expectedErr error) invalidTestCase {
		return invalidTestCase{name: name, input: input, expectedErr: expectedErr}
	}

	t.Run("WriteBulkString", func(t *testing.T) {
		t.Run("ValidInputs", func(t *testing.T) {
			testSuite := []validTestCase{
				newValidTestCase("simple_value", "val", "$3\r\nval\r\n"),
				newValidTestCase("value_with_spaces", "val val", "$7\r\nval val\r\n"),
				newValidTestCase("empty_value", "", "$0\r\n\r\n"),
				newValidTestCase("utf8_value", "я", "$2\r\nя\r\n"),
				newValidTestCase("binary_value", "\x00\r\n\xff", "$4\r\n\x00\r\n\xff\r\n"),
			}
			for _, tc := range testSuite {
				t.Run(tc.name, func(t *testing.T) {
					var responseBuffer bytes.Buffer
					encoder := resp.NewEncoder(&responseBuffer)
					err := encoder.WriteBulkString([]byte(tc.input))
					require.NoError(t, err)
					require.NoError(t, encoder.Flush())
					assert.Equal(t, []byte(tc.expected), responseBuffer.Bytes())
				})
			}
		})
		t.Run("InvalidInputs", func(t *testing.T) {
			testSuite := []invalidTestCase{
				newInvalidTestCase("closed_writer", "val", io.ErrClosedPipe),
			}
			for _, tc := range testSuite {
				t.Run(tc.name, func(t *testing.T) {
					encoder := resp.NewEncoder(closedWriter{})
					err := encoder.WriteBulkString([]byte(tc.input))
					require.NoError(t, err)
					assert.ErrorIs(t, encoder.Flush(), tc.expectedErr)
				})
			}
		})
	})

	t.Run("WriteSimpleString", func(t *testing.T) {
		t.Run("ValidInputs", func(t *testing.T) {
			testSuite := []validTestCase{
				newValidTestCase("pong", "PONG", "+PONG\r\n"),
				newValidTestCase("ok", "OK", "+OK\r\n"),
				newValidTestCase("empty_value", "", "+\r\n"),
			}
			for _, tc := range testSuite {
				t.Run(tc.name, func(t *testing.T) {
					var responseBuffer bytes.Buffer
					encoder := resp.NewEncoder(&responseBuffer)
					err := encoder.WriteSimpleString(tc.input)
					require.NoError(t, err)
					require.NoError(t, encoder.Flush())
					assert.Equal(t, []byte(tc.expected), responseBuffer.Bytes())
				})
			}
		})
		t.Run("InvalidInputs", func(t *testing.T) {
			testSuite := []invalidTestCase{
				newInvalidTestCase("closed_writer", "PONG", io.ErrClosedPipe),
			}
			for _, tc := range testSuite {
				t.Run(tc.name, func(t *testing.T) {
					encoder := resp.NewEncoder(closedWriter{})
					err := encoder.WriteSimpleString(tc.input)
					require.NoError(t, err)
					assert.ErrorIs(t, encoder.Flush(), tc.expectedErr)
				})
			}
		})
	})

	t.Run("WriteInteger", func(t *testing.T) {
		t.Run("ValidInputs", func(t *testing.T) {
			testSuite := []validTestCase{
				newValidTestCase("zero", "0", ":0\r\n"),
				newValidTestCase("positive", "42", ":42\r\n"),
				newValidTestCase("min_int64", "-9223372036854775808", ":-9223372036854775808\r\n"),
				newValidTestCase("max_int64", "9223372036854775807", ":9223372036854775807\r\n"),
			}
			for _, tc := range testSuite {
				t.Run(tc.name, func(t *testing.T) {
					var responseBuffer bytes.Buffer
					encoder := resp.NewEncoder(&responseBuffer)
					value, err := strconv.ParseInt(tc.input, 10, 64)
					require.NoError(t, err)
					err = encoder.WriteInteger(value)
					require.NoError(t, err)
					require.NoError(t, encoder.Flush())
					assert.Equal(t, []byte(tc.expected), responseBuffer.Bytes())
				})
			}
		})
		t.Run("InvalidInputs", func(t *testing.T) {
			testSuite := []invalidTestCase{
				newInvalidTestCase("closed_writer", "42", io.ErrClosedPipe),
			}
			for _, tc := range testSuite {
				t.Run(tc.name, func(t *testing.T) {
					encoder := resp.NewEncoder(closedWriter{})
					value, err := strconv.ParseInt(tc.input, 10, 64)
					require.NoError(t, err)
					err = encoder.WriteInteger(value)
					require.NoError(t, err)
					assert.ErrorIs(t, encoder.Flush(), tc.expectedErr)
				})
			}
		})
	})

	t.Run("WriteNullBulkString", func(t *testing.T) {
		t.Run("ValidInputs", func(t *testing.T) {
			testSuite := []validTestCase{
				newValidTestCase("write_null_bulk_string", "", "$-1\r\n"),
			}
			for _, tc := range testSuite {
				t.Run(tc.name, func(t *testing.T) {
					var responseBuffer bytes.Buffer
					encoder := resp.NewEncoder(&responseBuffer)
					err := encoder.WriteNullBulkString()
					require.NoError(t, err)
					require.NoError(t, encoder.Flush())
					assert.Equal(t, []byte(tc.expected), responseBuffer.Bytes())
				})
			}
		})
		t.Run("InvalidInputs", func(t *testing.T) {
			testSuite := []invalidTestCase{
				newInvalidTestCase("closed_writer", "", io.ErrClosedPipe),
			}
			for _, tc := range testSuite {
				t.Run(tc.name, func(t *testing.T) {
					encoder := resp.NewEncoder(closedWriter{})
					err := encoder.WriteNullBulkString()
					require.NoError(t, err)
					assert.ErrorIs(t, encoder.Flush(), tc.expectedErr)
				})
			}
		})
	})

	t.Run("WriteError", func(t *testing.T) {
		t.Run("ValidInputs", func(t *testing.T) {
			testSuite := []validTestCase{
				newValidTestCase("unknown_command", "unknown command", "-ERR unknown command\r\n"),
				newValidTestCase(
					"wrong_number_of_arguments",
					"wrong number of arguments for 'get' command",
					"-ERR wrong number of arguments for 'get' command\r\n",
				),
			}
			for _, tc := range testSuite {
				t.Run(tc.name, func(t *testing.T) {
					var responseBuffer bytes.Buffer
					encoder := resp.NewEncoder(&responseBuffer)
					err := encoder.WriteError(tc.input)
					require.NoError(t, err)
					require.NoError(t, encoder.Flush())
					assert.Equal(t, []byte(tc.expected), responseBuffer.Bytes())
				})
			}
		})
		t.Run("InvalidInputs", func(t *testing.T) {
			testSuite := []invalidTestCase{
				newInvalidTestCase("closed_writer", "unknown command", io.ErrClosedPipe),
			}
			for _, tc := range testSuite {
				t.Run(tc.name, func(t *testing.T) {
					encoder := resp.NewEncoder(closedWriter{})
					err := encoder.WriteError(tc.input)
					require.NoError(t, err)
					assert.ErrorIs(t, encoder.Flush(), tc.expectedErr)
				})
			}
		})
	})
}
