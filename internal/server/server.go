package server

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/playlikeboy/host-control-mcp/internal/audit"
	"github.com/playlikeboy/host-control-mcp/internal/config"
	"github.com/playlikeboy/host-control-mcp/internal/host"
)

var serviceNamePattern = regexp.MustCompile(`^[A-Za-z0-9_.@:-]{1,128}$`)

type diskInput struct {
	Path string `json:"path" jsonschema:"filesystem path or mount point to inspect"`
}

type processInput struct {
	Limit int `json:"limit" jsonschema:"maximum number of process entries to return; defaults to 50 and is capped at 500"`
}

type serviceInput struct {
	Name string `json:"name" jsonschema:"systemd unit name, for example ssh.service"`
}

type profileInput struct {
	Name string `json:"name" jsonschema:"name of a fixed command profile configured by the host administrator"`
}

type ServiceStatus struct {
	Unit           string `json:"unit"`
	LoadState      string `json:"load_state"`
	ActiveState    string `json:"active_state"`
	SubState       string `json:"sub_state"`
	UnitFileState  string `json:"unit_file_state"`
}

type ProfileResult struct {
	Name      string `json:"name"`
	ExitCode  int    `json:"exit_code"`
	Stdout    string `json:"stdout"`
	Stderr    string `json:"stderr"`
	Truncated bool   `json:"truncated"`
}

type limitedBuffer struct {
	mu        sync.Mutex
	data      []byte
	max       int
	truncated bool
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	original := len(p)
	remaining := b.max - len(b.data)
	if remaining > 0 {
		if len(p) > remaining {
			b.data = append(b.data, p[:remaining]...)
			b.truncated = true
		} else {
			b.data = append(b.data, p...)
		}
	} else if original > 0 {
		b.truncated = true
	}
	return original, nil
}

func (b *limitedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return string(append([]byte(nil), b.data...))
}

func (b *limitedBuffer) Truncated() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.truncated
}

func New(cfg config.Config, auditLog *audit.Logger) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "host-control-mcp", Version: "0.1.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name: "host_info",
		Description: "Read host identity and operating-system details: hostname, distribution, kernel, architecture, and uptime.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		out, err := audited(auditLog, "host_info", host.Info)
		return nil, out, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "memory_info",
		Description: "Read Linux memory totals and current availability from /proc/meminfo.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		out, err := audited(auditLog, "memory_info", host.Memory)
		return nil, out, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "disk_usage",
		Description: "Inspect filesystem capacity for an existing path or mount point. This reads metadata only.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input diskInput) (*mcp.CallToolResult, any, error) {
		out, err := audited(auditLog, "disk_usage", func() (host.DiskInfo, error) {
			return host.Disk(input.Path)
		})
		return nil, out, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "list_processes",
		Description: "List process IDs, parent IDs, names, and states. Command-line arguments are intentionally not exposed because they may contain secrets.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input processInput) (*mcp.CallToolResult, any, error) {
		out, err := audited(auditLog, "list_processes", func() ([]host.Process, error) {
			return host.Processes(input.Limit)
		})
		return nil, out, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "systemd_service_status",
		Description: "Read the status of one validated systemd unit. This tool cannot start, stop, enable, or restart services.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input serviceInput) (*mcp.CallToolResult, any, error) {
		out, err := audited(auditLog, "systemd_service_status", func() (ServiceStatus, error) {
			return serviceStatus(ctx, input.Name)
		})
		return nil, out, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "run_profile",
		Description: "Run an exact command profile configured by the host administrator. No arbitrary command or arguments are accepted; profiles are disabled by default.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input profileInput) (*mcp.CallToolResult, any, error) {
		out, err := audited(auditLog, "run_profile", func() (ProfileResult, error) {
			return runProfile(ctx, cfg, input.Name)
		})
		return nil, out, err
	})

	return server
}

func audited[T any](logger *audit.Logger, tool string, fn func() (T, error)) (T, error) {
	started := time.Now()
	output, err := fn()
	status := "ok"
	if err != nil {
		status = "error"
	}
	if logErr := logger.Record(audit.Event{
		Timestamp: time.Now().UTC(),
		Tool: tool,
		Status: status,
		DurationMS: time.Since(started).Milliseconds(),
	}); logErr != nil && err == nil {
		return output, fmt.Errorf("audit write failed: %w", logErr)
	}
	return output, err
}

func serviceStatus(ctx context.Context, name string) (ServiceStatus, error) {
	if !serviceNamePattern.MatchString(name) || strings.HasPrefix(name, "-") {
		return ServiceStatus{}, fmt.Errorf("invalid systemd unit name")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "systemctl", "show", "--no-pager",
		"--property=Id,LoadState,ActiveState,SubState,UnitFileState", name)
	output, err := cmd.Output()
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return ServiceStatus{}, fmt.Errorf("systemctl query timed out")
		}
		return ServiceStatus{}, fmt.Errorf("systemctl query failed: %w", err)
	}
	values := make(map[string]string)
	for _, line := range strings.Split(string(output), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if ok {
			values[key] = value
		}
	}
	return ServiceStatus{
		Unit: values["Id"],
		LoadState: values["LoadState"],
		ActiveState: values["ActiveState"],
		SubState: values["SubState"],
		UnitFileState: values["UnitFileState"],
	}, nil
}

func runProfile(ctx context.Context, cfg config.Config, name string) (ProfileResult, error) {
	if !cfg.Execution.Enabled {
		return ProfileResult{}, fmt.Errorf("command profiles are disabled by host configuration")
	}
	var selected *config.CommandProfile
	for i := range cfg.Execution.Profiles {
		if cfg.Execution.Profiles[i].Name == name {
			selected = &cfg.Execution.Profiles[i]
			break
		}
	}
	if selected == nil {
		return ProfileResult{}, fmt.Errorf("unknown command profile %q", name)
	}

	timeout := time.Duration(cfg.Execution.TimeoutSeconds) * time.Second
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// The executable and every argument come from the host-owned configuration.
	// No shell is invoked and the agent cannot supply command arguments.
	cmd := exec.CommandContext(ctx, selected.Executable, selected.Args...)
	stdout := &limitedBuffer{max: cfg.Execution.MaxOutputBytes}
	stderr := &limitedBuffer{max: cfg.Execution.MaxOutputBytes}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	err := cmd.Run()

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return ProfileResult{}, fmt.Errorf("command profile %q timed out", name)
	}
	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			return ProfileResult{}, fmt.Errorf("command profile %q failed: %w", name, err)
		}
	}
	return ProfileResult{
		Name: name,
		ExitCode: exitCode,
		Stdout: stdout.String(),
		Stderr: stderr.String(),
		Truncated: stdout.Truncated() || stderr.Truncated(),
	}, nil
}
