package resp_test

import (
	"akva/internal/network/resp"
	"bytes"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type closedWriter struct{}

func (closedWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}
func TestEncoder(t *testing.T) {
	t.Parallel()
	type validTestCase struct {
		name     string
		input    string
		expected string
	}
	newValidTestCase := func(name, input, expected string) validTestCase {
		return validTestCase{name: name, input: input, expected: expected}
	}
	t.Run("ValidInputs", func(t *testing.T) {
		testSuite := []validTestCase{
			newValidTestCase("simple_value", "val", "$3\r\nval\r\n"),
			newValidTestCase("value_with_spaces", "val val", "$7\r\nval val\r\n"),
			newValidTestCase("empty_value", "", "$0\r\n\r\n"),
			newValidTestCase("utf8_value", "я", "$2\r\nя\r\n"),
		}

		for _, tc := range testSuite {
			t.Run(tc.name, func(t *testing.T) {
				var responseBuffer bytes.Buffer
				encoder := resp.NewEncoder(&responseBuffer)

				err := encoder.WriteBulkString([]byte(tc.input))
				require.NoError(t, err)
				assert.Equal(t, []byte(tc.expected), responseBuffer.Bytes())
			})
		}

		t.Run("write_null_bulk_string", func(t *testing.T) {
			var responseBuffer bytes.Buffer
			encoder := resp.NewEncoder(&responseBuffer)

			err := encoder.WriteNullBulkString()
			require.NoError(t, err)
			expected := []byte("$-1\r\n")
			assert.Equal(t, expected, responseBuffer.Bytes())
		})

	})
	t.Run("InvalidInputs", func(t *testing.T) {
		t.Run("closed_tcp_connection_by_client", func(t *testing.T) {
			encoder := resp.NewEncoder(closedWriter{})

			writeBulkStringErr := encoder.WriteBulkString([]byte("val"))
			assert.ErrorIs(t, writeBulkStringErr, io.ErrClosedPipe)

			writeNullBulkStringErr := encoder.WriteNullBulkString()
			assert.ErrorIs(t, writeNullBulkStringErr, io.ErrClosedPipe)
		})
	})
}
