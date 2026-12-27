#!/bin/sh
# Workload: /proc and /sys reads
set -e
cat /proc/version
head -20 /proc/cpuinfo
head -10 /proc/meminfo
head -10 /proc/self/status
ls /sys/class/net/ 2>/dev/null || true
echo "proc-sys done"
