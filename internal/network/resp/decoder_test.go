package resp_test

import (
	"akva/internal/network/resp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type validTestCase struct {
	name     string
	input    string
	expected resp.Request
}

var newValidTestCase = func(name, input string, expected [][]byte) validTestCase {
	return validTestCase{name: name, input: input, expected: expected}
}

type invalidTestCase struct {
	name        string
	input       string
	expectedErr error
}

var newInvalidTestCase = func(name, input string, expectedErr error) invalidTestCase {
	return invalidTestCase{name: name, input: input, expectedErr: expectedErr}
}

var newDecoder = func(input string) *resp.Decoder {
	stringReader := strings.NewReader(input)
	return resp.NewDecoder(stringReader)
}

var expected = func(command string) [][]byte {
	var exp [][]byte
	for cmd := range strings.FieldsSeq(command) {
		exp = append(exp, []byte(cmd))
	}
	return exp
}

func TestDecoder(t *testing.T) {
	t.Parallel()
	t.Run("ValidInputs", func(t *testing.T) {
		testSuite := []validTestCase{
			newValidTestCase(
				"simple_set_command",
				"*3\r\n$3\r\nSET\r\n$6\r\nuser:1\r\n$4\r\nIvan\r\n",
				expected("SET user:1 Ivan")),
			newValidTestCase(
				"simple_get_command",
				"*2\r\n$3\r\nGET\r\n$10\r\nusername:1\r\n",
				expected("GET username:1"),
			),
			newValidTestCase(
				"multiple_commands",
				"*5\r\n$3\r\nGET\r\n$5\r\nkey:1\r\n$3\r\nSET\r\n$5\r\nkey:2\r\n$5\r\nhello\r\n",
				expected("GET key:1 SET key:2 hello"),
			),
		}
		for _, tc := range testSuite {
			t.Run(tc.name, func(t *testing.T) {
				decoder := newDecoder(tc.input)
				req, err := decoder.Decode()
				require.NoError(t, err)
				assert.Equal(t, tc.expected, req)
			})
		}
	})
	t.Run("InvalidInputs", func(t *testing.T) {
		testSuite := []invalidTestCase{
			newInvalidTestCase(
				"invalid_array_header_type",
				"&3\r\n$3\r\nGET\r\n$3\r\nkey\r\n",
				resp.ErrArrayElementIsNotBulkString),
			newInvalidTestCase(
				"array_with_zero_length",
				"*0\r\n$3\r\nGET\n\n$3\r\nkey\r\n",
				resp.ErrInvalidLength,
			),
		}
		for _, tc := range testSuite {
			t.Run(tc.name, func(t *testing.T) {
				decoder := newDecoder(tc.input)
				_, err := decoder.Decode()
				assert.Error(t, err)
			})
		}
	})
}
