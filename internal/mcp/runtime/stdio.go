// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"sync"
)

// ServeStdio обслуживает newline-delimited JSON-RPC на stdin/stdout.
// Requests обрабатываются параллельно, чтобы notifications/cancelled могли
// отменять in-flight вызовы по спецификации 2026-07-28.
func (s *Engine) ServeStdio(ctx context.Context, stdin io.Reader, stdout io.Writer) (err error) {

	reader := bufio.NewReader(stdin)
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
	var workers sync.WaitGroup
	defer workers.Wait()
	for {
		select {
		case <-ctx.Done():
			err = ctx.Err()
			return
		default:
		}
		var line []byte
		var readErr error
		if line, readErr = reader.ReadBytes('\n'); len(line) > 0 {
			payload := trimNewline(line)
			if len(payload) > 0 {
				var msg Message
				var decodeErr error
				if msg, decodeErr = DecodeMessage(payload); decodeErr != nil {
					_ = write(NewErrorMessage(nil, ErrorInvalidRequest, decodeErr.Error(), nil))
				} else if msg.IsNotification() {
					_ = s.Handle(ctx, msg, &stdioEmitter{write: write, id: msg.ID})
				} else {
					workers.Add(1)
					go func(msg Message) {
						defer workers.Done()
						emitter := &stdioEmitter{write: write, id: msg.ID}
						if handleErr := s.Handle(ctx, msg, emitter); handleErr != nil {
							if protocol, ok := AsProtocolError(handleErr); ok {
								_ = write(NewErrorMessage(msg.ID, protocol.Code, protocol.Message, protocol.Data))
							} else {
								_ = write(NewErrorMessage(msg.ID, ErrorInternal, handleErr.Error(), nil))
							}
						}
					}(msg)
				}
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				return nil
			}
			err = readErr
			return
		}
	}
}

type stdioEmitter struct {
	write  func(Message) error
	id     json.RawMessage
	result bool
}

func (e *stdioEmitter) Notify(msg Message) (err error) {

	return e.write(msg)
}

func (e *stdioEmitter) Result(msg Message) (err error) {

	e.result = true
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
