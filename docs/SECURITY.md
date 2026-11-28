# Security

Host Control MCP can expose sensitive information and, when an administrator configures command profiles, execute host commands. Treat it as privileged infrastructure software even though the initial release is read-mostly.

## Current safeguards

- No arbitrary shell or command-string tool.
- No automatic root or `sudo` execution.
- Fixed, named command profiles only; disabled by default.
- Profile executable paths must be absolute.
- Shells, interpreters, environment launchers, and common privilege-escalation binaries are rejected as profile executables.
- Profile arguments are fixed in the host-owned YAML file.
- Each command has a timeout and bounded stdout/stderr.
- Service names are validated and passed as a distinct argv item to `systemctl`.
- HTTP requires a bearer token of at least 32 characters.
- HTTP binds to loopback by default; non-loopback requires TLS.
- Audit events exclude command arguments and output.
- The example systemd unit has no Linux capabilities and enables common systemd sandboxing controls.

## Deployment guidance

1. Run under a dedicated, non-root account.
2. Keep the HTTP listener on loopback and use an SSH tunnel or an authenticated private network.
3. Never put the bearer token in source control, URLs, command-line arguments, or logs. Supply it through the configured environment variable.
4. Use a secret manager or systemd credential mechanism for long-lived deployments.
5. Keep the configuration file writable only by the administrator.
6. Do not configure command profiles until you have reviewed the exact executable and arguments.
7. Avoid profiles that accept untrusted files, execute scripts, start interpreters, invoke package managers, or can mutate data.
8. Rotate the token after suspected exposure.
9. Monitor and protect the audit log; it may reveal operational patterns even though it omits tool inputs.
10. Put a network firewall in front of any remote deployment.

## Threat model

Assume an agent can be mistaken, manipulated by prompt injection, or controlled by a compromised MCP client. Tool descriptions and host output are not authorization. Host-owned policy must determine which operations are possible.

The current bearer token grants access to all tools exposed by this server. It is not a multi-user authorization system and does not provide per-tool identities, approval workflows, token scopes, or role-based policy. Do not expose a shared token to untrusted clients.

## Not yet implemented

- Per-client identities and scoped tokens
- Human approval workflow
- Privileged broker
- Operation-specific policy engine
- Tamper-evident audit storage or remote audit shipping
- Filesystem sandboxing and safe file mutation
- Docker/Podman or hypervisor write operations
- Fleet enrollment, revocation, and key rotation UI

Please report vulnerabilities privately according to the repository's security reporting settings. Do not publish exploit details in an issue.
