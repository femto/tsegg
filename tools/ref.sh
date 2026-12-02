#!/bin/sh
# Fetches the TypeScript source tsegg ports into ts-ref/: microsoft/TypeScript
# at the commit below, only the Go compiler (tsc/), whose testdata/ holds the
# test cases and their baselines, and the schemas its generated code comes
# from (tools/scripts/tsc/). ts-ref/ is not committed; run this again after
# the commit changes.
set -eu

# TypeScript 7.1 beta (tag v7.1-beta), the commit tsrs ports too.
COMMIT=3e9236361fa97a9e6c685f4833ac457ae2d8c50a

cd "$(dirname "$0")/.."
if [ ! -d ts-ref/.git ]; then
    git init -q ts-ref
    git -C ts-ref remote add origin https://github.com/microsoft/TypeScript.git
fi
git -C ts-ref sparse-checkout set --no-cone /tsc/ /tools/scripts/tsc/ /LICENSE.txt /NOTICE.txt
git -C ts-ref fetch -q --depth 1 origin "$COMMIT"
git -C ts-ref checkout -q FETCH_HEAD
echo "ts-ref is TypeScript $(git -C ts-ref rev-parse --short HEAD)"
