#!/bin/sh
# Workload: /proc and /sys reads
set -e
cat /proc/version
cat /proc/cpuinfo | head -20
cat /proc/meminfo | head -10
cat /proc/self/status | head -10
ls /sys/class/net/ 2>/dev/null || true
echo "proc-sys done"
