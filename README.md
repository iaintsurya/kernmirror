# kernmirror

Differential syscall oracle for Linux kernels. Boot two kernels, run the same workload, diff their behavior.

## What it does

kernmirror boots two Linux kernel images via [virtme-ng](https://github.com/arighi/virtme-ng), runs your workload script inside both VMs under `strace`, normalizes the syscall traces (stripping PIDs, timestamps, pointer addresses), and diffs them semantically. It reports contract changes (different return values or errnos), missing/added operations, and new dmesg warnings.

Output is structured JSON for CI and agents, with a human-readable summary.

## Install

```bash
go install github.com/iaintsurya/kernmirror/cmd/kernmirror@latest
```

Or download a binary from [Releases](https://github.com/iaintsurya/kernmirror/releases).

### Prerequisites

- Linux with KVM (`/dev/kvm`)
- [virtme-ng](https://github.com/arighi/virtme-ng): `pip install virtme-ng`
- strace: `sudo pacman -S strace` / `sudo apt install strace`

## Usage

```bash
# Compare two kernel images
kernmirror compare \
  --kernel-a ./vmlinuz-6.1.0 \
  --kernel-b ./vmlinuz-6.2.0 \
  --workload ./probe.sh

# JSON output for CI
kernmirror compare \
  --kernel-a ./vmlinuz-6.1.0 \
  --kernel-b ./vmlinuz-6.2.0 \
  --workload ./probe.sh \
  --format json

# With allowlist to suppress expected differences
kernmirror compare \
  --kernel-a ./vmlinuz-6.1.0 \
  --kernel-b ./vmlinuz-6.2.0 \
  --workload ./probe.sh \
  --allowlist ./allowlist.yaml
```

### Exit codes

- `0` — identical behavior
- `1` — behavioral differences detected
- `2` — error (missing dependencies, bad arguments)

### MCP server

```bash
kernmirror mcp
```

Starts an MCP server on stdio, exposing a `compare_kernels` tool for AI agents.

## Allowlist format

```yaml
rules:
  - syscall: clock_gettime
    action: ignore
  - syscall: getpid
    field: return
    action: ignore
```

## How it works

1. Boots two VMs in parallel via virtme-ng (copy-on-write host filesystem, ~1.2s boot)
2. Runs `strace -f` on the workload inside each VM
3. Parses strace output into structured syscall events
4. Normalizes: replaces PIDs with logical IDs, strips timestamps and pointer addresses
5. Aligns events by operation key (syscall name + normalized args)
6. Diffs return values and errnos; diffs dmesg warnings
7. Applies allowlist rules to suppress expected differences
8. Emits structured report

## License

Apache-2.0
