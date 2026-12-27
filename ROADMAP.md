# Roadmap

## v0.1.4 — Current

### Phase 1: Release and Validation Gate
- [x] CLI with `compare`, `doctor`, `mcp`, `version` commands
- [x] `doctor` subcommand with version detection for all prerequisites
- [x] goreleaser config for Linux amd64/arm64 binaries
- [x] Same-kernel control test on real hardware (6/6 workloads pass)
- [x] Cross-kernel differential test (omarchy 7.3.6 vs LTS 6.18.71)
- [x] Record validation results in VALIDATION.md
- [x] Tag v0.1.0 through v0.1.4
- [x] GitHub Actions release workflow (tag push → binaries)
- [x] `--verbose` flag for debugging

### Phase 2: Normalizer Hardening
- [x] strace parser handles unfinished/resumed syscalls
- [x] strace parser handles signals
- [x] strace parser handles args containing `) = ` patterns
- [x] Golden trace test suite (basic, multiline, multi-pid, errno)
- [x] Same-kernel pipeline test in Go test suite
- [x] Multi-fd syscall normalization (dup2, sendfile, splice, etc.)
- [x] 16 normalization rules documented in docs/normalization.md
- [x] Netlink PID normalization
- [x] Network buffer normalization (recvmsg, sendmsg, etc.)

### Phase 3: Workload Library
- [x] probe.sh — basic syscall mix
- [x] fs-ops.sh — filesystem operations
- [x] proc-sys.sh — /proc and /sys reads (pipe-free)
- [x] net-sock.sh — network namespace and sockets
- [x] mem-ops.sh — memory management
- [x] proc-fork.sh — process creation
- [x] examples/README.md with usage guide
- [x] All 6 workloads pass same-kernel control test consistently

### Phase 4: Allowlist and CI
- [x] Curated allowlist.yaml for kernel-version transitions
- [x] CI workflow: unit tests + go vet on ubuntu-latest
- [x] Self-hosted KVM runner workflow (manual trigger)
- [x] `--format json` exits 1 on differences
- [x] Self-hosted runner documentation

## Post-v0.1 — Future

### Phase 5: Kernel Build Support
- [ ] `--build-kernel` flag using `vng --build`
- [ ] Accept kernel source directory + base config
- [ ] Document build prerequisites and expected build time
- **Status:** Deferred. Requires ~20GB disk space for kernel builds.

### Phase 6: Extensibility
- [ ] Trace-backend interface (strace → pluggable)
- [ ] eBPF backend skeleton
- **Status:** Deferred. Will add the interface when a second backend exists.
  YAGNI until then.

## Ideas (unscheduled)
- AUR package for Arch Linux
- Allowlist generation from kernel changelogs
- HTML diff report
- Watch mode (re-run on kernel image change)
