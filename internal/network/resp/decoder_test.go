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
	t.Run("SimpleString", func(t *testing.T) {

		newDecoderFunc := func(input string) *resp.Decoder {
			stringReader := strings.NewReader(input)
			return resp.NewDecoder(stringReader)
		}
		t.Run("ValidInputs", func(t *testing.T) {
			type testCase struct {
				name     string
				input    string
				expected resp.Args
			}
			newTestCase := func(name, input string, data []byte) testCase {
				return testCase{name: name, input: input, expected: resp.Args{Command: resp.NoCommand, Data: data}}

			}
			testSuite := []testCase{
				newTestCase("simple_string", "+OK\r\n", []byte("OK")),
				newTestCase("empty_string", "+\r\n", []byte{}),
			}
			for _, tc := range testSuite {
				t.Run(tc.name, func(t *testing.T) {
					decoder := newDecoderFunc(tc.input)

					args, err := decoder.Decode()
					require.NoError(t, err)
					assert.Equal(t, tc.expected.Data, args.Data)
					assert.Equal(t, tc.expected.Command, args.Command)
				})
			}
		})
		t.Run("InvalidInputs", func(t *testing.T) {
			type testCase struct {
				name        string
				input       string
				expectedErr error
			}
			newTestCase := func(name, input string, expectedErr error) testCase {
				return testCase{name: name, input: input, expectedErr: expectedErr}
			}
			testSuite := []testCase{
				newTestCase("no_first_type_byte", "OK\r\n", resp.ErrUnknownRespType),
				newTestCase("unexpected_eof", "+OK", io.ErrUnexpectedEOF),
				newTestCase("no_crlf_in_ending", "+OK\n", resp.ErrNoCRLFEnding),
				newTestCase("data_too_large", "+"+strings.Repeat("a", 5000)+"\r\n", resp.ErrDataTooLarge),
			}
			for _, tc := range testSuite {
				t.Run(tc.name, func(t *testing.T) {

					decoder := newDecoderFunc(tc.input)
					_, err := decoder.Decode()
					require.Error(t, err)
					assert.ErrorIs(t, err, tc.expectedErr)
				})
			}
		})
	})

}
