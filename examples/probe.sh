#!/bin/sh
# Simple example workload for kernmirror.
# Tests basic file operations and reports uname.
set -e
uname -r
cat /proc/version
ls /tmp
echo "probe done"
