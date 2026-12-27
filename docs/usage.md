# Usage Guide

## Installation

### From source (requires Go 1.23+)

```bash
go install github.com/iaintsurya/kernmirror/cmd/kernmirror@latest
```

### From release binary

Download the latest binary from [GitHub Releases](https://github.com/iaintsurya/kernmirror/releases) and place it on your PATH.

### Verify installation

```bash
kernmirror version
```

## Prerequisites

kernmirror requires three external tools at runtime:

### 1. KVM

Your Linux host must have KVM enabled:

```bash
ls /dev/kvm
# Should show /dev/kvm

# If not, check that virtualization is enabled in BIOS/UEFI
# and that the kvm module is loaded:
lsmod | grep kvm
```

### 2. virtme-ng

```bash
pip install virtme-ng

# Verify
vng --version
```

### 3. strace

```bash
# Arch
sudo pacman -S strace

# Debian/Ubuntu
sudo apt install strace

# Fedora
sudo dnf install strace
```

## Obtaining kernel images

kernmirror works with vmlinuz (bzImage) files. Common sources:

```bash
# Your running kernel
cp /boot/vmlinuz-linux ./vmlinuz-current

# A specific distro package (Arch)
sudo pacman -S linux-lts
cp /boot/vmlinuz-linux-lts ./vmlinuz-lts

# From a kernel build
make -j$(nproc) bzImage
cp arch/x86/boot/bzImage ./vmlinuz-custom
```

## Commands

### `kernmirror compare`

The core command. Boots two kernels, runs a workload in both, and diffs the behavior.

```bash
kernmirror compare \
  --kernel-a <path>     \  # First kernel image (vmlinuz)
  --kernel-b <path>     \  # Second kernel image (vmlinuz)
  --workload <path>     \  # Workload script
  --format <text|json>  \  # Output format (default: text)
  --allowlist <path>    \  # YAML allowlist file (optional)
  --timeout <seconds>      # Per-VM timeout (default: 120)
```

**Text output** goes to stderr; **JSON output** goes to stdout. This means you can pipe JSON to `jq` while still seeing the human summary:

```bash
kernmirror compare --kernel-a a --kernel-b b --workload w --format json | jq '.verdict'
```

### `kernmirror mcp`

Starts an MCP server on stdio. Use this to integrate kernmirror with AI agents.

The server exposes one tool: `compare_kernels` with parameters:
- `kernel_a` (string, required): path to first kernel
- `kernel_b` (string, required): path to second kernel
- `workload` (string, required): path to workload script
- `allowlist` (string, optional): path to YAML allowlist
- `timeout` (number, optional): timeout in seconds

### `kernmirror version`

Prints the version string.

## Writing workloads

A workload is any executable that exercises the kernel behavior you want to compare. Guidelines:

1. **Keep it focused.** Fewer syscalls = cleaner diff. A workload that does one thing well is better than one that does everything.

2. **Make it deterministic.** Avoid:
   - Random number generation
   - Time-dependent operations (sleep, polling)
   - Operations that depend on network state
   - Multi-threaded workloads (unless that's what you're testing)

3. **Use `set -e`.** Fail fast on errors so you don't get partial traces.

4. **Print a marker.** Echo something at the end so you know the workload completed.

### Example: file operations

```bash
#!/bin/sh
set -e
mkdir -p /tmp/km-test
echo "test data" > /tmp/km-test/file
cat /tmp/km-test/file
stat /tmp/km-test/file
rm -rf /tmp/km-test
echo "done"
```

### Example: /proc behavior

```bash
#!/bin/sh
set -e
cat /proc/version
cat /proc/meminfo | head -5
ls /proc/sys/kernel/
cat /proc/sys/kernel/hostname
echo "done"
```

### Example: network syscalls (without network)

```bash
#!/bin/sh
set -e
# Test socket creation and error paths
python3 -c "
import socket
s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
try:
    s.connect(('127.0.0.1', 1))
except:
    pass
s.close()
"
echo "done"
```

## Allowlist format

```yaml
rules:
  - syscall: <name>       # Syscall to match (case-insensitive)
    field: <return|errno>  # Optional: only match if this field differs
    action: ignore         # Currently the only supported action
```

### Common allowlist entries

```yaml
rules:
  # Timing-dependent syscalls
  - syscall: clock_gettime
    action: ignore
  - syscall: gettimeofday
    action: ignore

  # PID/TID returns always differ between boots
  - syscall: getpid
    field: return
    action: ignore
  - syscall: gettid
    field: return
    action: ignore

  # Version string in uname changes between kernels
  - syscall: uname
    action: ignore
```

## CI integration

```yaml
# .github/workflows/kernel-diff.yml
name: Kernel behavior diff
on: [push]
jobs:
  diff:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: |
          sudo apt-get install -y strace qemu-system-x86
          pip install virtme-ng
          go install github.com/iaintsurya/kernmirror/cmd/kernmirror@latest
      - run: |
          kernmirror compare \
            --kernel-a ./kernels/baseline.vmlinuz \
            --kernel-b ./kernels/patched.vmlinuz \
            --workload ./tests/probe.sh \
            --format json \
            --allowlist ./allowlist.yaml \
            > report.json
      - uses: actions/upload-artifact@v4
        if: always()
        with:
          name: kernmirror-report
          path: report.json
```

Note: CI runners typically don't have KVM. You'll need self-hosted runners with KVM access, or a CI provider that supports nested virtualization.

## Troubleshooting

### "vng not found"

Install virtme-ng: `pip install virtme-ng`. Make sure the `vng` binary is on your PATH.

### "/dev/kvm not available"

KVM is not enabled. Check:
1. Virtualization is enabled in BIOS/UEFI
2. The kvm module is loaded: `sudo modprobe kvm_intel` or `sudo modprobe kvm_amd`
3. You have permission: `ls -la /dev/kvm` — your user may need to be in the `kvm` group

### "strace not found"

Install strace with your package manager.

### Large or noisy diffs

- Use an allowlist to suppress known-benign differences
- Simplify your workload to reduce the number of syscalls
- Check if the workload is deterministic — run it twice on the same kernel and verify the diff is empty

### Timeout errors

Increase `--timeout`. The default is 120 seconds, which is generous for most workloads. If a VM consistently times out, the kernel may be failing to boot — check that the kernel image is valid and compatible with your host architecture.
