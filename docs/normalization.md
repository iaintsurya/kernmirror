# Normalization Rules

kernmirror normalizes strace and dmesg output to eliminate nondeterminism
between boots. This document lists every known noise source and its rule.

## Strace normalization

| # | Noise source | Rule | Example |
|---|---|---|---|
| 1 | PIDs | Replaced with logical sequence IDs (first seen = 0, next = 1, ...) | `1234` → `0` |
| 2 | Timestamps | Stripped entirely; events compared by order, not time | `0.000123` → removed |
| 3 | Pointer addresses | Hex values ≥6 digits replaced with `<ptr>` | `0x7f1234567890` → `<ptr>` |
| 4 | File descriptors (first arg) | FDs ≥ 3 replaced with `<fd>` for most syscalls | `read(5, ...)` → `read(<fd>, ...)` |
| 5 | File descriptors (multi-arg) | Known multi-fd syscalls normalize all fd positions | `dup2(3, 7)` → `dup2(<fd>, <fd>)` |
| 6 | Stdin/stdout/stderr | FDs 0, 1, 2 are preserved (they are stable across boots) | `write(1, ...)` stays |
| 7 | Exit lines | `+++ exited with N +++` lines are discarded | — |
| 8 | Signal lines | Grouped by signal name; count differences reported | `--- SIGCHLD {...} ---` |
| 9 | Nondeterministic returns | clone/fork/wait4/getpid-family/mmap/brk/openat/socket return values zeroed | `clone() = 1234` → `clone() = 0` |
| 10 | ASLR addresses | Large decimal addresses (>100000) in args replaced with `<addr>` | `4194304` → `<addr>` |
| 11 | Random data | Escaped byte sequences in getrandom/read/write normalized to `<data>` | `\x1a\xf3...` → `<data>` |
| 12 | Time structs | tv_sec/tv_usec and tv_sec/tv_nsec pairs replaced with stable tokens | `{tv_sec=1234, tv_usec=5678}` → `<time>` |
| 13 | Resource limits | rlim_cur/rlim_max values normalized | `rlim_cur=65536, rlim_max=65536` → `rlim_cur=<n>, rlim_max=<n>` |
| 14 | Temp file paths | `/tmp/tmp.XXX` and `/tmp/XXXXXX` paths normalized | `/tmp/tmp.a1b2c3` → `/tmp/tmp.<tmp>` |
| 15 | Buffer contents | Truncated string buffers (`"..."...`) normalized to `<buf>` | `"Linux version..."...` → `<buf>` |
| 16 | Buffer lengths | Byte count args after `<buf>` normalized | `<buf>, 4096` → `<buf>, <len>` |
| 17 | Struct values | Struct contents in nondeterministic-arg syscalls normalized | `{...}` → `<struct>` |
| 18 | Netlink PIDs | `nl_pid=N` values normalized | `nl_pid=1234` → `nl_pid=<pid>` |
| 19 | Scheduling noise | set_robust_list/futex/rseq/arch_prctl/sched_getaffinity skipped entirely | — |
| 20 | Count tolerance | Same-OpKey count mismatches filtered when return/errno pattern matches | — |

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
| Memory stats | Lines containing `Memory:`, `available memory` filtered (vary by ASLR/boot) |
| Audit timestamps | `audit:` lines with timestamps filtered |
| Clocksource/TSC | `clocksource:`, `kvm-clock:`, `tsc:`, `TSC` lines filtered (hardware-dependent) |
| Random CRNG | `random: crng` lines filtered (seed timing varies) |
| Watchdog | `watchdog:` timeout lines filtered |

## Known limitations

- **Multi-fd normalization is table-driven.** A new kernel syscall with an fd at a non-first position won't be normalized until added to the table.
- **Boot-time syscalls are not filtered.** The normalizer does not distinguish between syscalls from the boot sequence and syscalls from the workload. virtme-ng's `--exec` flag limits capture to the workload process tree, mitigating this in practice.
