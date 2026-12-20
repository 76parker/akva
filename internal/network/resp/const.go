package resp

var (
	crlfBytes = []byte{'\r', '\n'}
)

const (
	crlfSize = 2

	maxArrayElements = 1024

	maxKeySize     = 256 + crlfSize
	maxCommandSize = 22 + crlfSize
	maxValueSize   = 2048 + crlfSize

	defaultResponseSize = 16 * 1024
)
