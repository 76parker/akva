package resp_test

import (
	"gokv/internal/resp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type decoderTestSuite struct {
	Type  resp.Type
	Input string
	Data  []byte
}

var testSuite = []decoderTestSuite{
	decoderTestSuite{Type: resp.SimpleString, Input: "+OK\r\n", Data: []byte("OK")},
	decoderTestSuite{Type: resp.Error, Input: "-ERR failed\r\n", Data: []byte("ERR failed")},
}

func TestDecoder(t *testing.T) {

	t.Run("valid_input_readers", func(t *testing.T) {
		for _, expected := range testSuite {
			reader := strings.NewReader(expected.Input)
			decoder := resp.NewDecoder(reader)
			value, err := decoder.Decode()
			require.NoError(t, err)
			assert.Equal(t, expected.Type, value.Type)
			assert.Equal(t, expected.Data, value.Data)
		}
	})

}
