<h1 align="center">kernmirror</h1>
<p align="center">
  <strong>Detect behavioral regressions between Linux kernel versions.<br>No crashes required.</strong>
  <br><br>
  <a href="https://github.com/iaintsurya/kernmirror/actions/workflows/ci.yml"><img src="https://github.com/iaintsurya/kernmirror/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/iaintsurya/kernmirror/releases/latest"><img src="https://badgen.net/github/release/iaintsurya/kernmirror?color=green" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/iaintsurya/kernmirror"><img src="https://pkg.go.dev/badge/github.com/iaintsurya/kernmirror.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://badgen.net/badge/license/Apache--2.0/blue" alt="License"></a>
</p>

<br>

## The problem

A kernel patch can change runtime behavior without crashing anything. A syscall returns a different errno. A new warning appears in `dmesg`. An operation that used to succeed now fails silently. These **semantic regressions** are invisible to crash-based testing — and they ship to production.

**kernmirror** is a differential testing oracle that catches them. It boots two Linux kernels side by side, runs the same workload against both, and produces a structured behavioral diff.

A real run on the same machine, with Arch's LTS kernel against a newer one and [`examples/net-sock.sh`](examples/net-sock.sh) as the workload. The same netlink requests get replies of different sizes:

```
$ kernmirror compare --kernel-a vmlinuz-6.18.66 --kernel-b vmlinuz-7.3.6 --workload net-sock.sh

  Verdict:        different
  Syscalls:       741 (A) / 741 (B)
  Summary:        3 behavioral, 2 structural, 125 noise filtered, 0 dmesg
  Noise filtered: 125

  Behavioral changes (3):
    CONTRACT  recvmsg(<fd>, <struct>, msg_namelen=12, msg_iov=[<struct>,...)
              A returned 1120
              B returned 816
    CONTRACT  recvmsg(<fd>, <struct>, msg_namelen=12, msg_iov=[<struct>]...)
              A returned 1120
              B returned 40
    CONTRACT  recvmsg(<fd>, <struct>, msg_namelen=12, msg_iov=[<struct>]...)
              A returned 1120
              B returned 816

  Structural differences (2):
    MISSING   recvmsg(<fd>, <struct>, msg_namelen=12, msg_iov=[<struct>,...)
              in A only, returned 1120
    ADDED     recvmsg(<fd>, <struct>, msg_namelen=12, msg_iov=[<struct>,...)
              in B only, returned 40
```

<br>

## How it works

```
  vmlinuz-6.1                    vmlinuz-6.2
      │                              │
  virtme-ng + KVM               virtme-ng + KVM           parallel boot (~1.2s)
      │                              │
  strace -f workload.sh          strace -f workload.sh
      │                              │
  trace + dmesg                  trace + dmesg
      │                              │
      └───────── normalize ──────────┘
                     │
              align by op key
                     │
              classify deltas ─── contract_change
                     │            missing_operation
              apply allowlist     added_operation
                     │            new_dmesg_warning
              structured report
               (JSON + text)
```

kernmirror normalizes away nondeterminism (PIDs, timestamps, pointer addresses, file descriptor numbers) so the diff reflects actual behavioral changes, not boot-to-boot noise.

<br>

## Comparison with existing tools

