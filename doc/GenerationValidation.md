English | [中文](./GenerationValidation_cn.md)

# Architecture Migration Validation (2026-10-12)

## Status and Baseline

**The main data-generation path has been migrated; the plan as a whole is not yet complete.** The necessary body changes to the general RPC handler still await a separate review; failures in the old codec are not mixed into the fixes for this mechanical split.

The workspace HEAD before implementation was `5ddaa30`. The old tool was built separately, and old/new outputs were placed in separate temporary directories without reusing the repository's build/. Environment: macOS arm64 / Apple M5, Go 1.27.0, .NET SDK 10.0.101; project targets remain go 1.23 / net10.0. Cross-machine and linux/amd64 were not measured in this round.

The original repository only had Demo.proto, which contains AllTypes, ValueTypes, map/repeated/recursion/enums/large tags/AsMap/AsArray/YAML/URL. `test/integration/testdata/AllTypes.proto` is a pinned copy of it with three generation switches added to the file header; when comparing source comment constants, the old tool also uses the same copy to avoid line-number differences.

## Results

| Validation | Result |
| --- | --- |
| Core/CLI/parser/template generation tests | Pass; includes strict configuration, path conflicts, protection of manual edits, recovery, forward references, unified service/RPC context |
| Static analysis and concurrency checks | go vet, race for CLI/core/parser, git diff --check pass |
| 16 switch combinations | 8 combinations per language generate successfully; combinations with project=on are actually compiled, including test-only / bench-only |
| Resource sources | Built-in/external outputs are byte-for-byte identical; running the built-in Go, C# and RPC bundles from outside the repository succeeds |
| Minimum Go toolchain | Go 1.23.12 repository tests and AllTypes plain generated module compile successfully; jsonv2 not required |
| AllTypes Go standalone module compilation | Pass; both plain and jsonv2 benchmark files compile |
| All AllTypes Go generated tests | At migration time 229 pass / 11 fail, the same failure set as the old version; on 2026-12-16, after fixing the test template and adding per-field round-trip tests, 337 pass / 0 fail (including subtests) |
| AllTypes C# main/test/benchmark projects | All build successfully; the GrpcGen project succeeds |
| All AllTypes C# generated tests | At migration time 158 pass / 3 fail, the same failure set as the old version; on 2026-12-16, after adding a repeated empty-message test, 159 pass / 3 fail, failure set unchanged |
| Go type and function AST | At migration time all old/new non-test types, functions and method bodies were identical (not just public signatures); since 2026-12-16 `ToProtobufVT` / `marshalToSizedBufferVT` were intentionally removed and `ToProtobuf` adjusted, and several codecs were fixed to make encoding/decoding symmetric (protobuf, Clone, YAML, URL Values, JSON; see CHANGE_LOG), so a new comparison will report these differences |
| C# type member and method syntax tokens | At migration time 372 items identical, ignoring file boundaries, whitespace, comments and using ordering. Since 2026-12-16 `ProtobufSize` for types containing repeated message was intentionally fixed, so a new comparison will report that difference |
| C# old/new JSON/Protobuf bidirectional cross-validation | AllTypes bounded recursion, single map entry, scalar/enum/bytes/repeated vectors pass |
| Google.Protobuf independent oracle | New encode → official parse/re-encode → new decode passes |
| Go/C# shared AllTypes vectors | Bidirectional JSON/Protobuf, Google.Protobuf re-encoding, Clone/Reset pass; historical defect in the unsigned high range listed separately |
| Lifetimes | After Clone, resetting the original reader and overwriting the original binary leaves the copy unchanged; the original generated tests continue to cover other reuse scenarios |
| Shapes small fixture | Forward references, map/repeated, recursion, skipping empty types, decimal; Go compilation and C# build pass. After the test template fix on 2026-12-16, the Go / C# generated tests with `@gen_test_code` enabled also all pass |
| RPC compatibility template | Generates with the unified engine; no claim that it compiles or that general business adaptation is complete |

The cross-validation vectors do not include null map values or explicitly empty recursive Wrappers: the old implementation normalizes them to default/absent messages through a protobuf round trip, so it cannot be required to preserve object presence. These are not new semantics introduced by this migration. Since 2026-12-16 Go preserves empty recursive messages (distinguished from nil), and nil messages in maps are uniformly encoded as empty messages across all formats; C# still has the old behavior.

### Retained Historical Failures

