# Security Policy

## Threat model

kernmirror runs user-supplied workload scripts inside QEMU/KVM virtual machines via virtme-ng. The security boundary is the VM:

- **Workload isolation**: workloads execute inside a QEMU VM, not on the host directly. The VM uses a copy-on-write view of the host filesystem (read-only by default in virtme-ng).
- **No network by default**: VMs boot without network access unless the workload or virtme-ng flags explicitly enable it.
- **Trusted kernel images**: kernmirror boots whatever kernel image you give it. A malicious kernel image could attempt VM escape — only use kernel images you trust.
- **Trusted workloads**: the workload script runs as root inside the VM. It has full control within the VM boundary. Only run workloads you trust.

### What kernmirror does NOT protect against

- **VM escape exploits**: if the kernel image exploits a QEMU vulnerability, the host is at risk. This is a QEMU/KVM concern, not specific to kernmirror.
- **Malicious kernel images**: kernmirror does not validate or sandbox the kernel binary. It executes whatever you give it.
- **Host resource exhaustion**: a workload can consume CPU and memory within VM limits, and strace output can be large.

### Recommendations

- Run kernmirror on dedicated test infrastructure, not production hosts
- Use kernel images from trusted sources (official distro packages, your own builds)
- Review workload scripts before running them
- Set reasonable `--timeout` values to prevent runaway VMs

## Reporting vulnerabilities

If you discover a security vulnerability in kernmirror, please report it responsibly:

1. **Do not** open a public issue
2. Email **surya.srini09@gmail.com** with:
   - Description of the vulnerability
   - Steps to reproduce
   - Potential impact
3. You will receive a response within 72 hours

We will coordinate disclosure and credit you in the fix (unless you prefer anonymity).

## Supported versions

| Version | Supported |
|---|---|
| Latest release | Yes |
| Older releases | No |

kernmirror is pre-1.0 software. We recommend always using the latest release.
