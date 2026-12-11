package resp

import "io"

type Encoder struct {
	responseWriter io.Writer
}

func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{
		responseWriter: w,
	}
}
