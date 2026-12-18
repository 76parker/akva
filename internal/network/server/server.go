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

	decoder := resp.NewDecoder(conn)
	encoder := resp.NewEncoder(conn)

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		command, err := decoder.Decode()
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return err
		}
		if err := s.handleCommand(command, encoder); err != nil {
			return err
		}
	}
}

func (s *Server) handleCommand(args resp.Args, encoder *resp.Encoder) error {
	command := Command(string(args[0]))
	switch command {
	case PING:
		if len(args) > 1 {
			return encoder.WriteError(ErrWrongNumberArguments.Error())
		}
		return encoder.WriteSimpleString("PONG")
	case GET:
		if len(args) != 2 {
			return encoder.WriteError(ErrWrongNumberArguments.Error())
		}
		value, found := s.storage.Get(args[1])
		if !found {
			return encoder.WriteNullBulkString()
		}
		return encoder.WriteBulkString(value)
	case SET:
		if len(args) != 3 {
			return encoder.WriteError(ErrWrongNumberArguments.Error())
		}
		s.storage.Set(args[1], args[2])
		return encoder.WriteSimpleString("OK")
	case DEL:
		if len(args) < 2 {
			return encoder.WriteError(ErrWrongNumberArguments.Error())
		}
		deletedKeys := s.storage.Delete(args[1:]...)
		return encoder.WriteInteger(int64(deletedKeys))
	case EXISTS:
		if len(args) < 2 {
			return encoder.WriteError(ErrWrongNumberArguments.Error())
		}
		existedKeys := s.storage.Exists(args[1:]...)
		return encoder.WriteInteger(int64(existedKeys))
	default:
		return encoder.WriteError(ErrUnknownCommand.Error())
	}
}
