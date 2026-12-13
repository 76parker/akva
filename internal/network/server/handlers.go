package server

import "akva/internal/network/resp"

func (s *Server) handlePingCommand(args [][]byte, encoder *resp.Encoder) error {
	if len(args) > 1 {
		return encoder.WriteError("wrong number of arguments for PING command")
	}
	return encoder.WriteSimpleString("PONG")
}

func (s *Server) handleGetCommand(args [][]byte, encoder *resp.Encoder) error {
	if len(args) != 1 {
		return encoder.WriteError("wrong number of arguments for GET command")
	}
	value, found := s.storage.Get(args[0])
	if !found {
		return encoder.WriteNullBulkString()
	}
	return encoder.WriteBulkString(value)
}

func (s *Server) handleSetCommand(args [][]byte, encoder *resp.Encoder) error {
	if len(args) != 2 {
		return encoder.WriteError("wrong enough argument for SET command")
	}
	return s.storage.Set(args[0], args[1])
}

func (s *Server) handleDeleteCommand(keys [][]byte, encoder *resp.Encoder) error {
	if len(keys) == 0 {
		return encoder.WriteError("wrong enough argument for DEL command")
	}
	deletedKeys := s.storage.Delete(keys...)
	return encoder.WriteInteger(int64(deletedKeys))
}

func (s *Server) handleExistsCommand(keys [][]byte, encoder *resp.Encoder) error {
	if len(keys) == 0 {
		return encoder.WriteError("wrong enough argument for EXISTS command")
	}
	existedKeys := s.storage.Exists(keys...)
	return encoder.WriteInteger(int64(existedKeys))
}
