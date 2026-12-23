#!/usr/bin/env bash
# Build (on first use) and run the native C++ simdjson benchmark.
#
# simdjson is pinned to v5.5.0. The single-header release is downloaded into
# .cache/ on demand so the repository does not need to track ~15 MB of
# generated third-party source.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BENCH_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
SIMDJSON_VERSION="${SIMDJSON_VERSION:-5.5.0}"
CACHE_DIR="${SCRIPT_DIR}/.cache/simdjson-v${SIMDJSON_VERSION}"
BUILD_DIR="${SCRIPT_DIR}/build"
BINARY="${BUILD_DIR}/simdjson_bench"
CXX="${CXX:-clang++}"
CXXFLAGS="${CXXFLAGS:--O3 -std=c++17 -march=native -DNDEBUG -DSIMDJSON_EXCEPTIONS=0}"

if [[ ! -f "${CACHE_DIR}/simdjson.h" || ! -f "${CACHE_DIR}/simdjson.cpp" ]]; then
  mkdir -p "${CACHE_DIR}"
  archive="${CACHE_DIR}/singleheader.zip"
  curl -fsSL \
    "https://github.com/simdjson/simdjson/releases/download/v${SIMDJSON_VERSION}/singleheader.zip" \
    -o "${archive}"
  unzip -oq "${archive}" -d "${CACHE_DIR}"
  rm -f "${archive}"
fi

mkdir -p "${BUILD_DIR}"
if [[ ! -x "${BINARY}" || "${SCRIPT_DIR}/main.cpp" -nt "${BINARY}" ||
      "${CACHE_DIR}/simdjson.h" -nt "${BINARY}" ||
      "${CACHE_DIR}/simdjson.cpp" -nt "${BINARY}" ]]; then
  # shellcheck disable=SC2086
  "${CXX}" ${CXXFLAGS} -I "${CACHE_DIR}" "${SCRIPT_DIR}/main.cpp" \
    "${CACHE_DIR}/simdjson.cpp" -o "${BINARY}"
fi

DATA_DIR="${BENCH_ROOT}/internal/benchdata/data"
exec "${BINARY}" \
  --all-types "${DATA_DIR}/AllTypes.json" \
  --value-types "${DATA_DIR}/ValueTypes.json" \
  "$@"
