package server

import "errors"

var (
	ErrWrongNumberArguments = errors.New("wrong number of arguments")
	ErrUnknownCommand       = errors.New("unknown command")
)
