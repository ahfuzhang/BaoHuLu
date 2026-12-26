#!/usr/bin/env bash
# Build (release, LTO) and run the Rust JSON/Protobuf benchmarks.
#
# Libraries: sonic-rs, simd-json (JSON, serde) and prost, quick-protobuf
# (Protobuf, generated from ../proto/bench.proto by build.rs; needs protoc).
# Versions are pinned by Cargo.lock. Output: one JSON line per sample on stdout.
#
#   ./rust/run.sh --samples 3 --duration-ms 1000 [--libs sonic_rs,prost] [--filter AllTypes]
#
# RUSTFLAGS defaults to `-C target-cpu=native` (same intent as -march=native for
# the C++ simdjson runner; sonic-rs only enables its x86 SIMD paths with it).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BENCH_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
export RUSTFLAGS="${RUSTFLAGS:--C target-cpu=native}"
CARGO="${CARGO:-cargo}"

cd "${SCRIPT_DIR}"
# Build output goes to stderr so stdout stays machine-readable.
"${CARGO}" build --release --locked --quiet 1>&2

exec "${SCRIPT_DIR}/target/release/baohulu-rust-bench" \
  --data-dir "${BENCH_ROOT}/internal/benchdata/data" \
  "$@"
