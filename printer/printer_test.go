// Copyright 2023 Terramate GmbH
// SPDX-License-Identifier: MPL-2.0

package printer

import (
	"encoding/json"
	stderrors "errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/terramate-io/hcl/v2"
	"github.com/terramate-io/terramate/errors"
)

func ExampleNewPrinter() {
	p := NewPrinter(os.Stdout)
	p.Println("Doing something")
	p.Warn("doing something fishy")
	p.ErrorWithDetails(
		"failed to find fish",
		stderrors.New("error 1"),
	)
	// Output:
	// Doing something
	// Warning: doing something fishy
	// Error: failed to find fish
	// > error 1
}

func TestPrinter(t *testing.T) {
	buf := new(strings.Builder)
	p := NewPrinter(buf)
	p.Println("Start to do something")
	p.Println("doing 1")
	p.Println("doing 2")
	p.Warn("Something is not perfect, but continuing")
	p.Success("Finished doing something")

	want := `Start to do something
doing 1
doing 2
Warning: Something is not perfect, but continuing
Finished doing something
`
	if got := buf.String(); got != want {
		t.Fatalf("want: %s, got: %s\n", want, got)
	}
}

func TestPrinterSimple(t *testing.T) {
	buf := new(strings.Builder)
	p := NewPrinter(buf)
	p.Println("Start to do something")
	p.ErrorWithDetails(
		"Wrong state of things",
		stderrors.New("details of the error here"))

	want := `Start to do something
Error: Wrong state of things
> details of the error here
`
	if got := buf.String(); got != want {
		t.Fatalf("want: %s, got: %s\n", want, got)
	}
}

func TestPrinterErrorWithDetails(t *testing.T) {
	type testcase struct {
		name string
		msg  string
		err  error
		want string
	}

	for _, tc := range []testcase{
		{
			name: "simple error",
			msg:  "Wrong state of things",
			err:  fmt.Errorf("error details"),
			want: `Error: Wrong state of things
> error details
`,
		},
		{
			name: "error with type *errors.Error",
			msg:  "Wrong state of things",
			err:  errors.E("some details"),
			want: `Error: Wrong state of things
> some details
`,
		},
		{
			name: "error of type *errors.List",
			msg:  "Wrong state of things",
			err: errors.L(
				errors.E("1. error details"),
				errors.E("2. error details"),
			),
			want: `Error: Wrong state of things
> 1. error details
> 2. error details
`,
		},
		{
			name: "error of type *errors.List with file ranges",
			msg:  "Parsing failed",
			err: errors.L(
				errors.E(errors.Kind("schema error"), hcl.Range{
					Filename: "test.tm",
					Start:    hcl.Pos{Line: 1, Column: 5, Byte: 3},
					End:      hcl.Pos{Line: 1, Column: 10, Byte: 13},
				}, "unexpected attribute"),
				errors.E(errors.Kind("schema error"), hcl.Range{
					Filename: "test.tm",
					Start:    hcl.Pos{Line: 2, Column: 5, Byte: 3},
					End:      hcl.Pos{Line: 2, Column: 10, Byte: 13},
				}, "unexpected block"),
			),
			want: `Error: Parsing failed
> test.tm:1,5-10: schema error: unexpected attribute
> test.tm:2,5-10: schema error: unexpected block
`,
		},
	} {

		t.Run(tc.name, func(t *testing.T) {
			buf := new(strings.Builder)
			p := NewPrinter(buf)
			p.ErrorWithDetails(tc.msg, tc.err)

			got := buf.String()
			if tc.want != got {
				t.Errorf("unexpected result, want: %s, got %s", tc.want, got)
			}
		})
	}
}

func TestPrinterJSONPrintln(t *testing.T) {
	buf := new(strings.Builder)
	p := NewPrinter(buf)
	p.SetLogFmt("json")
	p.Println("hello world")

	msg := parseJSONLine(t, buf.String())
	assertEqual(t, "hello world", msg.Message)
	assertEqual(t, "info", msg.Level)
	assertEqual(t, "terramate", msg.Source)
	if msg.Time == 0 {
		t.Error("expected non-zero time")
	}
}

