# Installation and systemd deployment

This guide is for a Linux host running Host Control MCP as a long-lived, unprivileged HTTP service. The service listens on loopback and should be reached through an SSH tunnel or an authenticated private network.

## 1. Build the binary

Use a trusted release binary when releases are available, or build from source:

```bash
git clone https://github.com/playlikeboy/host-control-mcp.git
cd host-control-mcp
go build -trimpath -ldflags="-s -w" -o host-control-mcp ./cmd/host-control-mcp
sudo install -o root -g root -m 0755 host-control-mcp /usr/local/bin/host-control-mcp
```

## 2. Create the service account and directories

```bash
sudo useradd --system --home-dir /var/lib/host-control-mcp --shell /usr/sbin/nologin hostcontrol
sudo install -d -o root -g hostcontrol -m 0750 /etc/host-control-mcp
sudo install -d -o hostcontrol -g hostcontrol -m 0750 /var/lib/host-control-mcp
```

## 3. Configure HTTP transport

Create `/etc/host-control-mcp/config.yaml`:

```yaml
server:
  transport: http
  listen_addr: "127.0.0.1:8787"
  endpoint: "/mcp"
  tls_cert: ""
  tls_key: ""

security:
  token_env: HOST_CONTROL_TOKEN

execution:
  enabled: false
  timeout_seconds: 10
  max_output_bytes: 65536
  profiles: []

audit:
  path: /var/lib/host-control-mcp/audit.jsonl
```

Protect the config file:

```bash
sudo chown root:hostcontrol /etc/host-control-mcp/config.yaml
sudo chmod 0640 /etc/host-control-mcp/config.yaml
```

## 4. Create the bearer token

Generate a random token and store it in an environment file readable only by root and the service group:

```bash
TOKEN="$(openssl rand -hex 32)"
printf 'HOST_CONTROL_TOKEN=%s\n' "$TOKEN" | sudo tee /etc/host-control-mcp/environment >/dev/null
sudo chown root:hostcontrol /etc/host-control-mcp/environment
sudo chmod 0640 /etc/host-control-mcp/environment
unset TOKEN
```

Keep the token private. Rotate it by replacing the environment file and restarting the service.

## 5. Install and start systemd unit

```bash
sudo install -o root -g root -m 0644 systemd/host-control-mcp.service /etc/systemd/system/host-control-mcp.service
sudo systemctl daemon-reload
sudo systemctl enable --now host-control-mcp
sudo systemctl status host-control-mcp
```

Check local health:

```bash
curl http://127.0.0.1:8787/healthz
```

The MCP endpoint is `http://127.0.0.1:8787/mcp` and requires the bearer token. Health checks do not require a token and reveal only whether the process is responding.

## 6. Connect remotely

Prefer a private overlay network or an SSH tunnel. Example tunnel from the agent workstation:

```bash
ssh -N -L 8787:127.0.0.1:8787 user@your-server
```

Then configure the MCP client to use `http://127.0.0.1:8787/mcp` and provide the `Authorization: Bearer ...` header through its supported secret/header mechanism.

Do not expose the unauthenticated service to a public network. If the application itself must bind to a non-loopback address, configure TLS certificate and key paths in the server config and restrict inbound traffic with a firewall.

## Operational notes

- The service runs as `hostcontrol`, not root.
- The unit has no Linux capabilities.
- The unit creates a writable state directory at `/var/lib/host-control-mcp` for the audit log.
- The example config leaves command profiles disabled.
- The systemd service is intended for HTTP transport. For local stdio integration, launch the binary directly from the MCP client instead.
