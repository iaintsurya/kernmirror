#!/bin/sh
# Workload: network namespace and socket creation
# Uses unshare if available; falls back to basic socket ops.
set -e
if command -v unshare >/dev/null 2>&1; then
  unshare --net -- sh -c '
    ip link show lo 2>/dev/null || true
    cat /proc/net/tcp 2>/dev/null | head -5 || true
  '
fi
# Basic socket: connect to a closed port and observe ECONNREFUSED
(echo "" | nc -w1 127.0.0.1 1 2>/dev/null) || true
echo "net-sock done"
