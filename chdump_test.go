package main

import (
	"bytes"
	"testing"
)

func TestRunRequiresDSN(t *testing.T) {
	for _, args := range [][]string{nil, {""}, {"first", "second"}} {
		var out bytes.Buffer
		if err := run(args, &out); err == nil {
			t.Fatalf("run(%q) succeeded without exactly one non-empty DSN", args)
		}
		if out.Len() != 0 {
			t.Fatalf("run(%q) produced output on invalid arguments", args)
		}
	}
}

func TestQuoteIdentifier(t *testing.T) {
	for _, name := range []string{"events", "daily totals"} {
		if got, want := quoteIdentifier(name), "`"+name+"`"; got != want {
			t.Errorf("quoteIdentifier(%q) = %q, want %q", name, got, want)
		}
	}
}
