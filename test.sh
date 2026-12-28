#!/bin/sh
# Runs the package's tests with coverage: ./test.sh [binx test arguments]
#
# Every line must run (100%). tests/data/yaml-test-suite holds the official
# YAML test suite (tools/suite.py packs it); tests/fuzz_test.bx damages its texts.
set -eu
cd "$(dirname "$0")"

binx test --coverage --min 100 "$@"
