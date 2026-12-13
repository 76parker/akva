package server

type Command string

const (
	GET    Command = "GET"
	SET    Command = "SET"
	DEL    Command = "DEL"
	EXISTS Command = "EXISTS"
	PING   Command = "PING"
)
