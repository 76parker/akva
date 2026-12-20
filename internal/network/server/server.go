package server

import (
	"akva/internal/network/resp"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"syscall"
)

type Storage interface {
	Get(key []byte) ([]byte, bool)
	Set(key, value []byte)
	Delete(keys ...[]byte) int
	Exists(keys ...[]byte) int
}

type Server struct {
	storage Storage
}

// flushReader sends completed replies before a read can wait for more input.
type flushReader struct {
	conn    net.Conn
	encoder *resp.Encoder
}

func (r *flushReader) Read(p []byte) (int, error) {
	if err := r.encoder.Flush(); err != nil {
		return 0, err
	}
	return r.conn.Read(p)
}

func New(handler Storage) (*Server, error) {
	return &Server{
		storage: handler,
	}, nil
}

func (s *Server) StartListening(ctx context.Context, address string) error {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	closeListener := func() {
		_ = listener.Close()
	}
	defer closeListener()

	stop := context.AfterFunc(ctx, closeListener)
	defer stop()
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		conn, err := listener.Accept()
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return err
		}
		go func() {
			err := s.serveTcpConnection(ctx, conn)
			if err != nil &&
				!errors.Is(err, io.EOF) &&
				!errors.Is(err, syscall.ECONNRESET) &&
				!errors.Is(err, net.ErrClosed) {
				fmt.Printf("serveTcpConnection error: %v\n", err)
			}
		}()
	}
}

func (s *Server) serveTcpConnection(ctx context.Context, conn net.Conn) error {
	closeConn := func() {
		_ = conn.Close()
	}
	defer closeConn()

	stop := context.AfterFunc(ctx, closeConn)
	defer stop()

	encoder := resp.NewEncoder(conn)
	decoder := resp.NewDecoder(&flushReader{conn: conn, encoder: encoder})

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		command, err := decoder.Decode()
		if err == nil && len(command) == 0 {
			err = resp.ErrInvalidLength
		}
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return errors.Join(err, encoder.Flush())
		}
		if err := s.handleCommand(command, encoder); err != nil {
			return err
		}
	}
}

func (s *Server) handleCommand(args resp.Args, encoder *resp.Encoder) error {
	command := resp.Command(string(args[0]))
	switch command {
	case resp.PING:
		if len(args) > 1 {
			return encoder.WriteError(ErrWrongNumberArguments.Error())
		}
		return encoder.WriteSimpleString("PONG")
	case resp.GET:
		if len(args) != 2 {
			return encoder.WriteError(ErrWrongNumberArguments.Error())
		}
		value, found := s.storage.Get(args[1])
		if !found {
			return encoder.WriteNullBulkString()
		}
		return encoder.WriteBulkString(value)
	case resp.SET:
		if len(args) != 3 {
			return encoder.WriteError(ErrWrongNumberArguments.Error())
		}
		s.storage.Set(args[1], args[2])
		return encoder.WriteSimpleString("OK")
	case resp.DEL:
		if len(args) < 2 {
			return encoder.WriteError(ErrWrongNumberArguments.Error())
		}
		deletedKeys := s.storage.Delete(args[1:]...)
		return encoder.WriteInteger(int64(deletedKeys))
	case resp.EXISTS:
		if len(args) < 2 {
			return encoder.WriteError(ErrWrongNumberArguments.Error())
		}
		existedKeys := s.storage.Exists(args[1:]...)
		return encoder.WriteInteger(int64(existedKeys))
	default:
		return encoder.WriteError(ErrUnknownCommand.Error())
	}
}
