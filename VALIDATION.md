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
  --kernel-a /boot/vmlinuz-linux \
  --kernel-b /boot/vmlinuz-linux \
  --workload ./examples/probe.sh \
  --format json \
  --timeout 60
```

Expected: verdict `"identical"`, exit code 0.

## Results

> **No validation has been run yet.** This section must be filled in on
> real hardware with KVM and virtme-ng before v0.1.0 can be considered
> validated.

<!--
Template for recording results:

### YYYY-MM-DD — <your name>

- **Kernel:** `uname -r` output
- **Hardware:** CPU model, RAM
- **Command:**
  ```
  ./kernmirror compare --kernel-a /boot/vmlinuz-linux --kernel-b /boot/vmlinuz-linux --workload ./examples/probe.sh --format json --timeout 60
  ```
- **Verdict:** identical / different
- **Exit code:** 0 / 1
- **Notes:** (any observations, warnings, normalizer adjustments needed)
-->
