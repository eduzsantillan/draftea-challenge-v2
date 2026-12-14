#!/bin/sh
# Non-mutating preflight; never generates notes or transcripts.
set -eu
cd "$(dirname "$0")/.."
status=0
missing() { printf 'PENDING: %s\n' "$1"; status=1; }

for file in README.md docs/assumptions.md docs/architecture.md docs/data-and-events.md docs/operations.md ai/notes.md; do
    [ -s "$file" ] || missing "$file"
done
count=0
for file in docs/decisions/*.md; do
    [ -f "$file" ] || continue
    [ -s "$file" ] || missing "$file"
    count=$((count + 1))
done
if [ "$count" -lt 5 ] || [ "$count" -gt 8 ]; then
    missing "5–8 decision records (found $count)"
fi
[ -s specs/implementation.md ] || missing "specs/implementation.md"
[ -n "$(find ai/transcripts -type f ! -name '.*' -size +0c -print)" ] || missing "original transcript exports"
printf '%s\n' 'Manual checks: page limits, diagrams, content and export completeness (specs/submission.md).'
exit "$status"
