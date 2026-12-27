# Normalization Rules

kernmirror normalizes strace and dmesg output to eliminate nondeterminism
between boots. This document lists every known noise source and its rule.

## Strace normalization

| Noise source | Rule | Example |
|---|---|---|
| PIDs | Replaced with logical sequence IDs (first seen = 0, next = 1, ...) | `1234` → `0` |
| Timestamps | Stripped entirely; events compared by order, not time | `0.000123` → removed |
| Pointer addresses | Hex values ≥6 digits replaced with `<ptr>` | `0x7f1234567890` → `<ptr>` |
| File descriptors (first arg) | FDs ≥ 3 replaced with `<fd>` for most syscalls | `read(5, ...)` → `read(<fd>, ...)` |
| File descriptors (multi-arg) | Known multi-fd syscalls normalize all fd positions | `dup2(3, 7)` → `dup2(<fd>, <fd>)` |
| Stdin/stdout/stderr | FDs 0, 1, 2 are preserved (they are stable across boots) | `write(1, ...)` stays |
| Exit lines | `+++ exited with N +++` lines are discarded | — |
| Signal lines | Grouped by signal name; count differences reported | `--- SIGCHLD {...} ---` |

### Multi-fd syscall table

These syscalls have file descriptor arguments at multiple positions:

| Syscall | FD positions |
|---|---|
| `dup2`, `dup3` | 0, 1 |
| `sendfile`, `sendfile64` | 0, 1 |
| `splice` | 0, 2 |
| `tee` | 0, 1 |
| `copy_file_range` | 0, 2 |

Other syscalls normalize only position 0.

## Dmesg normalization

| Noise source | Rule |
|---|---|
| Timestamps | Zeroed for comparison (kernel monotonic clock varies between boots) |
| Level classification | Prefix-based: messages starting with `WARNING:` → warn, `BUG:`/`ERROR:`/`Call Trace:` → error, `INFO:` → info, everything else → info |
| Duplicate messages | Count-based comparison: if kernel A emits a warning 3 times and B emits it once, that's a diff |

## Known limitations

- **Non-first-arg fd normalization is table-driven.** A new kernel syscall with an fd at a non-first position won't be normalized until added to the table.
- **String content is not normalized.** A syscall that writes a PID or timestamp into a string buffer will produce a false diff if the string content differs between boots. This is by design — string content changes are often the signal we're looking for.
- **Boot-time syscalls are not filtered.** The normalizer does not distinguish between syscalls from the boot sequence and syscalls from the workload. This could cause noise from init/systemd syscalls leaking into the diff if the strace captures them.
