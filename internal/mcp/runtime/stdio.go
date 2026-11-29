// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"sync"
)

const maxStdioLine = 1 << 20

func (s *Engine) ServeStdio(ctx context.Context, stdin io.Reader, stdout io.Writer) (err error) {

	scope := newConnScope()
	ctx = WithConnScope(ctx, scope)
	scanner := bufio.NewScanner(stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), maxStdioLine)
	var writeMu sync.Mutex
	write := func(msg Message) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		data, encodeErr := EncodeMessage(msg)
		if encodeErr != nil {
			return encodeErr
		}
		if _, encodeErr = stdout.Write(append(data, '\n')); encodeErr != nil {
			return encodeErr
		}
		return nil
	}

	inbox := make(chan Message, 32)
	scanDone := make(chan error, 1)
	go func() {
		for scanner.Scan() {
			select {
			case <-ctx.Done():
				scanDone <- nil
				return
			default:
			}
			payload := trimNewline(scanner.Bytes())
			if len(payload) == 0 {
				continue
			}
			var msg Message
			var decodeErr error
			if msg, decodeErr = DecodeMessage(payload); decodeErr != nil {
				_ = write(NewErrorMessage(nil, ErrorInvalidRequest, decodeErr.Error(), nil))
			} else if msg.IsNotification() {
				_ = s.Handle(ctx, msg, discardEmitter{})
			} else {
				select {
				case inbox <- msg:
				case <-ctx.Done():
					scanDone <- nil
					return
				}
			}
		}
		scanDone <- scanner.Err()
	}()
	var workers sync.WaitGroup
	defer workers.Wait()
	spawn := func(msg Message) {
		workers.Add(1)
		go func(msg Message) {
			defer workers.Done()
			emitter := &stdioEmitter{write: write}
			if handleErr := s.Handle(ctx, msg, emitter); handleErr != nil {
				if protocol, ok := AsProtocolError(handleErr); ok {
					_ = write(NewErrorMessage(msg.ID, protocol.Code, protocol.Message, protocol.Data))
				} else {
					_ = write(NewErrorMessage(msg.ID, ErrorInternal, handleErr.Error(), nil))
				}
			}
		}(msg)
	}
	for {
		select {
		case <-ctx.Done():
			err = ctx.Err()
			return
		case msg := <-inbox:
			spawn(msg)
		case scanErr := <-scanDone:

			for {
				select {
				case msg := <-inbox:
					spawn(msg)
					continue
				default:
				}
				break
			}
			if scanErr == nil {
				return nil
			}
			if errors.Is(scanErr, bufio.ErrTooLong) {

				_ = write(NewErrorMessage(nil, ErrorInvalidRequest, "line exceeds 1 MiB", nil))
			}
			err = scanErr
			return
		}
	}
}

func newConnScope() (scope string) {

	raw := make([]byte, 8)
	if _, randErr := rand.Read(raw); randErr != nil {
		return "stdio"
	}
	return hex.EncodeToString(raw)
}

type stdioEmitter struct {
	write func(Message) error
}

func (e *stdioEmitter) Notify(msg Message) (err error) {

	return e.write(msg)
}

func (e *stdioEmitter) Result(msg Message) (err error) {

	return e.write(msg)
}

func (e *stdioEmitter) Close() (err error) {

	return nil
}

func trimNewline(line []byte) (out []byte) {

	for len(line) > 0 && (line[len(line)-1] == '\n' || line[len(line)-1] == '\r') {
		line = line[:len(line)-1]
	}
	return line
}
