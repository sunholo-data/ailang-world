package main

import (
	"os"
	"testing"
)

func TestDisableTerminalEchoRefusesANonTerminal(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if _, err := disableTerminalEcho(r); err == nil {
		t.Fatal("a pipe was accepted as a terminal; the secret prompt would not be hidden")
	}
}
