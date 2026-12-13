package storage

import "errors"

var (
	ErrUnknownStorageOperation = errors.New("unknown storage operation")
	ErrWrongNumberArguments    = errors.New("wrong number of arguments")
)
