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
| proc-sys.sh | different (2 diffs) | different (1 diff) | identical | FLAKY |
| mem-ops.sh | identical | identical (1 noise) | identical | PASS |
| proc-fork.sh | identical | identical | identical | PASS |

**Overall: 4/5 workloads pass consistently. proc-sys.sh is flaky due to `cat | head` pipe scheduling nondeterminism.**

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

#### Known limitation

`proc-sys.sh` uses `cat /proc/cpuinfo | head -20`, which creates a pipe. The pipe's scheduling is nondeterministic — `cat` may issue a different number of `openat`/`read`/`write` calls before `head` closes the pipe. Workloads that avoid pipes are more reliable for differential testing.
