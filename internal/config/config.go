package config

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Security  SecurityConfig  `yaml:"security"`
	Execution ExecutionConfig `yaml:"execution"`
	Audit     AuditConfig     `yaml:"audit"`
}

type ServerConfig struct {
	Transport  string `yaml:"transport"`
	ListenAddr string `yaml:"listen_addr"`
	Endpoint   string `yaml:"endpoint"`
	TLSCert    string `yaml:"tls_cert"`
	TLSKey     string `yaml:"tls_key"`
}

type SecurityConfig struct {
	TokenEnv    string `yaml:"token_env"`
	BearerToken string `yaml:"-"`
}

type ExecutionConfig struct {
	Enabled         bool              `yaml:"enabled"`
	TimeoutSeconds  int               `yaml:"timeout_seconds"`
	MaxOutputBytes  int               `yaml:"max_output_bytes"`
	Profiles        []CommandProfile  `yaml:"profiles"`
}

type CommandProfile struct {
	Name       string   `yaml:"name"`
	Executable string   `yaml:"executable"`
	Args       []string `yaml:"args"`
}

type AuditConfig struct {
	Path string `yaml:"path"`
}

var profileName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,47}$`)

var deniedExecutables = map[string]struct{}{
	"sh": {}, "bash": {}, "dash": {}, "zsh": {}, "fish": {},
	"sudo": {}, "su": {}, "doas": {}, "env": {},
	"python": {}, "python3": {}, "perl": {}, "ruby": {}, "node": {},
	"busybox": {},
}

func Default() Config {
	return Config{
		Server: ServerConfig{
			Transport:  "stdio",
			ListenAddr: "127.0.0.1:8787",
			Endpoint:   "/mcp",
		},
		Security: SecurityConfig{TokenEnv: "HOST_CONTROL_TOKEN"},
		Execution: ExecutionConfig{
			Enabled:        false,
			TimeoutSeconds: 10,
			MaxOutputBytes: 65536,
			Profiles:       []CommandProfile{},
		},
	}
}

func Load(path string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	if cfg.Security.TokenEnv != "" {
		cfg.Security.BearerToken = os.Getenv(cfg.Security.TokenEnv)
	}
	if cfg.Audit.Path == "" {
		home, homeErr := os.UserHomeDir()
		if homeErr != nil {
			return Config{}, fmt.Errorf("resolve home directory for audit log: %w", homeErr)
		}
		cfg.Audit.Path = filepath.Join(home, ".local", "state", "host-control-mcp", "audit.jsonl")
	}
	return cfg, nil
}

func WriteExample(path string) error {
	cfg := Default()
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal example config: %w", err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("write example config: %w", err)
	}
	return nil
}

func (c Config) Validate() error {
	if c.Server.Transport != "stdio" && c.Server.Transport != "http" {
		return fmt.Errorf("server.transport must be stdio or http")
	}
	if c.Server.Transport == "http" {
		if c.Server.ListenAddr == "" {
			return fmt.Errorf("server.listen_addr is required for HTTP transport")
		}
		if !strings.HasPrefix(c.Server.Endpoint, "/") || strings.Contains(c.Server.Endpoint, "..") {
			return fmt.Errorf("server.endpoint must be an absolute URL path without traversal")
		}
		if len(c.Security.BearerToken) < 32 {
			return fmt.Errorf("HTTP transport requires a bearer token of at least 32 characters via security.token_env")
		}
		if (c.Server.TLSCert == "") != (c.Server.TLSKey == "") {
			return fmt.Errorf("server.tls_cert and server.tls_key must be configured together")
		}
		host, _, err := net.SplitHostPort(c.Server.ListenAddr)
		if err != nil {
			return fmt.Errorf("server.listen_addr must be host:port: %w", err)
		}
		loopback := host == "localhost"
		if ip := net.ParseIP(host); ip != nil {
			loopback = ip.IsLoopback()
		}
		if !loopback && c.Server.TLSCert == "" {
			return fmt.Errorf("non-loopback HTTP listeners require TLS")
		}
	}
	if c.Execution.TimeoutSeconds < 1 || c.Execution.TimeoutSeconds > 120 {
		return fmt.Errorf("execution.timeout_seconds must be between 1 and 120")
	}
	if c.Execution.MaxOutputBytes < 1024 || c.Execution.MaxOutputBytes > 1048576 {
		return fmt.Errorf("execution.max_output_bytes must be between 1024 and 1048576")
	}
	seen := make(map[string]struct{}, len(c.Execution.Profiles))
	for _, p := range c.Execution.Profiles {
		if !profileName.MatchString(p.Name) {
			return fmt.Errorf("invalid command profile name %q", p.Name)
		}
		if _, ok := seen[p.Name]; ok {
			return fmt.Errorf("duplicate command profile %q", p.Name)
		}
		seen[p.Name] = struct{}{}
		if !filepath.IsAbs(p.Executable) {
			return fmt.Errorf("profile %q executable must be an absolute path", p.Name)
		}
		if _, denied := deniedExecutables[filepath.Base(p.Executable)]; denied {
			return fmt.Errorf("profile %q uses a prohibited interpreter or privilege tool", p.Name)
		}
		if len(p.Args) > 32 {
			return fmt.Errorf("profile %q has too many fixed arguments", p.Name)
		}
		for _, arg := range p.Args {
			if strings.ContainsRune(arg, '\x00') {
				return fmt.Errorf("profile %q contains a NUL byte", p.Name)
			}
		}
	}
	if c.Execution.Enabled && len(c.Execution.Profiles) == 0 {
		return fmt.Errorf("execution.enabled requires at least one command profile")
	}
	return nil
}
