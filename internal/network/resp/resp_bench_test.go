package resp_test

import (
	"akva/internal/network/resp"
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
