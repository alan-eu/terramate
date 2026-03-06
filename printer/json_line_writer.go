// Copyright 2025 Terramate GmbH
// SPDX-License-Identifier: MPL-2.0

package printer

import (
	"bytes"
	"encoding/json"
	"io"
	"sync"
	"time"
)

// JSONLineWriter wraps each line written to it as a JSON object and writes
// to the underlying writer. It implements io.Writer and io.Closer.
type JSONLineWriter struct {
	out     io.Writer
	source  string
	stack   string
	command string

	mu      sync.Mutex
	pending []byte
}

type jsonOutputLine struct {
	Message string `json:"message"`
	Level   string `json:"level"`
	Source  string `json:"source"`
	Stack   string `json:"stack,omitempty"`
	Command string `json:"command,omitempty"`
	Time    int64  `json:"time"`
}

// NewJSONLineWriter creates a new JSONLineWriter.
// source is "stdout" or "stderr", stack is the stack path, command is the command string.
func NewJSONLineWriter(out io.Writer, source, stack, command string) *JSONLineWriter {
	return &JSONLineWriter{
		out:     out,
		source:  source,
		stack:   stack,
		command: command,
	}
}

// Write implements io.Writer. It buffers partial lines and emits complete
// lines as JSON objects.
func (w *JSONLineWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	total := len(p)
	w.pending = append(w.pending, p...)

	for {
		idx := bytes.IndexByte(w.pending, '\n')
		if idx < 0 {
			break
		}
		line := w.pending[:idx]
		w.pending = w.pending[idx+1:]
		if err := w.emitLine(string(dropCR(line))); err != nil {
			return total, err
		}
	}
	return total, nil
}

// Close flushes any remaining partial line as a JSON object.
func (w *JSONLineWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.pending) > 0 {
		err := w.emitLine(string(dropCR(w.pending)))
		w.pending = nil
		return err
	}
	return nil
}

func (w *JSONLineWriter) emitLine(msg string) error {
	m := jsonOutputLine{
		Message: msg,
		Level:   "output",
		Source:  w.source,
		Stack:   w.stack,
		Command: w.command,
		Time:    time.Now().Unix(),
	}
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	_, err = w.out.Write(data)
	return err
}

func dropCR(data []byte) []byte {
	if len(data) > 0 && data[len(data)-1] == '\r' {
		return data[:len(data)-1]
	}
	return data
}
