package config

import (
	"strings"
	"testing"
)

func TestHTTPRequiresLongBearerToken(t *testing.T) {
	cfg := Default()
	cfg.Server.Transport = "http"
	cfg.Security.BearerToken = "too-short"
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected short token to be rejected")
	}
}

func TestHTTPLoopbackWithTokenIsValid(t *testing.T) {
	cfg := Default()
	cfg.Server.Transport = "http"
	cfg.Security.BearerToken = strings.Repeat("a", 64)
	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

func TestHTTPNonLoopbackRequiresTLS(t *testing.T) {
	cfg := Default()
	cfg.Server.Transport = "http"
	cfg.Server.ListenAddr = "0.0.0.0:8787"
	cfg.Security.BearerToken = strings.Repeat("a", 64)
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected public listener without TLS to be rejected")
	}

	cfg.Server.TLSCert = "/etc/ssl/cert.pem"
	cfg.Server.TLSKey = "/etc/ssl/key.pem"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected TLS-protected public listener to validate: %v", err)
	}
}

func TestProfileRejectsShellExecutable(t *testing.T) {
	cfg := Default()
	cfg.Execution.Profiles = []CommandProfile{{
		Name: "shell",
		Executable: "/bin/bash",
	}}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected shell executable to be rejected")
	}
}

func TestEnabledExecutionRequiresProfile(t *testing.T) {
	cfg := Default()
	cfg.Execution.Enabled = true
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected execution without profiles to be rejected")
	}
}

func TestDuplicateProfileNamesAreRejected(t *testing.T) {
	cfg := Default()
	cfg.Execution.Profiles = []CommandProfile{
		{Name: "uptime", Executable: "/usr/bin/uptime"},
		{Name: "uptime", Executable: "/usr/bin/uptime"},
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected duplicate names to be rejected")
	}
}
