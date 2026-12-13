package storage

import "context"

type Result struct {
	value        []byte
	found        bool
	deletedKeys  int
	existingKeys int
	err          error
}

type Command struct {
	operation Operation
	args      [][]byte
	resultCh  chan<- Result
}

func NewCommand(op Operation, resultCh chan<- Result, args [][]byte) Command {
	return Command{operation: op, args: args, resultCh: resultCh}
}

func newGetResult(value []byte, found bool) Result {
	return Result{
		value: value,
		found: found,
	}
}

func newDelResult(deletedKeys int) Result {
	return Result{
		deletedKeys: deletedKeys,
	}
}

func newExistsResult(existingKeys int) Result {
	return Result{existingKeys: existingKeys}
}

func newErrorResult(e error) Result {
	return Result{err: e}
}

func (r Result) GetResult() ([]byte, bool) {
	return r.value, r.found
}

func (r Result) DelResult() int {
	return r.deletedKeys
}

func (r Result) ExistsResult() int {
	return r.existingKeys
}

func (r Result) Err() error {
	return r.err
}

func (s *Storage) StartHandleCommands(ctx context.Context, commands <-chan Command) {
	for {
		var cmd Command

		select {
		case <-ctx.Done():
			return

		case received, ok := <-commands:
			if !ok {
				return
			}
			cmd = received
		}
		result := s.execute(cmd)

		select {
		case <-ctx.Done():
			return
		case cmd.resultCh <- result:
		}
	}
}

func (s *Storage) execute(cmd Command) Result {
	switch cmd.operation {
	case GET:
		return s.executeGet(cmd.args)
	case SET:
		return s.executeSet(cmd.args)
	case DELETE:
		return s.executeDel(cmd.args)
	case EXISTS:
		return s.executeExists(cmd.args)
	default:
		return newErrorResult(ErrUnknownStorageOperation)
	}
}

func (s *Storage) executeGet(args [][]byte) Result {
	if len(args) != 1 {
		return newErrorResult(ErrWrongNumberArguments)
	}

	value, found := s.Get(args[0])
	return newGetResult(value, found)
}

func (s *Storage) executeSet(args [][]byte) Result {
	if len(args) != 2 {
		return newErrorResult(ErrWrongNumberArguments)
	}

	s.Set(args[0], args[1])
	return Result{}
}

func (s *Storage) executeDel(args [][]byte) Result {
	if len(args) == 0 {
		return newErrorResult(ErrWrongNumberArguments)
	}

	return newDelResult(s.Delete(args...))
}

func (s *Storage) executeExists(args [][]byte) Result {
	if len(args) == 0 {
		return newErrorResult(ErrWrongNumberArguments)
	}

	return newExistsResult(s.Exists(args...))
}
