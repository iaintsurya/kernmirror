# Architecture

## Overview

kernmirror is a differential testing oracle: it answers the question *"does this kernel behave differently from that one, given this workload?"* The answer is a structured report, not a boolean — it tells you *what* changed, not just *whether* something did.

## Pipeline

```
                          ┌──────────────┐
                          │   CLI / MCP  │
                          │   entrypoint │
                          └──────┬───────┘
                                 │
                          ┌──────▼───────┐
                          │   compare    │   Orchestration layer
                          │   .Run()     │
                          └──┬───────┬───┘
                             │       │
                    ┌────────▼┐     ┌▼────────┐
                    │  vm.Boot │     │ vm.Boot  │   Parallel goroutines
                    │ kernel A │     │ kernel B │
                    └────┬─────┘     └─────┬───┘
                         │                 │
                    strace.log        strace.log
                    dmesg.log         dmesg.log
                         │                 │
                    ┌────▼─────┐     ┌─────▼───┐
                    │  trace   │     │  trace   │   Parse strace + dmesg
                    │  .Parse  │     │  .Parse  │
                    └────┬─────┘     └─────┬───┘
                         │                 │
                    ┌────▼─────┐     ┌─────▼───┐
                    │normalize │     │normalize │   Strip PIDs, timestamps,
                    │.Normalize│     │.Normalize│   pointers
                    └────┬─────┘     └─────┬───┘
                         │                 │
                         └────────┬────────┘
                                  │
                           ┌──────▼──────┐
                           │ diff.Compare│   Align + classify
                           └──────┬──────┘
                                  │
                           ┌──────▼──────┐
                           │  allowlist  │   Filter expected noise
                           │  .Apply()   │
                           └──────┬──────┘
                                  │
                           ┌──────▼──────┐
                           │   report    │   JSON / text output
                           └─────────────┘
```

## Component responsibilities

### `cmd/kernmirror` — CLI entrypoint

Cobra-based CLI. Four commands: `compare`, `doctor`, `mcp`, `version`. Parses flags, calls `compare.Run()`, renders output via `report`.

### `internal/vm` — VM management

Wraps virtme-ng (`vng`). Boots a kernel image with a workload script under strace, collects trace and dmesg output from stdout using a separator protocol. Enforces timeouts via `context.WithTimeout`. Validates prerequisites (`/dev/kvm`, `vng` on PATH, `strace` on PATH).

**Design choice**: shell out to `vng` rather than using QEMU directly. virtme-ng handles kernel boot configuration, initramfs, and CoW filesystem setup — reimplementing this would be complex and fragile.

### `internal/trace` — Parsers

**`parse.go`**: Parses strace's `-f` output format into `[]SyscallEvent`. Handles:
- Complete lines: `PID TIMESTAMP syscall(args) = RETURN`
- Errno lines: `... = -1 ENOENT (No such file or directory)`
- Unfinished/resumed pairs (concurrent syscalls in multi-threaded workloads)
- Signal delivery lines (`--- SIGCHLD ... ---`)
- Exit lines (`+++ exited with 0 +++`)

**`dmesg.go`**: Parses kernel ring buffer output into `[]DmesgEntry` with timestamp, level classification, and message.

### `internal/normalize` — Trace normalization

The core of correctness. Implements 20 normalization rules covering PIDs, timestamps, pointer addresses, file descriptors, nondeterministic return values, random data, time structs, resource limits, temp file paths, buffer contents, and scheduling-dependent syscalls. See [`normalization.md`](normalization.md) for the full list.

**The same-kernel invariant**: if you normalize two traces from the *same* kernel running the *same* workload, the normalized output must be identical. If it's not, the normalizer is wrong. This is the most important test in the project — and it passes on real hardware.

### `internal/diff` — Diff engine

Two-pass engine:

1. **Exact match**: aligns events by **operation key** (`syscall_name(normalized_args)`). Same key, different return/errno → `contract_change`.
2. **Coarse match**: unmatched events are grouped by syscall name + return/errno. If A has `mmap(NULL, 2239312) = 0` and B has `mmap(NULL, 2244408) = 0`, the coarse pass absorbs both as structural noise (same syscall, same result, different args).

Remaining unmatched events become `missing_operation` (A only) or `added_operation` (B only).

Each diff is classified by severity:
- **high** (behavioral): the syscall returned an error in one kernel but not the other
- **low** (structural): same return value, different arguments or count

| Classification | Meaning |
|---|---|
| `contract_change` | Same operation, different return value or errno |
| `missing_operation` | Present in kernel A, absent in kernel B |
| `added_operation` | Absent in kernel A, present in kernel B |
| `new_warning` | Dmesg warning present in only one kernel |

Dmesg diffs at info level are filtered as noise — boot messages always differ between kernel versions.

### `internal/allowlist` — Noise filtering

Loads YAML rules that suppress expected differences. Applied after diffing. Each rule matches by syscall name and optionally by field (return, errno). Only the `ignore` action is currently supported.

### `internal/report` — Output rendering

Two formats:
- **JSON**: machine-readable, for CI and agents. Includes verdict, all diffs, counts, noise-filtered count.
- **Text**: human-readable summary on stderr. Groups by diff type.

Exit code encodes the verdict: 0 = identical, 1 = different, 2 = error.

### `internal/mcp` — MCP server

Wraps `compare.Run()` and `vm.Boot()` as MCP tools using the [official Go MCP SDK](https://github.com/modelcontextprotocol/go-sdk). Runs on stdio transport. Exposes two tools: `compare_kernels` and `trace_kernel`.

## Design decisions

### Why Go

- Single static binary — no runtime dependencies for the tool itself
- Good concurrency primitives for parallel VM boots
- Official MCP SDK available
- Standard CLI tooling (cobra)
- Simple enough codebase that it works as a first Go project

### Why virtme-ng (not raw QEMU, not Firecracker)

virtme-ng solves the hard problems of kernel booting: it configures QEMU, builds a minimal initramfs, and mounts the host filesystem copy-on-write. Boot time is ~1.2s with KVM. Doing this with raw QEMU would require reimplementing all of this. Firecracker is faster but has a more complex setup and doesn't support copy-on-write host filesystem mounts.

### Why strace (not eBPF)

strace is mature, available everywhere, captures syscall arguments and return values in human-readable form. eBPF would be faster and lower overhead, but requires kernel version-specific programs and is significantly more complex to implement. strace is the right tool for MVP.

### Why pre-built kernel images only

Building a kernel from source requires ~20GB of disk space and significant time. The MVP accepts vmlinuz files directly — you can get these from distro packages, CI artifacts, or your own builds. Source-to-image is a future feature.

## Known limitations

- **Nondeterminism**: scheduling order, timer resolution, and memory layout vary between boots. The normalizer strips what it can, but some workloads may produce irreducible nondeterminism. The allowlist is the escape valve.
- **strace overhead**: tracing every syscall slows execution. This can change timing-dependent behavior, though the normalization step mitigates timing-based differences.
- **Single-host comparison**: both VMs run on the same host. Cross-architecture comparison is not supported.