| Tool | Approach | Limitation |
|:---|:---|:---|
| [**syz-verifier**](https://github.com/google/syzkaller) | Fuzzes random syscall programs across kernels | Cannot test user-supplied workloads |
| [**DiffKemp**](https://github.com/viktormalik/diffkemp) | Static LLVM IR comparison of kernel functions | Source-level only; cannot observe runtime behavior |
| **Manual strace diff** | Ad hoc, tedious | No normalization, no structure, no CI integration |
| **kernmirror** | Runs your workload in two VMs, normalizes traces, diffs semantically | Requires KVM; pre-built kernel images only (MVP) |

<br>

## Installation

```bash
go install github.com/iaintsurya/kernmirror/cmd/kernmirror@latest
```

Pre-built binaries are available on the [releases page](https://github.com/iaintsurya/kernmirror/releases).

### Runtime dependencies

| Dependency | Purpose | Install |
|:---|:---|:---|
| Linux + KVM | Hardware-accelerated VM execution | Verify: `ls /dev/kvm` |
| [virtme-ng](https://github.com/arighi/virtme-ng) | Fast kernel boot with CoW host filesystem | `pip install virtme-ng` |
| strace | Syscall tracing | `pacman -S strace` / `apt install strace` |

<br>

## Usage

### Compare two kernels

```bash
kernmirror compare \
  --kernel-a ./vmlinuz-6.1.0 \
  --kernel-b ./vmlinuz-6.2.0 \
  --workload ./probe.sh
```

### JSON output for CI pipelines

```bash
kernmirror compare \
  --kernel-a ./vmlinuz-6.1.0 \
  --kernel-b ./vmlinuz-6.2.0 \
  --workload ./probe.sh \
  --format json
```

<details>
<summary><b>Example JSON output</b></summary>

The same comparison as the example at the top, with `--format json`:

```json
{
  "verdict": "different",
  "summary": "3 behavioral, 2 structural, 125 noise filtered, 0 dmesg",
  "syscall_differences": [
    {
      "type": "contract_change",
      "severity": "high",
      "syscall": "recvmsg",
      "args": "\u003cfd\u003e, \u003cstruct\u003e, msg_namelen=12, msg_iov=[\u003cstruct\u003e, \"\u003cbuf\u003e\"], iov_len=32768}], msg_iovlen=1, msg_controllen=0, msg_flags=0}, 0",
      "return_a": 1120,
      "return_b": 816,
      "errno_a": "",
      "errno_b": "",
      "op_key": "recvmsg(\u003cfd\u003e, \u003cstruct\u003e, msg_namelen=12, msg_iov=[\u003cstruct\u003e, \"\u003cbuf\u003e\"], iov_len=32768}], msg_iovlen=1, msg_controllen=0, msg_flags=0}, 0)"
    },
    {
      "type": "contract_change",
      "severity": "high",
      "syscall": "recvmsg",
      "args": "\u003cfd\u003e, \u003cstruct\u003e, msg_namelen=12, msg_iov=[\u003cstruct\u003e], msg_iovlen=1, msg_controllen=0, msg_flags=MSG_TRUNC}, MSG_PEEK|MSG_TRUNC",
      "return_a": 1120,
      "return_b": 40,
      "errno_a": "",
      "errno_b": "",
      "op_key": "recvmsg(\u003cfd\u003e, \u003cstruct\u003e, msg_namelen=12, msg_iov=[\u003cstruct\u003e], msg_iovlen=1, msg_controllen=0, msg_flags=MSG_TRUNC}, MSG_PEEK|MSG_TRUNC)"
    },
    {
      "type": "contract_change",
      "severity": "high",
      "syscall": "recvmsg",
      "args": "\u003cfd\u003e, \u003cstruct\u003e, msg_namelen=12, msg_iov=[\u003cstruct\u003e], msg_iovlen=1, msg_controllen=0, msg_flags=MSG_TRUNC}, MSG_PEEK|MSG_TRUNC",
      "return_a": 1120,
      "return_b": 816,
      "errno_a": "",
      "errno_b": "",
      "op_key": "recvmsg(\u003cfd\u003e, \u003cstruct\u003e, msg_namelen=12, msg_iov=[\u003cstruct\u003e], msg_iovlen=1, msg_controllen=0, msg_flags=MSG_TRUNC}, MSG_PEEK|MSG_TRUNC)"
    },
    {
      "type": "missing_operation",
      "severity": "low",
      "syscall": "recvmsg",
      "args": "\u003cfd\u003e, \u003cstruct\u003e, msg_namelen=12, msg_iov=[\u003cstruct\u003e, \"\u003cbuf\u003e\"], iov_len=32768}], msg_iovlen=1, msg_controllen=0, msg_flags=0}, 0",
      "return_a": 1120,
      "return_b": 0,
      "errno_a": "",
      "errno_b": "",
      "op_key": "recvmsg(\u003cfd\u003e, \u003cstruct\u003e, msg_namelen=12, msg_iov=[\u003cstruct\u003e, \"\u003cbuf\u003e\"], iov_len=32768}], msg_iovlen=1, msg_controllen=0, msg_flags=0}, 0)"
    },
    {
      "type": "added_operation",
      "severity": "low",
      "syscall": "recvmsg",
      "args": "\u003cfd\u003e, \u003cstruct\u003e, msg_namelen=12, msg_iov=[\u003cstruct\u003e, \"\u003cdata\u003e\"], iov_len=32768}], msg_iovlen=1, msg_controllen=0, msg_flags=0}, 0",
      "return_a": 0,
      "return_b": 40,
      "errno_a": "",
      "errno_b": "",
      "op_key": "recvmsg(\u003cfd\u003e, \u003cstruct\u003e, msg_namelen=12, msg_iov=[\u003cstruct\u003e, \"\u003cdata\u003e\"], iov_len=32768}], msg_iovlen=1, msg_controllen=0, msg_flags=0}, 0)"
    }
  ],
  "dmesg_differences": [],
  "noise_filtered": 125,
  "total_syscalls_a": 741,
  "total_syscalls_b": 741,
  "exit_code_a": 0,
  "exit_code_b": 0
}
```

</details>

### Filter expected differences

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

`syscall` and `action` are required. `field` can be `return` or `errno`; without it, any difference in that syscall is ignored. A misspelled key or value is an error.

```bash
kernmirror compare \
  --kernel-a ./vmlinuz-6.1.0 \
  --kernel-b ./vmlinuz-6.2.0 \
  --workload ./probe.sh \
  --allowlist ./allowlist.yaml
```

### MCP server

kernmirror exposes an [MCP](https://modelcontextprotocol.io/) server for programmatic use by AI agents.

```bash
kernmirror mcp    # starts on stdio
```

**Integration with Claude Code** — add to `~/.claude/settings.json`:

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

The server exposes two tools:

- `compare_kernels`: `kernel_a`, `kernel_b`, `workload` (required), plus optional `allowlist` and `timeout`. Returns the behavioral diff.
- `trace_kernel`: `kernel`, `workload` (required), plus optional `syscalls` (names to keep) and `timeout`. Boots one kernel and returns its exit code and syscall trace.

<br>

## CLI reference

```
kernmirror compare [flags]

Flags:
  --kernel-a string    Path to first kernel image (vmlinuz)
  --kernel-b string    Path to second kernel image (vmlinuz)
  --workload string    Path to workload script
  --format string      Output format: text | json (default: text)
  --allowlist string   Path to YAML allowlist file
  --timeout int        Per-VM timeout in seconds (default: 120)
  -v, --verbose        Print progress to stderr

kernmirror doctor      Check all prerequisites (KVM, QEMU, vng, strace, busybox)
kernmirror mcp         Start MCP server (stdio transport)
kernmirror version     Print version
```

**Exit codes:** `0` identical | `1` differences detected | `2` error

<br>

## Writing workloads

A workload is any executable that exercises the kernel behavior under test. Effective workloads are **focused** (fewer syscalls = cleaner diff), **deterministic** (no randomness, no timers), and **fast** (seconds, not minutes).

```bash
#!/bin/sh
set -e
uname -r
cat /proc/version
mkdir -p /tmp/km-test
echo "data" > /tmp/km-test/file
cat /tmp/km-test/file
rm -rf /tmp/km-test
echo "done"
```

See [`examples/`](examples/) for more workload templates and [`docs/usage.md`](docs/usage.md) for detailed guidance.

<br>

## CI integration

```yaml
# .github/workflows/kernel-diff.yml
- run: |
    kernmirror compare \
      --kernel-a ./kernels/baseline.vmlinuz \
      --kernel-b ./kernels/patched.vmlinuz \
      --workload ./tests/probe.sh \
      --format json \
      --allowlist ./allowlist.yaml > report.json
```

> **Note:** CI runners typically lack KVM. Use self-hosted runners with nested virtualization enabled.

<br>

## Architecture

The pipeline has six stages, each isolated in its own package under `internal/`:

| Stage | Package | Responsibility |
|:---|:---|:---|
| Boot | `vm` | Launch virtme-ng with strace, collect output |
| Parse | `trace` | strace + dmesg text → structured events |
| Normalize | `normalize` | Strip PIDs, timestamps, pointers, fd numbers |
| Diff | `diff` | Align by operation key, classify deltas |
| Filter | `allowlist` | Suppress known-benign differences via YAML rules |
| Report | `report` | Render JSON (stdout) or text (stderr) |

Both VMs boot in parallel via goroutines. The CLI and MCP server share the same orchestration function (`compare.Run`).

For design rationale and tradeoffs, see [`docs/architecture.md`](docs/architecture.md).

<br>

## Project status

kernmirror v0.1 is **validated on real hardware**. The same-kernel control test — comparing a kernel to itself — passes consistently across all workloads on AMD Ryzen 7 / kernel 7.3.6. The normalizer handles 20 sources of nondeterminism (see [`docs/normalization.md`](docs/normalization.md)).

- **Pre-built images only.** kernmirror accepts vmlinuz files. Building kernels from source is a planned future feature.
- **Linux only.** Requires KVM, QEMU, and strace. No cross-platform support.
- **x86_64 only.** ARM64 binaries are provided but untested.

Contributions welcome — see [CONTRIBUTING.md](CONTRIBUTING.md).

<br>

## Documentation

| Document | Description |
|:---|:---|
| [Architecture](docs/architecture.md) | Pipeline design, component responsibilities, design decisions |
| [Usage guide](docs/usage.md) | Installation, workload authoring, allowlist format, CI setup, troubleshooting |
| [Normalization](docs/normalization.md) | All 20 normalization rules, skipped syscalls, dmesg filtering |
| [Validation](VALIDATION.md) | Real-hardware test results and methodology |
| [Contributing](CONTRIBUTING.md) | Development setup, code style, areas where help is needed |
| [Security](SECURITY.md) | Threat model and vulnerability reporting |

<br>

## License

[Apache-2.0](LICENSE)
