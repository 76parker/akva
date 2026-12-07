package resp_test

import (
	"akva/internal/resp"
	"strings"
	"testing"
)

func BenchmarkDecode(b *testing.B) {
	type testCase struct {
		name  string
		input string
	}

	benchSuite := []testCase{
		{name: "SimpleString", input: "+OK\r\n"},
		{name: "Integer", input: ":42\r\n"},
		{name: "BulkString", input: "$5\r\nhello\r\n"},
		{name: "Error", input: "-ERR unknown command\r\n"},
	}

	for _, tc := range benchSuite {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				decoder := resp.NewDecoder(strings.NewReader(tc.input))
				if _, err := decoder.Decode(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
