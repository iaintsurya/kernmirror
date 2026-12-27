#!/bin/bash
# Integration test for kernmirror.
# Requires: Linux, KVM, virtme-ng, strace, a built kernmirror binary.
#
# Usage: ./scripts/integration-test.sh [kernel-image]
# Default kernel image: /boot/vmlinuz-linux
set -euo pipefail

KERNEL="${1:-/boot/vmlinuz-linux}"
KERNMIRROR="./kernmirror"
WORKLOAD="./examples/probe.sh"

red()   { printf '\033[1;31m%s\033[0m\n' "$*"; }
green() { printf '\033[1;32m%s\033[0m\n' "$*"; }

fail() { red "FAIL: $1"; exit 1; }
pass() { green "PASS: $1"; }

# --- Preflight ---

[ -f "$KERNMIRROR" ] || fail "binary not found: $KERNMIRROR (run 'go build ./cmd/kernmirror' first)"
[ -f "$KERNEL" ]     || fail "kernel not found: $KERNEL"
[ -f "$WORKLOAD" ]   || fail "workload not found: $WORKLOAD"
[ -e /dev/kvm ]      || fail "/dev/kvm not available"
command -v vng >/dev/null    || fail "vng not on PATH (pip install virtme-ng)"
command -v strace >/dev/null || fail "strace not on PATH"

echo "Kernel:   $KERNEL"
echo "Workload: $WORKLOAD"
echo ""

# --- Test 1: Same-kernel control (THE critical test) ---
# Comparing a kernel to itself must produce verdict "identical".

echo "--- Test 1: same-kernel control ---"
OUTPUT=$("$KERNMIRROR" compare \
  --kernel-a "$KERNEL" \
  --kernel-b "$KERNEL" \
  --workload "$WORKLOAD" \
  --format json \
  --timeout 60 2>/dev/null) || true

VERDICT=$(echo "$OUTPUT" | python3 -I -c "import sys,json; print(json.load(sys.stdin)['verdict'])" 2>/dev/null || echo "parse_error")

if [ "$VERDICT" = "identical" ]; then
  pass "same-kernel control: verdict is 'identical'"
else
  red "same-kernel control FAILED — verdict: $VERDICT"
  echo "Full output:"
  echo "$OUTPUT"
  echo ""
  red "The normalizer is not stripping all nondeterminism."
  red "This is the most important test. Fix the normalizer before anything else."
  exit 1
fi

# --- Test 2: JSON output is valid ---

echo "--- Test 2: JSON validity ---"
echo "$OUTPUT" | python3 -I -c "import sys,json; json.load(sys.stdin)" 2>/dev/null
if [ $? -eq 0 ]; then
  pass "JSON output parses correctly"
else
  fail "JSON output is not valid JSON"
fi

# --- Test 3: Text output produces something ---

echo "--- Test 3: text output ---"
TEXT_OUTPUT=$("$KERNMIRROR" compare \
  --kernel-a "$KERNEL" \
  --kernel-b "$KERNEL" \
  --workload "$WORKLOAD" \
  --format text \
  --timeout 60 2>&1) || true

if echo "$TEXT_OUTPUT" | grep -q "Verdict:"; then
  pass "text output contains Verdict line"
else
  fail "text output missing Verdict line"
fi

echo ""
green "All integration tests passed."
