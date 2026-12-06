package resp

type Type byte

const (
	SimpleString Type = '+'
	Error        Type = '-'
	Integer      Type = ':'
	BulkString   Type = '$'
	Array        Type = '*'
)

type Value struct {
	Type    Type
	Data    []byte
	Integer int64
	Array   []Value
	Null    bool
}
