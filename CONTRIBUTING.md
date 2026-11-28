# Contributing

Thanks for considering a contribution to Host Control MCP.

## Before opening a pull request

- Read [docs/SECURITY.md](docs/SECURITY.md) and the threat model.
- Keep the MCP process unprivileged.
- Never add a generic shell, arbitrary command string, implicit `sudo`, or unbounded process execution.
- Prefer typed, narrow operations over generic execution primitives.
- Add tests for validation, error handling, and security boundaries.
- Update documentation and [docs/ROADMAP.md](docs/ROADMAP.md) when behavior changes.

## Local checks

```bash
make fmt
make vet
make test
make build
```

## Pull requests

Keep changes focused. Explain the threat model impact, required host permissions, and how the behavior was tested. Breaking or security-sensitive changes should include migration notes.
