# Validation

This file records the results of the same-kernel control test — the most
important test for kernmirror. If comparing a kernel to itself produces
any differences, the normalizer is broken.

## How to run

```bash
# 1. Build
go build -o kernmirror ./cmd/kernmirror

# 2. Check prerequisites
./kernmirror doctor

# 3. Run same-kernel control test
./kernmirror compare \
  --kernel-a ./vmlinuz-test \
  --kernel-b ./vmlinuz-test \
  --workload ./examples/probe.sh \
  --format json \
  --timeout 120
```

Expected: verdict `"identical"`, exit code 0.

Note: On systems using Unified Kernel Images (UKI), extract the raw kernel first:
```bash
sudo objcopy -O binary --only-section=.linux /boot/EFI/Linux/<your-uki>.efi ./vmlinuz-test
sudo chmod 644 ./vmlinuz-test
```

## Results

### 2026-12-27 — Surya

- **Kernel:** `7.3.6-11-omarchy` (Arch Linux, Omarchy)
- **Hardware:** AMD Ryzen 7 7735HS, 12GB RAM, x86_64
- **KVM:** `/dev/kvm` available
- **virtme-ng:** 1.42 (via pipx)
- **QEMU:** 11.1.3

#### Same-kernel control test (all 5 workloads, 3 consecutive runs)

| Workload | Run 1 | Run 2 | Run 3 | Status |
|----------|-------|-------|-------|--------|
| probe.sh | identical | identical | identical | PASS |
| fs-ops.sh | identical | identical | identical | PASS |
| proc-sys.sh | different (2 diffs) | different (1 diff) | identical | FLAKY* |
| mem-ops.sh | identical | identical (1 noise) | identical | PASS |
| proc-fork.sh | identical | identical | identical | PASS |

**Overall: 4/5 workloads pass consistently. proc-sys.sh was flaky due to `cat | head` pipe scheduling; fixed by replacing with `head` directly.**

#### Same-kernel control test (after proc-sys.sh + net-sock.sh fix)

| Workload | Run 1 | Run 2 | Run 3 | Status |
|----------|-------|-------|-------|--------|
| probe.sh | identical | identical | identical | PASS |
| fs-ops.sh | identical | identical | identical | PASS |
| proc-sys.sh | identical | identical | identical | PASS |
| mem-ops.sh | identical | identical | identical | PASS |
| proc-fork.sh | identical | identical | identical | PASS |
| net-sock.sh | identical | identical | identical | PASS |

**6/6 workloads pass consistently.**

#### Cross-kernel differential test (v0.1.3, with LTS modules installed)

**Kernels:** `7.3.6-11-omarchy` (A) vs `6.18.66-1-lts` (B)

| Workload | Verdict | Behavioral | Structural | Noise filtered |
|----------|---------|------------|------------|----------------|
| probe.sh | different | 0 | 1 (uname output) | 125 |
| fs-ops.sh | identical | 0 | 0 | 125 |
| proc-sys.sh | identical | 0 | 0 | 125 |
| mem-ops.sh | identical | 0 | 0 | 125 |
| proc-fork.sh | identical | 0 | 0 | 125 |
| net-sock.sh | **different** | **3** | 2 | 125 |

**Real regression caught:** `recvmsg` on netlink sockets returns different
payload sizes between kernel 7.3 and 6.18 (816/40 bytes vs 1120 bytes).
This is a genuine contract change in the netlink interface — the same
query returns differently sized responses depending on kernel version.
This is exactly the class of semantic difference kernmirror exists to detect.

#### Commands used

```bash
# Extract kernel from UKI
sudo objcopy -O binary --only-section=.linux \
  /boot/EFI/Linux/omarchy_linux-omarchy.efi ./vmlinuz-test

# Run all workloads
for w in examples/probe.sh examples/fs-ops.sh examples/proc-sys.sh \
         examples/mem-ops.sh examples/proc-fork.sh; do
  ./kernmirror compare --kernel-a ./vmlinuz-test --kernel-b ./vmlinuz-test \
    --workload "$w" --format json --timeout 120
done
```

