package resp

type Command uint8

const (
	NoCommand Command = iota
	Set
	Get
	Delete
	WriteError
)
