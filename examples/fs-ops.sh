#!/bin/sh
# Workload: filesystem operations (open, stat, read, write, unlink)
set -e
TMPDIR=$(mktemp -d)
echo "hello kernmirror" > "$TMPDIR/test.txt"
stat "$TMPDIR/test.txt"
cat "$TMPDIR/test.txt"
cp "$TMPDIR/test.txt" "$TMPDIR/copy.txt"
ls -la "$TMPDIR"
rm "$TMPDIR/test.txt" "$TMPDIR/copy.txt"
rmdir "$TMPDIR"
echo "fs-ops done"
