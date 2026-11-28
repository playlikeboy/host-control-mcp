# Host Control MCP

**A self-hosted Linux operations interface for AI agents, built on the Model Context Protocol.**

Host Control MCP installs on a Linux machine and exposes carefully scoped host inspection tools to MCP-compatible agents. It is designed as a foundation for an AI-operated infrastructure platform: observable, auditable, policy-controlled, and safe by default.

> **Early development:** this is an initial, read-mostly MVP. It does not provide unrestricted shell access, arbitrary file editing, root execution, Docker administration, or a privileged broker. Do not treat it as a production server-management product yet.

## Why this project?

MCP connects an agent to tools. Host Control MCP supplies the host-side service that turns those tools into controlled operating-system operations.

The project deliberately avoids the common pattern of forwarding every agent request to `sudo bash`. It starts with host inspection and exact, administrator-defined command profiles. More powerful operations will be introduced behind separate authorization and approval boundaries.

## Current capabilities

| Tool | What it does |
|---|---|
| `host_info` | OS, kernel, hostname, architecture, and uptime |
| `memory_info` | Total, available, used, and free memory |
| `disk_usage` | Capacity and usage for a requested mount/path |
| `list_processes` | PID, parent PID, state, and process name |
| `systemd_service_status` | Read-only status for a validated systemd unit |
| `run_profile` | Execute an exact command profile explicitly configured by the host owner |

Command profiles are disabled by default. A profile has a fixed absolute executable path and fixed arguments; agents cannot supply arbitrary command strings or arguments. Commands run without a shell, with a timeout and bounded output.

## Security model

- Runs as the current unprivileged user by default.
- HTTP transport requires a bearer token.
- HTTP binds to loopback by default.
- Non-loopback HTTP listeners require TLS certificate and key configuration.
- Tool inputs are validated; service names and profile names use strict allowlists.
- No `sh -c`, `bash -c`, arbitrary command strings, or implicit `sudo`.
- Audit events record tool name, status, and duration without recording tool arguments or command output.
- The systemd example uses a dedicated service account and a hardened unit.

Read [docs/SECURITY.md](docs/SECURITY.md) before exposing the service to a network or enabling command profiles.

## Quick start

### Requirements

- Linux (the first release reads Linux `/proc` and uses Linux filesystem statistics)
- Go 1.25 or later to build from source
- An MCP-compatible client

### Build

```bash
git clone https://github.com/playlikeboy/host-control-mcp.git
cd host-control-mcp
go build -o bin/host-control-mcp ./cmd/host-control-mcp
```

### Create a configuration

```bash
./bin/host-control-mcp init ./host-control.yaml
```

The generated configuration uses stdio transport and leaves command profiles disabled.

### Run over stdio

```bash
./bin/host-control-mcp --config ./host-control.yaml
```

Add the executable to your MCP client's server configuration. Example shape:

```json
{
  "mcpServers": {
    "host-control": {
      "command": "/absolute/path/to/host-control-mcp",
      "args": ["--config", "/absolute/path/to/host-control.yaml"]
    }
  }
}
```

### Run as a remote MCP service

Edit the configuration:

```yaml
server:
  transport: http
  listen_addr: "127.0.0.1:8787"
  endpoint: "/mcp"

security:
  token_env: HOST_CONTROL_TOKEN
```

Create a strong token and start the service:

```bash
export HOST_CONTROL_TOKEN="$(openssl rand -hex 32)"
./bin/host-control-mcp --config ./host-control.yaml
```

The MCP endpoint is `http://127.0.0.1:8787/mcp`. Keep it on loopback and connect through a trusted SSH tunnel or authenticated private network. Do not expose it directly to the public internet. For a non-loopback listener, configure `tls_cert` and `tls_key`; the service will refuse insecure public binding.

The agent/client must send:

```
Authorization: Bearer <your-token>
```

The unauthenticated `/healthz` endpoint returns only a basic health status.

For a dedicated long-running service, see the [systemd installation guide](docs/INSTALLATION.md).

## Command profiles

A profile must be explicitly enabled in the host-owned YAML configuration. Example:

```yaml
execution:
  enabled: true
  timeout_seconds: 10
  max_output_bytes: 65536
  profiles:
    - name: uptime
      executable: /usr/bin/uptime
      args: []
    - name: disk-summary
      executable: /usr/bin/df
      args: ["-h"]
```

The agent may call `run_profile` with `{"name":"uptime"}`; it cannot modify the executable or arguments. Never add shells, interpreters, privilege-escalation tools, or commands whose behavior is unsafe with the fixed arguments. Profiles are a host administrator's explicit trust decision.

## Development

```bash
make fmt
make test
make vet
make build
```

See:
- [Architecture](docs/ARCHITECTURE.md)
- [Security](docs/SECURITY.md)
- [Installation](docs/INSTALLATION.md)
- [Roadmap](docs/ROADMAP.md)
- [Contributing](CONTRIBUTING.md)

## Project status

The first milestone establishes MCP transports, host inspection, policy-controlled command profiles, audit records, config validation, and CI. The privileged broker, file operations, Docker/Podman integration, service mutations, approvals, and fleet management are future milestones and are not implemented in this release.

## License

MIT. See [LICENSE](LICENSE).
