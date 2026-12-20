package resp

type decoderBuffer struct {
	commandBuf [maxCommandSize]byte
	keyBuf     [maxKeySize]byte
}

func (b *decoderBuffer) new(cmd Command, argIndex, size int) ([]byte, error) {
	argIsCommand := argIndex == 0
	argIsKey := argIndex == 1
	commandIsGet := cmd == GET

	if argIsCommand {
		if size > maxCommandSize {
			return nil, ErrCommandSizeTooLarge
		}
		return b.commandBuf[:size], nil
	}
	if argIsKey {
		if size > maxKeySize {
			return nil, ErrKeySizeTooLarge
		}
		if commandIsGet {
			return b.keyBuf[:size], nil
		}
	}
	if size > maxValueSize {
		return nil, ErrBulkStringSizeIsTooLarge
	}
	return make([]byte, size), nil
}

type encoderBuffer struct {
	buf          [defaultResponseSize]byte
	writtenBytes int
	headerBuf    [32]byte
}
