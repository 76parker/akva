package resp_test

import (
	"akva/internal/network/resp"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDecoder(t *testing.T) {

	t.Parallel()

	var newDecoder = func(input string) *resp.Decoder {
		stringReader := strings.NewReader(input)
		return resp.NewDecoder(stringReader)
	}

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

	var expected = func(command string) [][]byte {
		var exp [][]byte
		for cmd := range strings.FieldsSeq(command) {
			exp = append(exp, []byte(cmd))
		}
		return exp
	}
	t.Run("ValidInputs", func(t *testing.T) {
		testSuite := []validTestCase{
			newValidTestCase("null_array", "*-1\r\n", nil),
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
			newValidTestCase(
				"empty_bulk_string_in_get_command",
				"*2\r\n$3\r\nGET\r\n$0\r\n\r\n",
				resp.Request{[]byte("GET"), []byte("")},
			),
			newValidTestCase(
				"empty_bulk_string_in_set_command",
				"*3\r\n$3\r\nSET\r\n$0\r\n\r\n$0\r\n\r\n",
				resp.Request{[]byte("SET"), []byte(""), []byte("")},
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
				"invalid_array_header",
				"&3\r\n$3\r\nGET\r\n$3\r\nkey\r\n",
				resp.ErrInputIsNotArray),
			newInvalidTestCase(
				"array_with_zero_length",
				"*0\r\n$3\r\nGET\n\n$3\r\nkey\r\n",
				resp.ErrInvalidLength,
			),
			newInvalidTestCase(
				"array_is_too_large",
				"*99999999\r\n$3\r\nGET\r\n$3\r\nkey\r\n",
				resp.ErrInvalidLength,
			),
			newInvalidTestCase(
				"bulk_string_in_array_is_too_large",
				"*2\r\n$3\r\nGET\r\n$9999999999\r\nkey\r\n",
				resp.ErrBulkStringLengthIsTooLarge,
			),
			newInvalidTestCase(
				"invalid_bulk_string_header",
				"*2\r\n$3\r\nGET\r\n&3\r\nkey\r\n",
				resp.ErrInvalidBulkStringHeader,
			),
			newInvalidTestCase(
				"invalid_length_string",
				"*2f9\r\n$3\r\nGET\r\n&3\r\nkey\r\n",
				resp.ErrInvalidLength,
			),
			newInvalidTestCase(
				"empty_length_string",
				"*2\r\n$\r\nGET\r\n&3\r\nkey\r\n",
				resp.ErrInvalidLength,
			),
			newInvalidTestCase(
				"many_numbers_in_length",
				"*2\r\n$100000000000\r\nGET\r\n$3\r\nkey\r\n",
				resp.ErrInvalidLength,
			),
			newInvalidTestCase(
				"empty_input",
				"",
				io.EOF,
			),
			newInvalidTestCase(
				"no_crlf",
				"*2\r\n$3GET\r\n&3\r\nkey\r\n",
				resp.ErrInvalidLength,
			),
			newInvalidTestCase(
				"partial_body",
				"*1\r\n$3\r\nGE\r\n",
				io.ErrUnexpectedEOF,
			),
			newInvalidTestCase(
				"body_length_not_match_with_length_header",
				"*1\r\n$2\r\nGET\r\n",
				resp.ErrNoCRLF,
			),
		}
		for _, tc := range testSuite {
			t.Run(tc.name, func(t *testing.T) {
				decoder := newDecoder(tc.input)
				_, err := decoder.Decode()
				assert.ErrorIs(t, err, tc.expectedErr)
			})
		}
	})
}
