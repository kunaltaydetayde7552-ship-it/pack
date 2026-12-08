package term

import (
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// InvalidFileDescriptor based on https://golang.org/src/os/file_unix.go?s=2183:2210#L57
const InvalidFileDescriptor = ^(uintptr(0))

// IsTerminal returns whether a writer is a terminal
func IsTerminal(w io.Writer) (uintptr, bool) {
	if f, ok := w.(hasDescriptor); ok {
		termFd := f.Fd()
		isTerm := term.IsTerminal(int(termFd)) && !isDumbTerminal()
		return termFd, isTerm
	}

	return InvalidFileDescriptor, false
}

// IsInteractive returns whether a writer is an interactive terminal capable of
// handling cursor-movement and carriage-return progress updates.
func IsInteractive(w io.Writer) (uintptr, bool) {
	termFd, isTerm := IsTerminal(w)
	if !isTerm || isCI() {
		return termFd, false
	}

	return termFd, true
}

func isDumbTerminal() bool {
	return strings.EqualFold(os.Getenv("TERM"), "dumb")
}

func isCI() bool {
	if v := os.Getenv("CI"); v != "" && !strings.EqualFold(v, "false") && v != "0" {
		return true
	}
	return os.Getenv("CIRCLECI") != ""
}

type hasDescriptor interface {
	Fd() uintptr
}
