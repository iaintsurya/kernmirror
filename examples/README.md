# Example Workloads

Each workload is a deterministic shell script that completes in under 5 seconds.
They are designed for use with `kernmirror compare --workload`.

| Script | Exercises | Key syscalls |
|---|---|---|
| `probe.sh` | Basic smoke test | uname, cat, ls, echo |
| `fs-ops.sh` | File I/O | open, stat, read, write, unlink, mkdir, rmdir |
| `proc-sys.sh` | Kernel interfaces | open, read on /proc and /sys |
| `net-sock.sh` | Networking | socket, connect, unshare (if available) |
| `mem-ops.sh` | Memory management | mmap, brk, read, write via dd |
| `proc-fork.sh` | Process lifecycle | clone/fork, execve, wait4 |

## Usage

```bash
kernmirror compare \
  --kernel-a /boot/vmlinuz-6.1 \
  --kernel-b /boot/vmlinuz-6.2 \
  --workload examples/fs-ops.sh \
  --format json
```

## Writing your own workload

Rules for a good workload:

1. **Deterministic** — no random input, no network fetches, no timestamps in output.
2. **Fast** — under 5 seconds. The VM boots in ~1s; keep the workload short.
3. **`set -e`** — fail on first error so you don't get a partial trace.
4. **Self-contained** — don't depend on packages that might not be in the VM filesystem.
5. **One concern** — test one subsystem per workload for clear diffs.
