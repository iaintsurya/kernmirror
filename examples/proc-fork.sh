#!/bin/sh
# Workload: process creation (fork, exec, wait)
set -e
# fork+exec via subshell
(echo "child 1" > /dev/null)
(echo "child 2" > /dev/null)
# exec a simple command
/bin/true
# wait is implicit in sequential execution
echo "proc-fork done"