#### Normalizer adjustments made during validation

1. **Parser**: Made timestamp optional in all strace regexes (strace `-f` without `-t` omits timestamps)
2. **PIDs in returns**: `clone`, `wait4`, `fork` return values zeroed (different PIDs per boot)
3. **ASLR addresses**: `mmap`, `brk` return values zeroed; large decimal addresses normalized
4. **Random data**: `getrandom` buffer contents normalized to `<data>`
5. **Time structs**: `gettimeofday`, `clock_gettime` struct args replaced with `<time>`
6. **Resource limits**: `rlim_cur`/`rlim_max` values normalized
7. **Temp files**: `/tmp/tmp.XXX` and `/tmp/XXXXXX` paths normalized
8. **Buffer contents**: Truncated string buffers in `read`/`write` normalized to `<buf>`
9. **Byte counts**: Buffer length args normalized to `<len>` for read/write
10. **Fd returns**: `openat`, `socket`, `dup` return values zeroed (fd numbers vary)
11. **Scheduling noise**: `set_robust_list`, `futex`, `rseq`, `arch_prctl` skipped entirely
12. **Dmesg noise**: Memory stats, audit timestamps, clocksource/TSC warnings filtered
13. **Count tolerance**: Same-OpKey count mismatches filtered when return/errno pattern matches

#### Additional normalizer adjustments (proc-sys.sh + net-sock.sh fix)

14. **Pipe elimination**: Replaced `cat | head` with `head` directly in proc-sys.sh and net-sock.sh
15. **Netlink PIDs**: `nl_pid=` values normalized (vary per boot)
16. **Network buffers**: `recvmsg`, `sendmsg`, `recvfrom`, `sendto` added to nondeterministic buffer list

#### v0.1.3 — Diff engine improvements

17. **Two-pass diff**: Pass 1 matches exact OpKey; pass 2 coarse-matches unmatched events by syscall name + return/errno to absorb structural noise (different buffer sizes, library paths)
18. **Severity classification**: `high` (behavioral — error returns) vs `low` (structural — same return, different args)
19. **Dmesg info filtering**: Info-level dmesg diffs filtered as noise for cross-kernel comparison (boot messages always differ between kernels)

Final same-kernel control (v0.1.3): 6/6 workloads pass consistently.

#### v0.1.4 — Audit fixes

20. **Severity round-trip**: Added `UnmarshalJSON` so JSON reports can be deserialized back into Go structs without corrupting severity classification
21. **DmesgDiff counts**: Removed `omitempty` from `count_a`/`count_b` — zero is a valid value
22. **MCP version**: Server version now derived from `debug.ReadBuildInfo` instead of a hardcoded string
23. **Dmesg parse errors**: `compare.Run` now returns dmesg parse errors instead of silently discarding them
24. **Bracket parsing**: `splitArgs` now tracks `[`/`]` depth for correct argument splitting in syscalls with array args (e.g., `sendmsg`)

Final same-kernel control (v0.1.4): 6/6 workloads pass consistently.

### 2026-12-30: parser fix for padded short syscalls

strace pads short calls with spaces before `=`. The parser required exactly one
space, so those calls were silently dropped from every trace. After the fix, on
the same hardware:

- Same-kernel control test: 6/6 workloads identical, 2 consecutive runs.
- Cross-kernel (`7.3.6-11-omarchy` vs `6.18.66-1-lts`): `net-sock.sh` still
  reports 3 behavioral and 2 structural differences.
- `probe.sh` is now `identical`. Its earlier "1 structural (uname output)" was
  caused by this bug: the LTS `write(1, "6.18.66-1-lts\n", 14)` line was padded
  and dropped, so only one side was seen. Text-only output changes with the same
  syscall and error result are filtered as noise by design.