The 11 Go tests are `TestChildFromJSONScalarTypeError`, `TestAllTypesFromJSONScalarTypeError`, `TestAllTypesFromJSONMsgTypeError`, `TestAllTypesFromJSONMapTypeError`, `TestAllTypesFromJSONArrayTypeError`, `TestValueTypesFromJSONScalarTypeError`, `TestHelloRequestFromJSONMsgTypeError`, `TestHelloResponseFromJSONScalarTypeError`, `TestHelloResponseFromJSONMsgTypeError`, `TestSeriesFromJSONMapTypeError`, `TestSeriesFromJSONArrayTypeError`. These tests expect null to be reported as a type error, whereas the existing implementation accepts null.

Fixed on 2026-12-16: since v0.15.0 Go's `FromJSON` intentionally treats a null field value as a missing field and keeps the zero value, and C# behaves the same; it was the tests that were outdated. These cases in `message_test.go.tpl` now use genuinely wrong types (`{}` for scalars, `123` for message/map/repeated), and a new `Test<Message>FromJSONNullField` verifies field by field that null does not error and keeps the zero value. The implementation is unchanged; null array elements and null map values still produce errors.

The 3 C# tests are `ArrayTypeTests.FromJSON_InvalidInput_ReturnsError`, `AllTypesTests.YAMLRoundtrip_PreservesAllFields`, `AllTypesTests.YAMLRoundtrip_SpecialStrings_ThirdPartyValidated`. These tests were not deleted or skipped to produce an all-green result.

New cross-language boundary probing also uncovered old C# JSON defects: `uint64` map keys / `fixed64` values greater than Int64.MaxValue are converted to signed values, and JSON parsing of the high range of `uint32` / `fixed32` fails because it is parsed as int. Old and new bodies and behavior are identical, and protobuf decoding is still correct. The runner explicitly verifies and prints KNOWN BASELINE LIMITATION, and these values are not listed as supported in cross-language JSON. The regular interop vectors still cover all scalars, the 64-bit signed minimum / uint64 maximum, all AllTypes map keys, enums, bytes, Unicode/escapes, large tags and bounded recursion.

Go quotes 64-bit integers only when they exceed the JSON safe integer range, while C# always quotes them. Cross-language comparison normalizes the string/number representation only for five known 64-bit integer fields; same-language old/new comparison stays strict and does not relax general string fields. The unsigned upper-bound defect is not masked by this normalization.

## Go Same-machine Performance

The command filters AllTypes/ValueTypes JSON/Protobuf encode/decode, `-benchmem -benchtime=1s -count=1`, alternating old/new with 5 runs each; the table shows median ns/op. In the first 200ms measurement two items exceeded 5%; after re-measurement all are within the recommended threshold, and zero-allocation scenarios remain zero.

| Scenario | Old ns/op | New ns/op | Change | Old/New allocs/op |
| --- | ---: | ---: | ---: | ---: |
| AllTypes ToJSON | 86505 | 84286 | -2.57% | 0 / 0 |
| AllTypes FromJSON | 231504 | 241167 | +4.17% | 62 / 62 |
| AllTypes ToProtobuf | 66743 | 66577 | -0.25% | 0 / 0 |
| AllTypes FromProtobuf | 89110 | 89187 | +0.09% | 66 / 66 |
| ValueTypes ToJSON | 85.59 | 85.14 | -0.53% | 0 / 0 |
| ValueTypes FromJSON | 269.3 | 274.9 | +2.08% | 0 / 0 |
| ValueTypes ToProtobuf | 17.43 | 17.87 | +2.52% | 0 / 0 |
| ValueTypes FromProtobuf | 31.10 | 31.57 | +1.51% | 0 / 0 |

Go 1.27 is beyond the range supported by current Sonic optimizations, so the tool falls back to encoding/json; both sides use the same environment, the benchmarks selected above are Generated and Protobuf, and Sonic performance is not used for migration conclusions. At migration time the C# BenchmarkDotNet suite was only built, and no equivalent runtime performance statistics are claimed; on 2026-12-16, after fixing a stack overflow in the recursive sample, all 64 benchmarks of AllTypes.proto were actually run with `--job dry` (only to verify they execute, not as performance data).

## Generation Cost (independent of the runtime performance of the generated code)

Same AllTypes input, with test/benchmark/project all enabled, alternating old/new with 5 runs each; each run writes a fresh directory and includes process startup and disk writes. The initial measurement gave new Go/C# medians of 1222/950 ms; after discovering that the model was rebuilt for each output, a general, explicit file-level memo was added, and the read-only model is reused only in the new partials, without modifying old template blocks. Re-measurement:

| Target | Old median ms | New median ms | Old/New file count | Old/New total bytes |
| --- | ---: | ---: | ---: | ---: |
| Go | 61.52 | 590.16 | 13 / 115 | 527380 / 557719 |
| C# | 83.26 | 491.76 | 42 / 98 | 656228 / 690216 |

