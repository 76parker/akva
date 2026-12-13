package resp

type CommandType string

var (
	GET    CommandType = "GET"
	SET    CommandType = "SET"
	PING   CommandType = "PING"
	DEL    CommandType = "DEL"
	EXISTS CommandType = "EXISTS"
)
