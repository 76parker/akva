package resp_test

import (
	"gokv/internal/resp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type decoderTestCase struct {
	Type   resp.Type
	Reader *strings.Reader
	Data   []byte
}

var testCases = []decoderTestCase{
	decoderTestCase{Type: resp.SimpleString, Reader: strings.NewReader("+OK\r\n"), Data: []byte("OK")},
	decoderTestCase{Type: resp.Error, Reader: strings.NewReader("-ERR failed\r\n"), Data: []byte("ERR failed")},
}

func TestDecoder(t *testing.T) {

	t.Run("valid_input_readers", func(t *testing.T) {
		for _, expected := range testCases {
			decoder := resp.NewDecoder(expected.Reader)
			value, err := decoder.Decode()
			require.NoError(t, err)
			assert.IsType(t, expected.Type, value.Type)
			assert.Equal(t, expected.Data, value.Data)
		}

	})

}
