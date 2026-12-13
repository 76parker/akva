package server

import (
	"akva/internal/network/resp"
	"net"
)

type Storage interface {
	Set(key, value []byte) error
	Get(key []byte) (value []byte, found bool)
	Delete(keys ...[]byte) (deletedKeys int)
	Exists(keys ...[]byte) (existingKeys int)
}

type Server struct {
	storage  Storage
	listener net.Listener
}

func New(address string, storage Storage) (*Server, error) {

	listener, err := net.Listen("tcp", address)
	if err != nil {
		return nil, err
	}

	return &Server{
		listener: listener,
		storage:  storage,
	}, nil

}

func (s *Server) StartServing() error {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return err
		}
		s.serveTcpConnection(conn)
	}
}

func (s *Server) serveTcpConnection(conn net.Conn) {
	defer func() {
		_ = conn.Close()
	}()

	decoder := resp.NewDecoder(conn)
	encoder := resp.NewEncoder(conn)

	for {
		command, err := decoder.Decode()
		if err != nil {
			return
		}
		if err := s.handleCommand(command, encoder); err != nil {
			return
		}
	}
}

func (s *Server) handleCommand(cmd resp.Command, encoder *resp.Encoder) error {
	switch cmd.CommandType {
	case resp.PING:
		return s.handlePingCommand(cmd.Args, encoder)
	case resp.GET:
		return s.handleGetCommand(cmd.Args, encoder)
	case resp.SET:
		return s.handleSetCommand(cmd.Args, encoder)
	case resp.DEL:
		return s.handleDeleteCommand(cmd.Args, encoder)
	case resp.EXISTS:
		return s.handleExistsCommand(cmd.Args, encoder)
	default:
		return encoder.WriteError("unknown command")
	}
}

func (s *Server) Close() error {
	return s.listener.Close()
}
