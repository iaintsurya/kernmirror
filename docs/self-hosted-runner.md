# Setting Up a Self-Hosted KVM Runner

kernmirror's integration tests require KVM and virtme-ng, which are not
available on GitHub-hosted runners. This guide explains how to set up a
self-hosted runner for integration tests.

## Requirements

- Linux host with KVM support (`/dev/kvm` must exist)
- QEMU installed (`qemu-system-x86_64`)
- virtme-ng installed (`pip install virtme-ng`)
- strace installed
- A kernel image at `/boot/vmlinuz-linux` (or adjust the workflow)
- GitHub Actions runner installed and registered

## Setup on Arch Linux

```bash
# Install dependencies
sudo pacman -S qemu-full strace

# Install virtme-ng
pip install virtme-ng

# Verify KVM
ls -la /dev/kvm
vng --version

# Install GitHub Actions runner
# Follow: https://github.com/iaintsurya/kernmirror/settings/actions/runners/new
mkdir actions-runner && cd actions-runner
# ... follow GitHub's instructions for your architecture
```

## Running the workflow

The integration workflow triggers on:

1. **Manual dispatch:** Go to Actions → "Integration Tests (KVM)" → Run workflow
2. **PR label:** Add the `run-integration` label to a pull request

## Security notes

- The runner executes workload scripts inside a VM (virtme-ng uses QEMU).
  The host filesystem is mounted read-only via copy-on-write.
- Do not run untrusted workloads — the VM has access to the host filesystem.
- The runner should be on a dedicated machine or at minimum a user with
  limited privileges.