func TestPrinterJSONPrintf(t *testing.T) {
	buf := new(strings.Builder)
	p := NewPrinter(buf)
	p.SetLogFmt("json")
	p.Printf("hello %s", "world")

	msg := parseJSONLine(t, buf.String())
	assertEqual(t, "hello world", msg.Message)
	assertEqual(t, "info", msg.Level)
}

func TestPrinterJSONWarn(t *testing.T) {
	buf := new(strings.Builder)
	p := NewPrinter(buf)
	p.SetLogFmt("json")
	p.Warn("something is wrong")

	msg := parseJSONLine(t, buf.String())
	assertEqual(t, "something is wrong", msg.Message)
	assertEqual(t, "warn", msg.Level)
}

func TestPrinterJSONError(t *testing.T) {
	buf := new(strings.Builder)
	p := NewPrinter(buf)
	p.SetLogFmt("json")
	p.Error(stderrors.New("bad thing happened"))

	msg := parseJSONLine(t, buf.String())
	assertEqual(t, "bad thing happened", msg.Message)
	assertEqual(t, "error", msg.Level)
}

func TestPrinterJSONSuccess(t *testing.T) {
	buf := new(strings.Builder)
	p := NewPrinter(buf)
	p.SetLogFmt("json")
	p.Success("all good")

	msg := parseJSONLine(t, buf.String())
	assertEqual(t, "all good", msg.Message)
	assertEqual(t, "info", msg.Level)
}

func TestPrinterJSONErrorWithDetails(t *testing.T) {
	buf := new(strings.Builder)
	p := NewPrinter(buf)
	p.SetLogFmt("json")
	p.ErrorWithDetails("parsing failed", stderrors.New("unexpected token"))

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 JSON lines, got %d: %q", len(lines), buf.String())
	}

	msg1 := parseJSONLine(t, lines[0])
	assertEqual(t, "parsing failed", msg1.Message)
	assertEqual(t, "error", msg1.Level)

	msg2 := parseJSONLine(t, lines[1])
	assertEqual(t, "unexpected token", msg2.Message)
	assertEqual(t, "error", msg2.Level)
}

func TestPrinterJSONWarnWithDetails(t *testing.T) {
	buf := new(strings.Builder)
	p := NewPrinter(buf)
	p.SetLogFmt("json")
	p.WarnWithDetails("something fishy", stderrors.New("details here"))

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 JSON lines, got %d: %q", len(lines), buf.String())
	}

	msg1 := parseJSONLine(t, lines[0])
	assertEqual(t, "something fishy", msg1.Message)
	assertEqual(t, "warn", msg1.Level)

	msg2 := parseJSONLine(t, lines[1])
	assertEqual(t, "details here", msg2.Message)
	assertEqual(t, "warn", msg2.Level)
}

func TestPrintersSetLogFmt(t *testing.T) {
	stdoutBuf := new(strings.Builder)
	stderrBuf := new(strings.Builder)
	ps := Printers{
		Stdout: NewPrinter(stdoutBuf),
		Stderr: NewPrinter(stderrBuf),
	}
	ps.SetLogFmt("json")

	ps.Stdout.Println("stdout message")
	ps.Stderr.Println("stderr message")

	msg1 := parseJSONLine(t, stdoutBuf.String())
	assertEqual(t, "stdout message", msg1.Message)

	msg2 := parseJSONLine(t, stderrBuf.String())
	assertEqual(t, "stderr message", msg2.Message)
}

func parseJSONLine(t *testing.T, line string) jsonMessage {
	t.Helper()
	var msg jsonMessage
	if err := json.Unmarshal([]byte(strings.TrimSpace(line)), &msg); err != nil {
		t.Fatalf("failed to parse JSON line %q: %v", line, err)
	}
	return msg
}

func assertEqual(t *testing.T, want, got string) {
	t.Helper()
	if want != got {
		t.Errorf("want %q, got %q", want, got)
	}
}
