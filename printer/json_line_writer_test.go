// Copyright 2025 Terramate GmbH
// SPDX-License-Identifier: MPL-2.0

package printer

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestJSONLineWriterCompleteLine(t *testing.T) {
	buf := new(strings.Builder)
	w := NewJSONLineWriter(buf, "stdout", "/stack/a", "echo hello")

	_, err := w.Write([]byte("hello world\n"))
	if err != nil {
		t.Fatal(err)
	}

	var msg jsonOutputLine
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &msg); err != nil {
		t.Fatalf("failed to parse JSON: %v, output: %q", err, buf.String())
	}
	assertEqual(t, "hello world", msg.Message)
	assertEqual(t, "output", msg.Level)
	assertEqual(t, "stdout", msg.Source)
	assertEqual(t, "/stack/a", msg.Stack)
	assertEqual(t, "echo hello", msg.Command)
	if msg.Time == 0 {
		t.Error("expected non-zero time")
	}
}

func TestJSONLineWriterMultipleLines(t *testing.T) {
	buf := new(strings.Builder)
	w := NewJSONLineWriter(buf, "stderr", "/stack/b", "terraform plan")

	_, err := w.Write([]byte("line 1\nline 2\nline 3\n"))
	if err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 JSON lines, got %d: %q", len(lines), buf.String())
	}

	for i, wantMsg := range []string{"line 1", "line 2", "line 3"} {
		var msg jsonOutputLine
		if err := json.Unmarshal([]byte(lines[i]), &msg); err != nil {
			t.Fatalf("line %d: failed to parse JSON: %v", i, err)
		}
		assertEqual(t, wantMsg, msg.Message)
		assertEqual(t, "stderr", msg.Source)
	}
}

func TestJSONLineWriterPartialLines(t *testing.T) {
	buf := new(strings.Builder)
	w := NewJSONLineWriter(buf, "stdout", "/stack", "cmd")

	// Write partial line
	_, err := w.Write([]byte("hel"))
	if err != nil {
		t.Fatal(err)
	}
	if buf.Len() != 0 {
		t.Fatalf("expected no output for partial line, got %q", buf.String())
	}

	// Complete the line
	_, err = w.Write([]byte("lo\n"))
	if err != nil {
		t.Fatal(err)
	}

	var msg jsonOutputLine
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &msg); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}
	assertEqual(t, "hello", msg.Message)
}

func TestJSONLineWriterCloseFlushesPartialLine(t *testing.T) {
	buf := new(strings.Builder)
	w := NewJSONLineWriter(buf, "stdout", "/stack", "cmd")

	_, err := w.Write([]byte("partial"))
	if err != nil {
		t.Fatal(err)
	}
	if buf.Len() != 0 {
		t.Fatalf("expected no output for partial line, got %q", buf.String())
	}

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	var msg jsonOutputLine
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &msg); err != nil {
		t.Fatalf("failed to parse JSON: %v, output: %q", err, buf.String())
	}
	assertEqual(t, "partial", msg.Message)
}

func TestJSONLineWriterCloseWithNoPending(t *testing.T) {
	buf := new(strings.Builder)
	w := NewJSONLineWriter(buf, "stdout", "/stack", "cmd")

	_, err := w.Write([]byte("complete\n"))
	if err != nil {
		t.Fatal(err)
	}

	before := buf.String()

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	// Close should not add additional output
	if buf.String() != before {
		t.Errorf("Close added unexpected output: before=%q, after=%q", before, buf.String())
	}
}

func TestJSONLineWriterCRLF(t *testing.T) {
	buf := new(strings.Builder)
	w := NewJSONLineWriter(buf, "stdout", "/stack", "cmd")

	_, err := w.Write([]byte("windows line\r\n"))
	if err != nil {
		t.Fatal(err)
	}

	var msg jsonOutputLine
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &msg); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}
	assertEqual(t, "windows line", msg.Message)
}

func TestJSONLineWriterEmptyLine(t *testing.T) {
	buf := new(strings.Builder)
	w := NewJSONLineWriter(buf, "stdout", "/stack", "cmd")

	_, err := w.Write([]byte("\n"))
	if err != nil {
		t.Fatal(err)
	}

	var msg jsonOutputLine
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &msg); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}
	assertEqual(t, "", msg.Message)
}
