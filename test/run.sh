#!/bin/sh
# Runs the tests in headless Chrome. Set CHROME to use another Chromium browser.
CHROME="${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
cd "$(dirname "$0")" || exit 1
profile=$(mktemp -d)
trap 'rm -rf "$profile"' EXIT
results=$("$CHROME" --headless=new --disable-gpu --user-data-dir="$profile" \
    --virtual-time-budget=2000 --dump-dom "file://$PWD/letter-head.html" 2>/dev/null \
    | grep -E '^(ok|FAILED) - ')
echo "$results"
# No results at all is a failure, too
[ -n "$results" ] && ! echo "$results" | grep -q '^FAILED'
