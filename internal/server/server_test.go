package server

import (
	"context"
	"testing"

	"github.com/playlikeboy/host-control-mcp/internal/config"
)

func TestLimitedBufferCapsOutput(t *testing.T) {
	buffer := &limitedBuffer{max: 4}
	if _, err := buffer.Write([]byte("abcdef")); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if got := buffer.String(); got != "abcd" {
		t.Fatalf("String() = %q, want abcd", got)
	}
	if !buffer.Truncated() {
		t.Fatal("expected output to be marked truncated")
	}
}

func TestRunProfileUsesConfiguredArguments(t *testing.T) {
	cfg := config.Default()
	cfg.Execution.Enabled = true
	cfg.Execution.Profiles = []config.CommandProfile{{
		Name: "hello",
		Executable: "/usr/bin/printf",
		Args: []string{"host-control"},
	}}

	got, err := runProfile(context.Background(), cfg, "hello")
	if err != nil {
		t.Fatalf("runProfile() error = %v", err)
	}
	if got.ExitCode != 0 || got.Stdout != "host-control" {
		t.Fatalf("unexpected command result: %#v", got)
	}
}

func TestRunProfileIsDisabledByDefault(t *testing.T) {
	cfg := config.Default()
	if _, err := runProfile(context.Background(), cfg, "hello"); err == nil {
		t.Fatal("expected disabled profile execution to fail")
	}
}
