package server

import (
	"akva/internal/network/resp"
	"akva/internal/storage"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"syscall"
)

type StorageHandler interface {
	StartHandleCommands(ctx context.Context, commands <-chan storage.Command)
}

type Server struct {
	storage   StorageHandler
	commandCh chan storage.Command
}

func New(handler StorageHandler) (*Server, error) {
	return &Server{
		storage:   handler,
		commandCh: make(chan storage.Command),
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

	go s.storage.StartHandleCommands(ctx, s.commandCh)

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
		if err := s.handleCommand(ctx, command, encoder); err != nil {
			return err
		}
	}
}

func (s *Server) handleCommand(ctx context.Context, args resp.Args, encoder *resp.Encoder) error {
	command := Command(string(args[0]))
	switch command {
	case PING:
		if len(args) > 1 {
			return encoder.WriteError(ErrWrongNumberArguments.Error())
		}
		return encoder.WriteSimpleString("PONG")
	case GET:
		result, err := s.handle(ctx, storage.GET, args)
		if err != nil {
			return encoder.WriteError(err.Error())
		}
		value, found := result.GetResult()
		if !found {
			return encoder.WriteNullBulkString()
		}
		return encoder.WriteBulkString(value)
	case SET:
		_, err := s.handle(ctx, storage.SET, args)
		if err != nil {
			return encoder.WriteError(err.Error())
		}
		return encoder.WriteSimpleString("OK")
	case DEL:
		result, err := s.handle(ctx, storage.DELETE, args)
		if err != nil {
			return encoder.WriteError(err.Error())
		}
		deletedKeys := result.DelResult()
		return encoder.WriteInteger(int64(deletedKeys))
	case EXISTS:
		result, err := s.handle(ctx, storage.EXISTS, args)
		if err != nil {
			return encoder.WriteError(err.Error())
		}
		existedKeys := result.ExistsResult()
		return encoder.WriteInteger(int64(existedKeys))
	default:
		return encoder.WriteError(ErrUnknownCommand.Error())
	}
}

func (s *Server) handle(ctx context.Context, operation storage.Operation, args [][]byte) (storage.Result, error) {
	resultCh := make(chan storage.Result)
	cmd := storage.NewCommand(operation, resultCh, args[1:])
	select {
	case <-ctx.Done():
		return storage.Result{}, ctx.Err()
	case s.commandCh <- cmd:
	}

	select {
	case <-ctx.Done():
		return storage.Result{}, ctx.Err()
	case result, ok := <-resultCh:
		if !ok {
			return storage.Result{}, nil
		}
		if err := result.Err(); err != nil {
			return storage.Result{}, err
		}
		return result, nil
	}
}
