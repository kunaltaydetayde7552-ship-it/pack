package term_test

import (
	"bytes"
	"os"
	"testing"

	"github.com/sclevine/spec"
	"github.com/sclevine/spec/report"

	"github.com/buildpacks/pack/internal/term"
	h "github.com/buildpacks/pack/testhelpers"
)

func TestTerm(t *testing.T) {
	spec.Run(t, "Term", testTerm, spec.Report(report.Terminal{}))
}

func testTerm(t *testing.T, when spec.G, it spec.S) {
	when("#IsTerminal", func() {
		it("returns false for a pipe", func() {
			r, _, _ := os.Pipe()
			fd, isTerm := term.IsTerminal(r)
			h.AssertFalse(t, isTerm)
			h.AssertNotEq(t, fd, term.InvalidFileDescriptor) // The mock writer is a pipe, and therefore has a file descriptor
		})

		it("returns InvalidFileDescriptor if passed a normal Writer", func() {
			fd, isTerm := term.IsTerminal(&bytes.Buffer{})
			h.AssertFalse(t, isTerm)
			h.AssertEq(t, fd, term.InvalidFileDescriptor)
		})

		it("returns false when TERM=dumb", func() {
			t.Setenv("TERM", "dumb")
			r, _, _ := os.Pipe()
			defer r.Close()
			_, isTerm := term.IsTerminal(r)
			h.AssertFalse(t, isTerm)
		})
	})

	when("#IsInteractive", func() {
		it("returns false for a pipe", func() {
			r, _, _ := os.Pipe()
			defer r.Close()
			fd, isInteractive := term.IsInteractive(r)
			h.AssertFalse(t, isInteractive)
			h.AssertNotEq(t, fd, term.InvalidFileDescriptor)
		})

		it("returns InvalidFileDescriptor if passed a normal Writer", func() {
			fd, isInteractive := term.IsInteractive(&bytes.Buffer{})
			h.AssertFalse(t, isInteractive)
			h.AssertEq(t, fd, term.InvalidFileDescriptor)
		})

		it("returns false when CI=true even with a descriptor writer", func() {
			t.Setenv("CI", "true")
			r, _, _ := os.Pipe()
			defer r.Close()
			_, isInteractive := term.IsInteractive(r)
			h.AssertFalse(t, isInteractive)
		})

		it("returns false when CIRCLECI=true", func() {
			t.Setenv("CI", "")
			t.Setenv("CIRCLECI", "true")
			r, _, _ := os.Pipe()
			defer r.Close()
			_, isInteractive := term.IsInteractive(r)
			h.AssertFalse(t, isInteractive)
		})

		it("returns false when TERM=dumb", func() {
			t.Setenv("CI", "")
			t.Setenv("CIRCLECI", "")
			t.Setenv("TERM", "dumb")
			r, _, _ := os.Pipe()
			defer r.Close()
			_, isInteractive := term.IsInteractive(r)
			h.AssertFalse(t, isInteractive)
		})
	})
}
