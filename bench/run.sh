#!/bin/sh
# Runs the three benchmarks three times, taking turns: bench/run.sh
# The README has the best of the three.
set -eu
cd "$(dirname "$0")/.."

python3 bench/make_input.py
(cd bench/rust && cargo build --release --quiet)

for turn in 1 2 3; do
  echo "== turn $turn"
  binx bench bench/yaml_bench.bx
  (cd bench/go && go test -bench . -benchtime 1s | grep Benchmark)
  bench/rust/target/release/yamlbench
done
