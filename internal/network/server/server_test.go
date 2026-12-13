package server

import (
	"akva/internal/network/storage"
	"io"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommands(t *testing.T) {
	type testCase struct {
		name     string
		input    string
		expected string
	}
	newTestCase := func(name, input, expected string) testCase {
		return testCase{name: name, input: input, expected: expected}
	}

	testSuite := []testCase{
		newTestCase("ping", "*1\r\n$4\r\nPING\r\n", "+PONG\r\n"),
		newTestCase(
			"ping_wrong_arguments",
			"*3\r\n$4\r\nPING\r\n$1\r\na\r\n$1\r\nb\r\n",
			"-ERR wrong number of arguments\r\n",
		),
		newTestCase("get_missing", "*2\r\n$3\r\nGET\r\n$5\r\nkey:1\r\n", "$-1\r\n"),
		newTestCase("set_then_get", "*3\r\n$3\r\nSET\r\n$5\r\nkey:1\r\n$5\r\nval:1\r\n"+
			"*2\r\n$3\r\nGET\r\n$5\r\nkey:1\r\n", "+OK\r\n$5\r\nval:1\r\n"),
		newTestCase(
			"set_empty_value",
			"*3\r\n$3\r\nSET\r\n$5\r\nkey:1\r\n$0\r\n\r\n"+"*2\r\n$3\r\nGET\r\n$5\r\nkey:1\r\n",
			"+OK\r\n$0\r\n\r\n",
		),
		newTestCase(
			"get_wrong_arguments",
			"*1\r\n$3\r\nGET\r\n"+"*1\r\n$4\r\nPING\r\n",
			"-ERR wrong number of arguments\r\n+PONG\r\n",
		),
		newTestCase(
			"set_wrong_arguments",
			"*2\r\n$3\r\nSET\r\n$5\r\nkey:1\r\n"+"*1\r\n$4\r\nPING\r\n",
			"-ERR wrong number of arguments\r\n+PONG\r\n",
		),
		newTestCase(
			"delete_multiple",
			"*3\r\n$3\r\nSET\r\n$5\r\nkey:1\r\n$5\r\nval:1\r\n"+
				"*3\r\n$3\r\nSET\r\n$5\r\nkey:2\r\n$1\r\nx\r\n"+
				"*4\r\n$3\r\nDEL\r\n$5\r\nkey:1\r\n$5\r\nkey:2\r\n$5\r\nkey:3\r\n"+
				"*2\r\n$3\r\nGET\r\n$5\r\nkey:1\r\n",
			"+OK\r\n+OK\r\n:2\r\n$-1\r\n",
		),
		newTestCase("delete_missing", "*2\r\n$3\r\nDEL\r\n$5\r\nkey:1\r\n", ":0\r\n"),
		newTestCase("delete_wrong_arguments", "*1\r\n$3\r\nDEL\r\n", "-ERR wrong number of arguments\r\n"),
		newTestCase(
			"exists_multiple",
			"*3\r\n$3\r\nSET\r\n$5\r\nkey:1\r\n$5\r\nval:1\r\n"+
				"*3\r\n$6\r\nEXISTS\r\n$5\r\nkey:1\r\n$5\r\nkey:2\r\n",
			"+OK\r\n:1\r\n",
		),
		newTestCase("exists_missing", "*2\r\n$6\r\nEXISTS\r\n$5\r\nkey:1\r\n", ":0\r\n"),
		newTestCase("exists_wrong_arguments", "*1\r\n$6\r\nEXISTS\r\n", "-ERR wrong number of arguments\r\n"),
		newTestCase(
			"unknown_then_ping",
			"*2\r\n$7\r\nUNKNOWN\r\n$3\r\nkey\r\n"+"*1\r\n$4\r\nPING\r\n",
			"-ERR unknown command\r\n+PONG\r\n",
		),
	}

	for _, tc := range testSuite {
		t.Run(tc.name, func(t *testing.T) {
			owner := storage.New()
			commands := make(chan storage.Command)
			ownerDone := make(chan struct{})
			go func() {
				defer close(ownerDone)
				owner.StartHandleCommands(t.Context(), commands)
			}()

			server, err := New(owner)
			require.NoError(t, err)
			server.commandCh = commands
			serverConn, clientConn := net.Pipe()
			serverDone := make(chan struct{})
			go func() {
				defer close(serverDone)
				_ = server.serveTcpConnection(t.Context(), serverConn)
			}()
			t.Cleanup(func() {
				_ = clientConn.Close()
				select {
				case <-serverDone:
					close(commands)
					select {
					case <-ownerDone:
					case <-time.After(time.Second):
						t.Error("storage owner did not stop")
					}
				case <-time.After(time.Second):
					t.Error("connection handler did not stop")
				}
			})

			require.NoError(t, clientConn.SetDeadline(time.Now().Add(2*time.Second)))
			writeDone := make(chan error, 1)
			go func() {
				_, err := io.WriteString(clientConn, tc.input)
				writeDone <- err
			}()
			actual := make([]byte, len(tc.expected))
			_, err = io.ReadFull(clientConn, actual)
			require.NoError(t, err)
			require.NoError(t, <-writeDone)
			assert.Equal(t, tc.expected, string(actual))
		})
	}
}
