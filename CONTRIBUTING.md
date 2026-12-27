# Contributing to kernmirror

Thank you for your interest in contributing to kernmirror. This guide will help you get started.

## Development setup

### Prerequisites

- Go 1.23+
- Linux with KVM (for integration tests)
- [virtme-ng](https://github.com/arighi/virtme-ng) (for integration tests)
- strace (for integration tests)

### Clone and build

```bash
git clone https://github.com/iaintsurya/kernmirror.git
cd kernmirror
go build ./cmd/kernmirror
```

### Running tests

```bash
# Unit tests (run anywhere, no KVM needed)
go test ./...

# With verbose output
go test -v ./...

# Single package
go test -v ./internal/trace/...
```

Integration tests require Linux with KVM and virtme-ng installed. They are not run in CI.

```bash
# Same-kernel control test (the most important test)
./kernmirror compare \
  --kernel-a /boot/vmlinuz-linux \
  --kernel-b /boot/vmlinuz-linux \
  --workload ./examples/probe.sh
# Expected: exit 0, verdict "identical"
```

### Project structure

```
cmd/kernmirror/        CLI entrypoint (cobra)
internal/
  trace/               strace and dmesg parsers
  normalize/           PID/timestamp/pointer normalization
  diff/                trace alignment and classification
  allowlist/           YAML rule loading and filtering
  report/              JSON and text output rendering
  compare/             orchestration: boot -> capture -> normalize -> diff -> report
  vm/                  virtme-ng wrapper
  mcp/                 MCP server
testdata/              sample traces for unit tests
examples/              example workload scripts
```

## How to contribute

### Reporting bugs

[Open an issue](https://github.com/iaintsurya/kernmirror/issues/new?template=bug_report.md) with:

1. What you ran (command, kernel versions, workload)
2. What you expected
3. What happened instead
4. If possible, the strace output or JSON report

### Suggesting features

[Open an issue](https://github.com/iaintsurya/kernmirror/issues/new?template=feature_request.md) describing the use case. We value focused tools — features should serve the core mission of differential kernel testing.

### Submitting changes

1. Fork the repository
2. Create a branch from `master`: `git checkout -b my-change`
3. Make your changes
4. Run tests: `go test ./...`
5. Run the linter: `go vet ./...`
6. Commit with a clear message describing *why*, not just *what*
7. Open a pull request against `master`

### Code style

- Follow standard Go conventions (`gofmt`, `go vet`)
- Write tests for new logic — the normalizer and diff engine are where correctness matters most
- Comments should explain *why*, not *what* — if the code needs a comment to explain what it does, rename things instead
- Keep changes minimal — the smallest diff that fully solves the problem

### Areas where help is especially welcome

- **Normalizer tuning**: real-world strace output has many edge cases (multiline strings, signal interrupts mid-syscall, nested structures). More test cases from real kernel traces are valuable.
- **Workload library**: example workloads that exercise specific kernel subsystems (networking, filesystems, memory management, namespaces).
- **Allowlist rules**: curated allowlists for common kernel version transitions.

## Code of conduct

This project follows the [Contributor Covenant](CODE_OF_CONDUCT.md). Be respectful and constructive.

## License

By contributing, you agree that your contributions will be licensed under the [Apache-2.0 License](LICENSE).
