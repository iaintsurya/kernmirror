<p align="center">
  <h1 align="center">kernmirror</h1>
  <p align="center">
    <strong>Differential syscall oracle for Linux kernels</strong>
  </p>
  <p align="center">
    <a href="https://github.com/iaintsurya/kernmirror/actions/workflows/ci.yml"><img src="https://github.com/iaintsurya/kernmirror/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
    <a href="https://github.com/iaintsurya/kernmirror/releases"><img src="https://img.shields.io/github/v/release/iaintsurya/kernmirror?label=release" alt="Release"></a>
    <a href="https://pkg.go.dev/github.com/iaintsurya/kernmirror"><img src="https://pkg.go.dev/badge/github.com/iaintsurya/kernmirror.svg" alt="Go Reference"></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache--2.0-blue.svg" alt="License"></a>
  </p>
</p>

---

A kernel patch can change runtime behavior without crashing anything — a syscall returns a different errno, a new warning appears in `dmesg`, an operation that used to succeed now fails silently. These **semantic bugs** are invisible to crash-based testing.

**kernmirror** detects them. It boots two Linux kernels side by side via [virtme-ng](https://github.com/arighi/virtme-ng), runs the same workload against both under `strace`, normalizes the traces, and produces a structured behavioral diff. Think of it as `diff` for kernel behavior.

```
$ kernmirror compare --kernel-a vmlinuz-6.1 --kernel-b vmlinuz-6.2 --workload probe.sh

Verdict: different
Syscalls: 847 (A) / 849 (B)

Syscall differences (2):
  [CONTRACT] openat(AT_FDCWD, "/proc/sys/vm/compact_unevictable_allowed", O_RDONLY): returned 3/ (A) vs -1/ENOENT (B)
  [ADDED]   newfstatat(AT_FDCWD, "/proc/pressure/irq"): absent in A, present in B

Dmesg differences (1):
  [b_only] x86/split lock detection: #AC: crashing the kernel on kernel split_locks (warn)
```

## Why kernmirror

| Existing tool | What it does | The gap |
|---|---|---|
| [syz-verifier](https://github.com/google/syzkaller) | Fuzzes random syscall programs across kernels | Generates its own inputs; can't test *your* workload |
| [DiffKemp](https://github.com/viktormalik/diffkemp) | Static LLVM IR comparison of kernel functions | Source analysis only — can't observe runtime behavior |
| Manual `strace` diffing | Ad hoc, tedious, breaks on PIDs/timestamps | No normalization, no structure, no CI integration |

kernmirror fills the gap: a **user-workload-driven runtime oracle** with structured output for CI pipelines and AI agents.

## Quick start

### Install

```bash
# From source
go install github.com/iaintsurya/kernmirror/cmd/kernmirror@latest

# Or download a prebuilt binary
# https://github.com/iaintsurya/kernmirror/releases
```

### Prerequisites

| Dependency | Why | Install |
|---|---|---|
| Linux with KVM | VM acceleration | Needs `/dev/kvm` — verify with `ls /dev/kvm` |
| [virtme-ng](https://github.com/arighi/virtme-ng) v1.40+ | Fast kernel boot (~1.2s) | `pip install virtme-ng` |
| strace | Syscall tracing | `sudo pacman -S strace` / `sudo apt install strace` |

### Basic usage

```bash
# Compare two kernel images with a workload script
kernmirror compare \
  --kernel-a ./vmlinuz-6.1.0 \
  --kernel-b ./vmlinuz-6.2.0 \
  --workload ./probe.sh
```

### JSON output for CI

```bash
kernmirror compare \
  --kernel-a ./vmlinuz-6.1.0 \
  --kernel-b ./vmlinuz-6.2.0 \
  --workload ./probe.sh \
  --format json
```

<details>
<summary>Example JSON output</summary>

```json
{
  "verdict": "different",
  "syscall_differences": [
    {
      "type": "contract_change",
      "syscall": "openat",
      "args": "AT_FDCWD, \"/proc/sys/vm/compact_unevictable_allowed\", O_RDONLY",
      "return_a": 3,
      "return_b": -1,
      "errno_b": "ENOENT",
      "op_key": "openat(AT_FDCWD, \"/proc/sys/vm/compact_unevictable_allowed\", O_RDONLY)"
    }
  ],
  "dmesg_differences": [],
  "noise_filtered": 12,
  "total_syscalls_a": 847,
  "total_syscalls_b": 849
}
```

</details>

### Suppress expected differences

Create an allowlist to filter known-benign changes:

```yaml
# allowlist.yaml
rules:
  - syscall: clock_gettime
    action: ignore
  - syscall: getpid
    field: return
    action: ignore
  - syscall: uname
    action: ignore
```

```bash
kernmirror compare \
  --kernel-a ./vmlinuz-6.1.0 \
  --kernel-b ./vmlinuz-6.2.0 \
  --workload ./probe.sh \
  --allowlist ./allowlist.yaml
```

### MCP server for AI agents

```bash
kernmirror mcp
```

Starts an [MCP](https://modelcontextprotocol.io/) server on stdio, exposing a `compare_kernels` tool. Any MCP-compatible agent (Claude Code, etc.) can call it to compare kernels programmatically.

**Claude Code configuration** (`~/.claude/settings.json`):

```json
{
  "mcpServers": {
    "kernmirror": {
      "command": "kernmirror",
      "args": ["mcp"]
    }
  }
}
```

## CLI reference

```
kernmirror compare [flags]

Flags:
  --kernel-a string    Path to first kernel image (vmlinuz)
  --kernel-b string    Path to second kernel image (vmlinuz)
  --workload string    Path to workload script to run in both VMs
  --format string      Output format: text or json (default "text")
  --allowlist string   Path to YAML allowlist file
  --timeout int        Timeout per VM in seconds (default 120)

kernmirror mcp         Start MCP server on stdio
kernmirror version     Print version
```

### Exit codes

| Code | Meaning |
|---|---|
| `0` | Identical behavior |
| `1` | Behavioral differences detected |
| `2` | Error (missing dependencies, invalid arguments, VM failure) |

## Writing workloads

A workload is any executable script that exercises the kernel behavior you care about. Keep it focused — the more syscalls it makes, the noisier the diff.

```bash
#!/bin/sh
# probe.sh — test file operations and /proc behavior
set -e
uname -r
cat /proc/version
ls /tmp
mkdir -p /tmp/kernmirror-test
echo "data" > /tmp/kernmirror-test/file
cat /tmp/kernmirror-test/file
rm -rf /tmp/kernmirror-test
echo "probe done"
```

See [`examples/probe.sh`](examples/probe.sh) for a minimal example.

## How it works

```
  Kernel A (vmlinuz)          Kernel B (vmlinuz)
         |                           |
    virtme-ng boot              virtme-ng boot        (parallel, ~1.2s each)
         |                           |
    strace -f workload.sh       strace -f workload.sh
         |                           |
    trace.log + dmesg           trace.log + dmesg
         |                           |
         +------ Parse ------+------ Parse ------+
                              |
                        Normalize both
                   (PIDs, timestamps, pointers)
                              |
                     Align by operation key
                              |
                   Classify differences
              (contract_change, missing, added)
                              |
                      Apply allowlist
                              |
                     Emit structured report
                       (JSON + text)
```

For detailed design decisions, see [docs/architecture.md](docs/architecture.md).

## Project status

kernmirror is in **early development** (v0.x). The core pipeline works and is tested, but:

- The normalizer needs tuning against real-world trace diversity
- The same-kernel control test (comparing a kernel to itself must produce zero diffs) is the validation gate — if it fails, the normalizer is wrong
- Only pre-built kernel images are supported (no building from source)

Contributions and bug reports are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Contributors

- [Surya](https://github.com/iaintsurya) — creator and maintainer
- [Claude](https://claude.ai) (Anthropic) — contributed to initial implementation and documentation

## License

[Apache-2.0](LICENSE)
