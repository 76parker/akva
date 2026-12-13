package storage

type Operation uint8

const (
	GET Operation = iota
	SET
	DELETE
	EXISTS
)
