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

var errStdioLineLong = errors.New("line exceeds 1 MiB")

func (s *Engine) ServeStdio(ctx context.Context, stdin io.Reader, stdout io.Writer) (err error) {

	scope := newConnScope()
	ctx = WithConnScope(ctx, scope)
	reader := bufio.NewReaderSize(stdin, 64*1024)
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
		for {
			var line []byte
			var readErr error
			if line, readErr = readStdioLine(reader); readErr != nil {
				if errors.Is(readErr, errStdioLineLong) {
					select {
					case <-ctx.Done():
						scanDone <- nil
						return
					default:
					}
					_ = write(NewErrorMessage(nil, ErrorInvalidRequest, readErr.Error(), nil))
					continue
				}
				if errors.Is(readErr, io.EOF) {
					scanDone <- nil
					return
				}
				scanDone <- readErr
				return
			}
			select {
			case <-ctx.Done():
				scanDone <- nil
				return
			default:
			}
			if len(line) == 0 {
				continue
			}
			var msgs []Message
			var decodeErr error
			if msgs, _, decodeErr = DecodeMessages(line); decodeErr != nil {
				_ = write(NewErrorMessage(nil, ErrorInvalidRequest, decodeErr.Error(), nil))
				continue
			}
			for _, msg := range msgs {
				if msg.IsNotification() {
					_ = s.Handle(ctx, msg, discardEmitter{})
					continue
				}
				select {
				case inbox <- msg:
				case <-ctx.Done():
					scanDone <- nil
					return
				}
			}
		}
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
			err = scanErr
			return
		}
	}
}

func readStdioLine(reader *bufio.Reader) (line []byte, err error) {

	var chunk []byte
	for {
		if chunk, err = reader.ReadSlice('\n'); err == nil {
			return trimNewline(append(line, chunk...)), nil
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			line = append(line, chunk...)
			if len(line) > maxStdioLine {
				if drainErr := drainStdioLine(reader); drainErr != nil {
					return nil, drainErr
				}
				return nil, errStdioLineLong
			}
			continue
		}
		if errors.Is(err, io.EOF) {
			if len(chunk) > 0 {
				return trimNewline(append(line, chunk...)), nil
			}
			if len(line) > 0 {
				return trimNewline(line), nil
			}
			return nil, io.EOF
		}
		return nil, err
	}
}

func drainStdioLine(reader *bufio.Reader) (err error) {

	for {
		if _, err = reader.ReadSlice('\n'); err == nil {
			return nil
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		return nil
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
