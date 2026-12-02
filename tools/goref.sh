#!/bin/sh
# Runs tools/goref/NAME.go inside the TypeScript checkout (ts-ref/, from
# tools/ref.sh), where it may import tsc/internal packages, and writes what
# it prints to test/NAME.expected: what test/NAME.egg, the Egg port, must
# print too.
#
#   tools/goref.sh diagnostics
set -eu
cd "$(dirname "$0")/.."
name="$1"
dir="ts-ref/tsc/cmd/tseggref_$name"
mkdir -p "$dir"
cp "tools/goref/$name.go" "$dir/main.go"
(cd ts-ref/tsc && go run "./cmd/tseggref_$name") > "test/$name.expected"
rm -r "$dir"
echo "test/$name.expected: $(wc -l < "test/$name.expected") lines"
