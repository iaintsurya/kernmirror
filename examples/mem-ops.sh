#!/bin/sh
# Workload: memory management (mmap, brk via allocations)
set -e
# dd uses read/write which exercises mmap internally
dd if=/dev/zero of=/dev/null bs=4096 count=100 2>/dev/null
# Python one-liner to exercise mmap if available
if command -v python3 >/dev/null 2>&1; then
  python3 -I -c "
import mmap, os, tempfile
fd = os.open(tempfile.mktemp(), os.O_RDWR | os.O_CREAT)
os.write(fd, b'x' * 4096)
m = mmap.mmap(fd, 4096)
m.read(4096)
m.close()
os.close(fd)
print('mmap ok')
"
fi
echo "mem-ops done"
