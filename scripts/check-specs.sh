#!/usr/bin/env bash
# Fails on a spec grown past what is read: over MAX_LINES lines, or holding a block of code, which
# belongs to the code. The decision records are left out.
set -euo pipefail
cd "$(git -C "$(dirname "$0")" rev-parse --show-toplevel)"

MAX_LINES=700
CODE='^[[:space:]]*```(go|ts|typescript|js|javascript|vue|html|css|sql)([^a-z]|$)'

status=0
fail() {
    echo "check-specs: $1" >&2
    status=1
}

while IFS= read -r file; do
    lines=$(($(wc -l <"$file")))
    blocks=$(grep -cE "$CODE" "$file" || true)
    [ "$lines" -le "$MAX_LINES" ] || fail "$file has $lines lines, $MAX_LINES at most: cut what the code says, then split it"
    [ "$blocks" -eq 0 ] || fail "$file has $blocks blocks of code: say what it does, leave how to the code"
done < <(find spec -name '*.md' -not -path 'spec/adr/*' | sort)

exit "$status"
