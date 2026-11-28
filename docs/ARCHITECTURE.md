# Architecture

## Components

```text
MCP-compatible agent
        |
        | stdio or authenticated Streamable HTTP
        v
Host Control MCP server
        |
        +--> Input validation and policy checks
        |
        +--> Read-only Linux host adapters
        |       +--> /proc
        |       +--> /etc/os-release
        |       +--> filesystem statistics
        |       +--> systemd status (read only)
        |
        +--> Fixed command-profile runner
        |       +--> executable fixed by host config
        |       +--> arguments fixed by host config
        |       +--> timeout and output caps
        |
        +--> JSONL audit writer
```

## Process model

The server should run as an unprivileged dedicated account. The current release does not need root for its core inspection tools. Do not add `sudo` to the service unit.

## Transports

- **stdio:** best for a local MCP client that starts the server as a subprocess.
- **Streamable HTTP:** for remote agents or a centralized MCP client. HTTP requires a bearer token; loopback is the default. Non-loopback listeners require TLS.

The HTTP transport uses stateless Streamable HTTP support from the official Go MCP SDK. A trusted reverse proxy or private tunnel may be placed in front of the loopback listener.

## Tool registration

Each MCP tool is registered using the official Go SDK's typed `AddTool` helper. Inputs are typed Go structs, which gives clients generated JSON schemas. Tool handlers call host adapters and emit an audit event.

## Planned privilege boundary

Future privileged operations must not be implemented by making the MCP process root. The planned model is:

1. The MCP process remains unprivileged.
2. A separate local broker owns a narrow set of privileged capabilities.
3. The broker accepts structured, versioned action requests over a permission-restricted Unix socket.
4. Each operation is checked against a host-owned policy.
5. High-impact actions require approval from a separate trusted channel.
6. Results are verified and audited; rollback is offered only where the operation has a defined recovery procedure.

The broker is not implemented in the current release.