Raw samples for the new timings: Go 929.75/546.19/616.28/590.16/531.95 ms, C# 462.79/492.74/475.66/506.63/491.76 ms. File counts/byte totals exclude .hulu-* management files; the new timings include strict check, template computation, more files and transactional persistence, for which the old version has no equivalent full protection. **Generation is still significantly slower than the old version; this is not a "small increase" and needs further profiling/optimization or explicit acceptance. The ≤5% runtime result must not be used to mask this difference.** Comparable compile times / assembly sizes of the two versions' outputs have not been measured yet.

One additional `/usr/bin/time -p` run after caching: Go real/user/sys 0.53/0.05/0.04 seconds, C# 0.42/0.03/0.03 seconds. Wall-clock time is far higher than CPU time, indicating the remaining time cannot all be attributed to template computation; validation, file protection or synchronous writes must not be removed just to lower the numbers.

## Reproduction

```sh
make test
make generated-build
cd build/generated/golang
GOEXPERIMENT=jsonv2 go test ./...
GOEXPERIMENT=jsonv2 go test -run '^$' -bench 'Benchmark(ToJSON|FromJSON|ToProtobuf|FromProtobuf)_(AllTypes|ValueTypes)(_Generated)?$' -benchmem -benchtime=1s -count=5
```

The full Go generated tests should all pass; the full C# generated tests still report the 3 historical failures above. Run from the repository root:

```sh
dotnet test build/generated/csharp/Tests/AllTypes.Tests.csproj --nologo
dotnet build build/generated/csharp/Benchmarks/AllTypes.Benchmarks.csproj --nologo
```

The original baseline tool/output is stored locally at `/tmp/baohulu-migration.x42EWD/` (temporary files, not a permanent dependency). For long-term reproduction, build from a pinned old commit in a separate directory instead of rolling back the current workspace.

Go AST comparison: set `BAOHULU_BASELINE_GO` and `BAOHULU_MIGRATED_GO`, then run `go test ./test/integration -run TestGoBaselineDeclarations -v`. C# cross-validation:

```sh
dotnet run --project test/integration/csharp-contract/Contract.csproj \
  -p:GeneratedDir=/absolute/new-csharp -p:BaselineDir=/absolute/old-csharp \
  -- /absolute/old-csharp-from-AllTypes-fixture /absolute/new-csharp
```

The runner needs the new AllTypes.dll, the old Demo.dll, the matching QiWa.Common and the new benchmark's GrpcGen.dll. The old source directory for the syntax comparison must be generated from the same AllTypes.proto. Different assemblies are isolated with extern alias.

Shared vectors (run `make generated-build` first; the following are executed from the repository root):

```sh
(cd test/integration/go-contract && go run . write /tmp/hulu-vectors)
dotnet run --project test/integration/csharp-contract/Contract.csproj \
  -p:GeneratedDir="$PWD/build/generated/csharp" -p:BaselineDir=/absolute/old-csharp \
  -- --vectors /tmp/hulu-vectors
(cd test/integration/go-contract && go run . verify /tmp/hulu-vectors)
BAOHULU_BUILD_GENERATED=1 go test ./test/integration -run 'TestCapabilityMatrix|TestBuiltinExternalEquivalence' -v
# Run (not just compile) the Go tests generated from the three fixtures; Symmetry.proto covers all field shapes
BAOHULU_BUILD_GENERATED=1 go test ./test/integration -run TestGoRoundtripFixtures -v
GOTOOLCHAIN=go1.23.12 go test ./cmd/... ./internal/... ./dependencies/... ./templates/...
```

## Remaining Work / Review

1. **RPC D16 exception**: fix the nonexistent `req.Clone()`, remove the `rsp.Code/Message` assumption, move business logic into a separate hand-written partial callback, disambiguate service/method symbols, then compile against a real QiWa server. Currently this is only compatibility generation, not completed acceptance.
2. **Go repeated enum**: the old body treated it as a message, producing uncompilable code; the new template now reports an explicit error first. `RepeatedEnum.proto` pins this boundary; successful model parsing must not be taken as completed codec support.
3. **Go multi-proto YAML**: the old private comment constants are named by source line number and may collide across runs. The constant definitions and the bodies referencing them need to be changed; this D16 adaptation has not been done yet.
4. Generation time has increased significantly; although reduced by the file-level cache, it still needs further optimization or review and acceptance. Full C# performance, the linux/amd64/AOT matrix, and compile time / generated assembly size statistics are not done; the minimum Go 1.23.12 has been verified.

None of the issues above were hidden inside the new Go language adapter; changes to the related template bodies are paused, while the authorized and independent core, data templates, CLI, tests and documentation continue to be completed.
