# Roadmap

This roadmap distinguishes implemented features from planned work. An item is not available until it lands in code and tests.

## Milestone 0.1 — Host inspection (current)

- [x] stdio MCP transport
- [x] authenticated Streamable HTTP transport
- [x] host identity and uptime
- [x] memory and filesystem capacity
- [x] process metadata without command-line arguments
- [x] read-only systemd unit status
- [x] exact host-configured command profiles
- [x] timeouts and output limits
- [x] JSONL audit events
- [x] config validation and CI

## Milestone 0.2 — Operational visibility

- [ ] structured network interface and listening-port inventory
- [ ] bounded journal access with explicit redaction controls
- [ ] Docker and Podman read-only inspection
- [ ] health checks and host capability discovery
- [ ] audit rotation and remote log shipping

## Milestone 0.3 — Controlled changes

- [ ] operation-specific policy engine
- [ ] plan / diff / approval / execute / verify workflow
- [ ] service restart and deployment operations through fixed structured actions
- [ ] safe file write API with allowlisted roots, atomic replacement, and backups
- [ ] explicit rollback metadata for supported operations

## Milestone 0.4 — Privileged broker

- [ ] separate unprivileged MCP and privileged broker processes
- [ ] permission-restricted Unix domain socket
- [ ] narrow typed operation protocol
- [ ] systemd policy and privilege separation tests
- [ ] broker request authentication and replay protection

## Milestone 0.5 — Infrastructure adapters

- [ ] Docker / Podman lifecycle management
- [ ] deployment workflows for Compose and systemd apps
- [ ] storage and backup adapters
- [ ] Proxmox and libvirt adapters kept separate from guest OS control

## Milestone 1.0 — Multi-host operations

- [ ] enrollment and device identity
- [ ] per-agent credentials and revocation
- [ ] fleet inventory and policy groups
- [ ] approval console and audit explorer
- [ ] signed packages and release provenance
- [ ] security review and documented support matrix
