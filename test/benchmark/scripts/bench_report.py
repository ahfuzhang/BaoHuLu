#!/usr/bin/env python3
"""Run the BaoHuLu serialization benchmarks and generate Markdown/SVG reports.

The script is intentionally dependency-free (Python 3 standard library only).
It runs each Go benchmark package with `go test -bench`, runs the native C++
simdjson binary, stores raw output plus a normalized JSON result file, and
renders one Markdown report per library plus a global report with SVG bar
charts.

Typical usage (from test/benchmark):

    python3 scripts/bench_report.py --benchtime 1s --count 3
    python3 scripts/bench_report.py --report-only
"""

from __future__ import annotations

import argparse
import json
import math
import os
import platform
import re
import shutil
import statistics
import subprocess
import sys
from dataclasses import dataclass
from datetime import datetime
from html import escape as html_escape
from pathlib import Path
from typing import Any


BENCH_ROOT = Path(__file__).resolve().parents[1]
DEFAULT_REPORTS_DIR = BENCH_ROOT / "reports"
REPORTS_DIR = DEFAULT_REPORTS_DIR
RAW_DIR = REPORTS_DIR / "raw"
CHARTS_DIR = REPORTS_DIR / "charts"
RESULTS_PATH = REPORTS_DIR / "results.json"
# Must match the default in simdjson/native/run.sh.
DEFAULT_CXXFLAGS = "-O3 -std=c++17 -march=native -DNDEBUG -DSIMDJSON_EXCEPTIONS=0"


def parse_cpu_list(spec: str) -> list[int]:
    """Parse a Linux cpu list such as `8-19` or `0,2,4-7`."""
    cpus: set[int] = set()
    for part in spec.split(","):
        part = part.strip()
        if not part:
            continue
        if "-" in part:
            lo, hi = part.split("-", 1)
            cpus.update(range(int(lo), int(hi) + 1))
        else:
            cpus.add(int(part))
    if not cpus:
        raise SystemExit(f"无法解析 --cpus={spec!r}")
    return sorted(cpus)


def format_cpu_list(cpus: list[int]) -> str:
    ranges: list[str] = []
    start = prev = None
    for cpu in sorted(cpus):
        if start is None:
            start = prev = cpu
        elif cpu == prev + 1:
            prev = cpu
        else:
            ranges.append(f"{start}-{prev}" if start != prev else str(start))
            start = prev = cpu
    if start is not None:
        ranges.append(f"{start}-{prev}" if start != prev else str(start))
    return ",".join(ranges)


def linux_hybrid_core_types() -> dict[str, list[int]]:
    """Return {"P-core": [...], "E-core": [...]} on Intel hybrid CPUs (else {})."""
    types: dict[str, list[int]] = {}
    for sysfs_name, label in (("cpu_core", "P-core"), ("cpu_atom", "E-core")):
        path = Path("/sys/devices") / sysfs_name / "cpus"
        try:
            types[label] = parse_cpu_list(path.read_text().strip())
        except (OSError, ValueError, SystemExit):
            continue
    return types


DATA_DIR = BENCH_ROOT / "internal" / "benchdata" / "data"


def configure_output_dir(output_dir: str | None) -> None:
    """Point all report/raw/chart output paths at the requested directory."""
    global REPORTS_DIR, RAW_DIR, CHARTS_DIR, RESULTS_PATH
    if not output_dir:
        REPORTS_DIR = DEFAULT_REPORTS_DIR
    else:
        path = Path(output_dir).expanduser()
        REPORTS_DIR = (path if path.is_absolute() else BENCH_ROOT / path).resolve()
    RAW_DIR = REPORTS_DIR / "raw"
    CHARTS_DIR = REPORTS_DIR / "charts"
    RESULTS_PATH = REPORTS_DIR / "results.json"


@dataclass(frozen=True)
class Metric:
    key: str
    label: str
    capability: str
    chart_id: str
    message: str
    format: str
    operation: str


@dataclass(frozen=True)
class CPUBinding:
    enabled: bool
    p_cores: int | None
    e_cores: int | None
    perflevel0_name: str
    perflevel1_name: str
    taskpolicy: str | None
    method: str


METRICS = [
    Metric("AllTypes_JSONEncode", "AllTypes JSON encode", "json_encode", "alltypes_json_encode", "AllTypes", "json", "encode"),
    Metric("AllTypes_JSONDecode", "AllTypes JSON decode", "json_decode", "alltypes_json_decode", "AllTypes", "json", "decode"),
    Metric("ValueTypes_JSONEncode", "ValueTypes JSON encode", "json_encode", "valuetypes_json_encode", "ValueTypes", "json", "encode"),
    Metric("ValueTypes_JSONDecode", "ValueTypes JSON decode", "json_decode", "valuetypes_json_decode", "ValueTypes", "json", "decode"),
    Metric("AllTypes_ProtobufEncode", "AllTypes Protobuf encode", "protobuf_encode", "alltypes_protobuf_encode", "AllTypes", "protobuf", "encode"),
    Metric("AllTypes_ProtobufDecode", "AllTypes Protobuf decode", "protobuf_decode", "alltypes_protobuf_decode", "AllTypes", "protobuf", "decode"),
    Metric("ValueTypes_ProtobufEncode", "ValueTypes Protobuf encode", "protobuf_encode", "valuetypes_protobuf_encode", "ValueTypes", "protobuf", "encode"),
    Metric("ValueTypes_ProtobufDecode", "ValueTypes Protobuf decode", "protobuf_decode", "valuetypes_protobuf_decode", "ValueTypes", "protobuf", "decode"),
]
METRIC_BY_KEY = {m.key: m for m in METRICS}

JSON_CAPS = {"json_encode": True, "json_decode": True, "protobuf_encode": False, "protobuf_decode": False}
PROTO_CAPS = {"json_encode": False, "json_decode": False, "protobuf_encode": True, "protobuf_decode": True}
BOTH_CAPS = {"json_encode": True, "json_decode": True, "protobuf_encode": True, "protobuf_decode": True}

LIBRARIES: list[dict[str, Any]] = [
    {
        "id": "baohulu",
        "name": "BaoHuLu",
        "chart_name": "BaoHuLu",
        "version": "local workspace (current checkout)",
        "language": "Go",
        "url": "https://github.com/ahfuzhang/BaoHuLu",
        "package": "./baohulu",
        "capabilities": BOTH_CAPS,
        "api": "生成代码：`ToJSON` / `FromJSON` / `ToProtobuf` / `FromProtobuf`，配合 `Readonly*` + `Reset()` 复用状态",
        "implementation": (
            "BaoHuLu 是 schema 驱动的 Go 代码生成器。JSON 编码直接向调用方 buffer append，"
            "不经过反射；JSON 解码使用内置的 `fastjson` parser/AST，并通过 `Readonly*` 对象复用 "
            "parser cache 以及 map/slice 的底层容量（`Reset()` 会释放 `strArena`，下次解码重新创建）。"
            "Protobuf 编码根据消息形状选择路径：不含 map/嵌套 message 的消息使用 backward-fill "
            "（`ToProtobufVT`），含 map/嵌套 message 的消息使用 forward append（`ToProtobufByAppend`）；"
            "Protobuf 解码同样使用 `Readonly*` 复用 parser cache 和 map/slice 容量，并在 `Reset()` 中清空 map。"
        ),
        "performance_notes": (
            "BaoHuLu 在 JSON 编码、AllTypes Protobuf 编码/解码上表现突出，尤其是 AllTypes Protobuf "
            "解码利用 `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache，把分配控制在 62 allocs/op"
            "（B/op 中约 60%–70% 来自每次 `Reset()` 后重建的字符串 arena），远低于通用生成器的数千次分配。"
            "在纯标量 ValueTypes 的 Protobuf 编码/解码上，生成代码的通用安全/兼容检查等固定开销"
            "仍使其略落后于 vtprotobuf/gogo。"
        ),
        "platform_overrides": {
            "linux/amd64": {
                "performance_notes": (
                    "BaoHuLu 在 JSON 编码和全部 4 个 Protobuf 维度上表现突出。AllTypes Protobuf 解码利用 "
                    "`Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache，把分配控制在 "
                    "{{allocs:baohulu:AllTypes_ProtobufDecode}} allocs/op，远低于通用生成器的数千次分配。"
                    "Protobuf 编码对 fixed32/fixed64/float/double 使用 `binary.LittleEndian.PutUint32/PutUint64`，"
                    "ValueTypes 编码为 {{ns:baohulu:ValueTypes_ProtobufEncode}} ns/op"
                    "（vtprotobuf {{ns:vtprotobuf:ValueTypes_ProtobufEncode}}、gogo {{ns:gogo_protobuf:ValueTypes_ProtobufEncode}} ns/op）。"
                    "`FromProtobuf` 内联了 tag 解析（1/2 字节 tag 快速路径，仅字段号 ≥ 2048 时回退到 `utils.ConsumeTag`）"
                    "和 varint 解码（单字节快速路径，局部变量累加），fixed 字段直接用 `binary.LittleEndian.Uint64/Uint32` 读取；"
                    "ValueTypes 解码为 {{ns:baohulu:ValueTypes_ProtobufDecode}} ns/op"
                    "（vtprotobuf {{ns:vtprotobuf:ValueTypes_ProtobufDecode}}、gogo {{ns:gogo_protobuf:ValueTypes_ProtobufDecode}} ns/op），"
                    "AllTypes 解码为 {{ns:baohulu:AllTypes_ProtobufDecode}} ns/op。"
                    "JSON 解码仍需先构建 `fastjson` AST，在 ValueTypes 这类小消息上落后于直接扫描写字段的库。"
                ),
            },
        },
    },
    {
        "id": "encoding_json",
        "name": "encoding/json",
        "chart_name": "encoding/json",
        "version": "Go stdlib (Go 1.27.5)",
        "language": "Go",
        "url": "https://pkg.go.dev/encoding/json",
        "package": "./encoding_json",
        "capabilities": JSON_CAPS,
        "api": "`json.Marshal` / `json.Unmarshal`",
        "implementation": (
            "Go 标准库反射式 JSON 编解码器。通过 `reflect` 遍历结构体字段，map 编码按 key 排序，"
            "解码时动态创建 map/slice/指针，并保留标准库兼容语义（例如 HTML 转义和 `omitempty`）。"
        ),
        "performance_notes": (
            "通用反射路径在 AllTypes 的 15 个 map、101 项 map/slice 和嵌套消息上产生大量分配"
            "（编码约 3,879 allocs/op，解码约 1,966 allocs/op），因此吞吐显著低于代码生成/专用扫描器方案。"
        ),
    },
    {
        "id": "encoding_json_v2",
        "name": "encoding/json/v2",
        "chart_name": "encoding/json/v2",
        "version": "Go stdlib (Go 1.27.5)",
        "language": "Go",
        "url": "https://pkg.go.dev/encoding/json/v2",
        "package": "./encoding_json_v2",
        "capabilities": JSON_CAPS,
        "api": "`jsonv2.Marshal` / `jsonv2.Unmarshal`",
        "implementation": (
            "Go 标准库下一代 JSON API（`encoding/json/v2`）。在 Go 1.27.5 中默认启用；相比 v1 "
            "重新设计了编码/解码管线，但在本 benchmark 中仍使用通用反射路径，并对 map 做确定性排序。"
        ),
        "performance_notes": (
            "AllTypes 编码比 encoding/json v1 快很多，但仍有约 89 allocs/op 和 ~135 KB/op；"
            "AllTypes 解码仍约 1,966 allocs/op。ValueTypes 只含标量，固定反射开销占比高，"
            "与 BaoHuLu 的直接生成代码仍有差距。"
        ),
    },
    {
        "id": "sonic",
        "name": "bytedance/sonic",
        "chart_name": "bytedance/sonic",
        "version": "v1.16.0",
        "language": "Go",
        "url": "https://github.com/bytedance/sonic",
        "package": "./sonic",
        "capabilities": JSON_CAPS,
        "api": "`sonic.Marshal` / `sonic.Unmarshal`",
        "implementation": (
            "字节跳动开源的高性能 JSON 库，使用 JIT（amd64）或汇编/反射缓存（arm64）加速字段查找。"
            "本 benchmark 使用顶层 `Marshal`/`Unmarshal` 默认配置，不启用需要额外兼容性取舍的选项。"
        ),
        "performance_notes": (
            "AllTypes 解码略快于 BaoHuLu（本次约 1.01×），说明其 arm64 原生汇编/优化解码路径对复杂结构有效；"
            "但 AllTypes 编码仍走通用反射路径并产生约 46 allocs/op，因此编码明显慢于 BaoHuLu 的生成代码。"
            "同时 sonic 的 AllTypes 解码分配明显高于 BaoHuLu（约 1,105 vs 62 allocs/op），复用场景下差距更大。"
        ),
        "why_faster": {
            "AllTypes_JSONDecode": (
                "bytedance/sonic v1.16.0 在 arm64 上启用了原生汇编/优化 decoder（Go 1.20+），"
                "对字符串扫描、字段匹配和常见标量/集合类型直接写入目标结构体，不需要像 BaoHuLu 的 "
                "`fastjson` 路径那样先构建完整 AST 再第二次访问字段。虽然 sonic 仍为 map/slice 分配较多"
                "内存（约 1,105 allocs/op，而 BaoHuLu 约 62 allocs/op），但解析阶段本身更快，因此 "
                "AllTypes JSON decode 略快约 1%；BaoHuLu 在 JSON encode 和内存复用上仍明显占优。"
            ),
        },
        "platform_overrides": {
            "linux/amd64": {
                "performance_notes": (
                    "amd64 上 sonic 启用 JIT 编解码器，表现与 arm64 明显不同：AllTypes 编码为 BaoHuLu 的 "
                    "{{ratio:sonic:AllTypes_JSONEncode}}（M5/arm64 上约 0.39×），但 `sonic.Marshal` 每次返回新 buffer，"
                    "仍有 {{allocs:sonic:AllTypes_JSONEncode}} allocs/op、~{{kb:sonic:AllTypes_JSONEncode}}/op；"
                    "AllTypes 解码为 BaoHuLu 的 {{ratio:sonic:AllTypes_JSONDecode}}（M5/arm64 上约 1.02×），分配 "
                    "{{allocs:sonic:AllTypes_JSONDecode}} allocs/op、~{{kb:sonic:AllTypes_JSONDecode}}/op"
                    "（BaoHuLu 为 {{allocs:baohulu:AllTypes_JSONDecode}} allocs/op）。"
                    "ValueTypes 解码为 {{ratio:sonic:ValueTypes_JSONDecode}}，ValueTypes 编码为 {{ratio:sonic:ValueTypes_JSONEncode}}。"
                ),
                "why_faster": {},
            },
        },
    },
    {
        "id": "goccy_go_json",
        "name": "goccy/go-json",
        "chart_name": "goccy/go-json",
        "version": "v0.12.0",
        "language": "Go",
        "url": "https://github.com/goccy/go-json",
        "package": "./goccy_go_json",
        "capabilities": JSON_CAPS,
        "api": "`goccyjson.Marshal` / `goccyjson.Unmarshal`",
        "implementation": (
            "兼容 `encoding/json` 语义的反射式 JSON 库，通过反射缓存和针对常见类型的快速解码路径"
            "减少接口调用和分配。对简单标量结构体有很好的内联/零分配表现。"
        ),
        "performance_notes": (
            "ValueTypes 解码是 goccy 的强项：14 个标量字段可以直接扫描写入，0 allocs/op，快于 BaoHuLu "
            "先构建 `fastjson` AST 再访问字段的路径。但 AllTypes 的 15 个 map、嵌套对象和大量 key "
            "仍需要约 2,521 allocs/op，复杂结构优势不如 BaoHuLu。"
        ),
        "why_faster": {
            "ValueTypes_JSONDecode": (
                "goccy/go-json 对 14 个标量字段的简单结构体走直接字节扫描/反射缓存路径，"
                "不需要像 BaoHuLu 那样先把整个 JSON 解析成 `fastjson` 的 Value/Object 缓存再第二遍 "
                "`Object.Visit` 写字段；同时该用例 0 allocs/op，固定开销更低。"
            ),
        },
    },
    {
        "id": "json_iterator",
        "name": "json-iterator/go",
        "chart_name": "json-iterator/go",
        "version": "v1.1.12",
        "language": "Go",
        "url": "https://github.com/json-iterator/go",
        "package": "./json_iterator",
        "capabilities": JSON_CAPS,
        "api": "`jsoniter.Marshal` / `jsoniter.Unmarshal`（默认 ConfigDefault）",
        "implementation": (
            "通过运行时生成/缓存的反射解码器加速字段访问的 JSON 库。本 benchmark 使用默认 "
            "`ConfigDefault` 保持与 `encoding/json` 的兼容语义，未使用可能改变行为的 `ConfigFastest`。"
        ),
        "performance_notes": (
            "对 AllTypes 的 map 和嵌套结构，默认配置仍产生大量分配（解码约 16,335 allocs/op）；"
            "这是其默认兼容路径与代码生成方案的主要差距。"
        ),
    },
    {
        "id": "segmentio_encoding_json",
        "name": "segmentio/encoding/json",
        "chart_name": "segmentio/encoding/json",
        "version": "v0.5.4",
        "language": "Go",
        "url": "https://github.com/segmentio/encoding",
        "package": "./segmentio_encoding_json",
        "capabilities": JSON_CAPS,
        "api": "`segmentiojson.Marshal` / `segmentiojson.Unmarshal`",
        "implementation": (
            "segmentio/encoding 的 JSON 子包，使用手写扫描器和反射解码缓存，目标是兼容 `encoding/json` "
            "同时减少解析开销。"
        ),
        "performance_notes": (
            "ValueTypes 解码可以利用其手写扫描器获得很好的吞吐；但 AllTypes 的复杂 map/嵌套结构仍"
            "需要约 2,607 allocs/op，编码也因反射和 map 处理产生约 8,354 allocs/op。"
        ),
        "why_faster": {
            "ValueTypes_JSONDecode": (
                "segmentio/encoding/json 的手写扫描器配合反射字段缓存，可以直接把 232 字节 JSON 写入 "
                "14 个标量字段，避免 BaoHuLu 的 `fastjson` AST 构建和第二次遍历；小消息上固定开销更低。"
            ),
        },
    },
    {
        "id": "go_faster_jx",
        "name": "go-faster/jx",
        "chart_name": "go-faster/jx",
        "version": "v1.2.0",
        "language": "Go",
        "url": "https://github.com/go-faster/jx",
        "package": "./go_faster_jx",
        "capabilities": JSON_CAPS,
        "api": "`jx.Encoder` / `jx.Decoder` + `internal/jxcodec` 手写 schema 专用编解码",
        "implementation": (
            "jx 本身是一个低层流式 JSON 编解码库，不提供反射式结构体映射。为了公平测试，本 benchmark "
            "在 `internal/jxcodec` 中为 `AllTypes`/`ValueTypes` 手写了 schema 专用编解码器：编码复用 "
            "`jx.Encoder`，解码复用 `AllTypes` 状态（`Reset` 清空 map 但保留容量，字符串/字节复用 arena），"
            "直接按 key 扫描字段，不构建 AST。"
        ),
        "performance_notes": (
            "jx 在 AllTypes/ValueTypes JSON decode 上均超过 BaoHuLu（因为手写 schema 解码器"
            "避免了 AST 和分配）；其编码输出把 `\\b`/`\\f` 转义为 `\\u0008`/`\\u000c`，AllTypes 输出"
            "比 canonical JSON 多 24 字节。本报告 MB/s 仍按 canonical 数据大小计算，且语义一致性测试通过。"
        ),
        "why_faster": {
            "AllTypes_JSONDecode": (
                "jx 是流式低层解码器；本 benchmark 的 `internal/jxcodec` 直接按字段扫描并写入复用状态，"
                "map 清空但保留容量、字符串/字节使用可复用 arena，达到 0 allocs/op。BaoHuLu 的 "
                "`ReadonlyAllTypes.FromJSON` 仍要构建 `fastjson` AST，且每次 `Reset` 后都会释放并重建字符串 "
                "arena，加上 parser/map 相关分配约 62 allocs/op，因此在 AllTypes 解码上被 jx 超过。"
            ),
            "ValueTypes_JSONDecode": (
                "ValueTypes 只有 14 个标量字段；jx 的专用扫描器不需要 AST，直接读取字段并写入复用结构体，"
                "固定开销低于 BaoHuLu 的 `fastjson` AST 构建 + `Object.Visit` 路径。"
            ),
        },
    },
    {
        "id": "easyjson",
        "name": "mailru/easyjson",
        "chart_name": "mailru/easyjson",
        "version": "v0.9.2",
        "language": "Go",
        "url": "https://github.com/mailru/easyjson",
        "package": "./easyjson",
        "capabilities": JSON_CAPS,
        "api": "easyjson 生成的 `MarshalEasyJSON` / `UnmarshalJSON`；编码主指标复用 `jwriter.Writer` 与 buffer",
        "implementation": (
            "easyjson 通过代码生成消除反射，生成的 `MarshalEasyJSON` 直接写入 `jwriter.Writer`，"
            "`UnmarshalJSON` 使用 `jlexer.Lexer` 扫描字段。本 benchmark 的模型在 `gen/easyjson`，"
            "由 easyjson 0.9.2 生成；编码主指标复用 `jwriter.Writer` 和调用方 buffer，"
            "分配版 `MarshalJSON` 放在附录。"
        ),
        "performance_notes": (
            "代码生成使 easyjson 的编码明显快于反射库，但 AllTypes 编码仍因 `jwriter` 分块/池化"
            "产生约 13 allocs/op；解码需要为 map 和嵌套指针分配，约 2,506 allocs/op，因此复杂结构"
            "明显慢于 BaoHuLu 的 `Readonly*` + `Reset()` 复用方案。"
        ),
    },
    {
        "id": "google_protobuf",
        "name": "google.golang.org/protobuf",
        "chart_name": "google.golang.org/protobuf",
        "version": "v1.36.11",
        "language": "Go",
        "url": "https://github.com/protocolbuffers/protobuf-go",
        "package": "./google_protobuf",
        "capabilities": PROTO_CAPS,
        "api": "`proto.MarshalOptions{}.MarshalAppend` / `proto.Unmarshal`",
        "implementation": (
            "Google 官方 Go protobuf 运行时。编码使用 `MarshalAppend` 复用调用方 buffer，"
            "解码使用 `proto.Unmarshal`；运行时需要处理反射元数据、map 确定性排序和未知字段，"
            "是兼容性最完整的通用实现。"
        ),
        "performance_notes": (
            "官方运行时在 AllTypes 上产生大量分配（编码约 16,364 allocs/op，解码约 11,900 allocs/op），"
            "主要来自 map 条目处理和嵌套消息；ValueTypes 的标量路径则比较精简，但仍低于专用生成器。"
        ),
    },
    {
        "id": "vtprotobuf",
        "name": "planetscale/vtprotobuf",
        "chart_name": "planetscale/vtprotobuf",
        "version": "v0.6.0",
        "language": "Go",
        "url": "https://github.com/planetscale/vtprotobuf",
        "package": "./vtprotobuf",
        "capabilities": PROTO_CAPS,
        "api": "`MarshalToVT`（内部计算 `SizeVT` + backward-fill）/ `UnmarshalVT`",
        "implementation": (
            "protoc-gen-go-vtproto 生成无反射的 `SizeVT`、`MarshalVT`、`MarshalToVT`、"
            "`MarshalToSizedBufferVT` 和 `UnmarshalVT`。本 benchmark 的编码主指标调用 "
            "`MarshalToVT(buf)`，因此把 `SizeVT` 计算也计入计时，与 BaoHuLu `ToProtobuf` 的安全"
            "复用 buffer API 对齐；`MarshalVT` 分配版在附录。"
        ),
        "performance_notes": (
            "vtprotobuf 的 ValueTypes 编解码生成代码非常精简，在纯标量消息上超过 BaoHuLu；"
            "但 AllTypes 解码仍为 2,506 allocs/op（没有 BaoHuLu 的 `Readonly*` + `Reset()` 复用），AllTypes 编码"
            "也需要两次遍历 map（SizeVT + backward-fill），因此复杂消息上落后于 BaoHuLu。"
        ),
        "why_faster": {
            "ValueTypes_ProtobufEncode": (
                "vtprotobuf 的 backward-fill 生成代码对 fixed32/fixed64/float/double 使用 "
                "`binary.LittleEndian.PutUint32/PutUint64`（arm64 上可降为单条 store），"
                "并对 varint 使用紧凑的 `protohelpers.EncodeVarint`。BaoHuLu 当前也已改用 "
                "`binary.LittleEndian`，两者都包含 size 计算并复用 buffer；差距主要来自生成代码的"
                "字段布局、varint 辅助调用和额外边界/兼容检查的固定开销，在 59 字节纯标量消息上占比更高。"
            ),
            "ValueTypes_ProtobufDecode": (
                "vtprotobuf 的 `UnmarshalVT` 生成一个直接按字段号分派的 switch，fixed 字段直接使用 "
                "`binary.LittleEndian.Uint64/Uint32`，每字段只做必要边界检查；BaoHuLu 的 `FromProtobuf` "
                "保留了 varint/fixed 编码的 wire type 兼容分支、截断检查和统一的错误处理。对 14 个标量字段的"
                "小消息，这些通用分支带来额外固定开销；在 AllTypes 上，BaoHuLu 的 `Readonly*` + `Reset()` "
                "复用（map/slice 容量与 parser cache）则反过来使它大幅领先。"
            ),
        },
        "platform_overrides": {
            "linux/amd64": {
                "performance_notes": (
                    "vtprotobuf 生成代码无反射、结构精简，ValueTypes 编码为 BaoHuLu 的 {{ratio:vtprotobuf:ValueTypes_ProtobufEncode}}、"
                    "解码为 {{ratio:vtprotobuf:ValueTypes_ProtobufDecode}}。BaoHuLu 的编码同样用 `binary.LittleEndian` 写 fixed 字段；"
                    "解码方面，`UnmarshalVT` 对每个 tag 和每个 varint 都走通用移位循环（没有单字节快速路径），"
                    "并在循环中直接读写 `dAtA[iNdEx]`/结构体字段，而 BaoHuLu 的 `FromProtobuf` 为 1/2 字节 tag 与单字节 varint "
                    "提供内联快速路径，因此在 14 个小字段的 ValueTypes 上反超。"
                    "AllTypes 解码为 {{allocs:vtprotobuf:AllTypes_ProtobufDecode}} allocs/op（没有 BaoHuLu 的 `Readonly*` + `Reset()` 复用），"
                    "AllTypes 编码需要两次遍历 map（SizeVT + backward-fill），复杂消息上为 BaoHuLu 的 "
                    "{{ratio:vtprotobuf:AllTypes_ProtobufEncode}}（编码）/ {{ratio:vtprotobuf:AllTypes_ProtobufDecode}}（解码）。"
                ),
                "why_faster": {},
            },
        },
    },
    {
        "id": "cloudwego_fastpb",
        "name": "cloudwego/fastpb",
        "chart_name": "cloudwego/fastpb",
        "version": "v0.0.6",
        "language": "Go",
        "url": "https://github.com/cloudwego/fastpb",
        "package": "./cloudwego_fastpb",
        "capabilities": PROTO_CAPS,
        "api": "`FastWrite(buf)`（调用方先 `Size()`）/ `fastpb.ReadMessage`",
        "implementation": (
            "protoc-gen-fastpb 在 google protobuf struct 上生成 `FastWrite`/`Size` 和 `FastRead` 方法，"
            "通过手写顺序读写绕过官方运行时反射。`FastWrite` 要求调用方先分配足够的 buffer，"
            "本 benchmark 在计时循环内调用 `Size()` 并按需切片复用 buffer；分配版在附录。"
        ),
        "performance_notes": (
            "fastpb 在 ValueTypes 上比官方运行时快，但 AllTypes 编解码仍需处理大量 map/嵌套分配"
            "（解码约 2,524 allocs/op）；`Size()` + `FastWrite` 两次遍历和通用 map 处理使其在复杂"
            "消息上低于 BaoHuLu/vtprotobuf。"
        ),
    },
    {
        "id": "gogo_protobuf",
        "name": "gogo/protobuf",
        "chart_name": "gogo/protobuf",
        "version": "v1.3.2 (protoc-gen-gofast v1.3.2)",
        "language": "Go",
        "url": "https://github.com/gogo/protobuf",
        "package": "./gogo_protobuf",
        "capabilities": PROTO_CAPS,
        "api": "`MarshalTo(buf)`（内部计算 `Size` + backward-fill）/ `Unmarshal`",
        "implementation": (
            "已归档的 gogo/protobuf 生成器，使用 `protoc-gen-gofast` 生成 `Size`、`Marshal`、"
            "`MarshalTo`、`MarshalToSizedBuffer` 和 `Unmarshal`。本 benchmark 的编码主指标调用 "
            "`MarshalTo(buf)`，包含 `Size` 计算；分配版 `Marshal` 在附录。"
        ),
        "performance_notes": (
            "gogo 的 ValueTypes 编解码生成代码与 vtprotobuf 类似，纯标量消息上超过 BaoHuLu；"
            "但 AllTypes 的 packed repeated `Numbers` 生成代码在每次递归编码时执行 "
            "`make([]byte, len(Numbers)*10)`，导致 3 allocs/op、约 3 KB/op，编码落后于 BaoHuLu。"
            "AllTypes 解码也缺少 BaoHuLu 的 `Readonly*` + `Reset()` 复用（约 2,506 allocs/op）。"
        ),
        "why_faster": {
            "ValueTypes_ProtobufEncode": (
                "gogo 生成的 backward-fill 编码器同样使用 `binary.LittleEndian` 写 fixed 字段，"
                "并生成直接、无反射的 varint 编码；BaoHuLu 当前也已改用 `binary.LittleEndian`，两者都包含 "
                "size 计算并复用 buffer，纯标量消息上的字段布局、varint 循环和兼容分支差异占主导。"
            ),
            "ValueTypes_ProtobufDecode": (
                "gogo 的 `Unmarshal` 生成单个字段号 switch，按严格 wire type 直接读取 fixed/varint 字段；"
                "BaoHuLu 的 `FromProtobuf` 为兼容 varint/fixed 编码保留了额外分支和安全检查，因此 14 个标量"
                "字段的小消息上固定开销更高。"
            ),
        },
        "platform_overrides": {
            "linux/amd64": {
                "performance_notes": (
                    "gogo 的生成代码与 vtprotobuf 类似：ValueTypes 编码为 BaoHuLu 的 {{ratio:gogo_protobuf:ValueTypes_ProtobufEncode}}、"
                    "解码为 {{ratio:gogo_protobuf:ValueTypes_ProtobufDecode}}（`Unmarshal` 同样对 tag/varint 使用通用移位循环，"
                    "没有 BaoHuLu `FromProtobuf` 的单字节快速路径）。AllTypes 的 packed repeated `Numbers` 生成代码在每次递归编码时执行 "
                    "`make([]byte, len(Numbers)*10)`，导致 {{allocs:gogo_protobuf:AllTypes_ProtobufEncode}} allocs/op，"
                    "编码为 BaoHuLu 的 {{ratio:gogo_protobuf:AllTypes_ProtobufEncode}}；AllTypes 解码缺少 BaoHuLu 的 "
                    "`Readonly*` + `Reset()` 复用（{{allocs:gogo_protobuf:AllTypes_ProtobufDecode}} allocs/op），"
                    "为 BaoHuLu 的 {{ratio:gogo_protobuf:AllTypes_ProtobufDecode}}。"
                ),
                "why_faster": {},
            },
        },
    },
    {
        "id": "simdjson",
        "name": "simdjson (minio/simdjson-go + C++ simdjson)",
        "chart_name": "simdjson (C++ v5.5.0)",
        "version": "minio/simdjson-go v0.4.5；C++ simdjson v5.5.0",
        "language": "Go / C++17",
        "url": "https://github.com/simdjson/simdjson",
        "package": "./simdjson",
        "capabilities": {"json_encode": False, "json_decode": True, "protobuf_encode": False, "protobuf_decode": False},
        "api": "Go: `simdjson.Parse` + 遍历；C++: `dom::parser::parse` + 遍历 / `ondemand::parser::iterate`",
        "implementation": (
            "simdjson 是 SIMD 加速的 JSON 解析器，不提供 JSON 编码器，也不把字段物化为 Go 结构体。"
            "仓库中的 Go 包使用 `minio/simdjson-go`，只支持 amd64 AVX2+CLMUL（arm64 上跳过）；"
            "`simdjson/native/main.cpp` 编译 C++ simdjson v5.5.0，作为所有平台统一的主指标实现。"
        ),
        "native_primary_mode": "dom-walk",
        "native_mode_labels": {
            "dom-walk": "DOM parse + 遍历所有键/标量（主指标）",
            "dom-parse": "DOM parse only（附录）",
            "ondemand-walk": "on-demand iterate + 遍历所有键/标量（附录）",
        },
        "performance_notes": (
            "主指标使用 DOM parse + 完整遍历，最接近 `simdjson-go` 的 Parse+walk 语义，也避免只测 parse "
            "而高估解码能力。C++ simdjson 的 SIMD 结构索引、内部 buffer 复用和“不物化 Go 结构体”使它"
            "在 JSON decode 上超过 BaoHuLu；附录中的 parse-only 更快，on-demand 在 ValueTypes 上更快、"
            "在 AllTypes 上与 DOM 接近，但都不等同于把数据解码成 Go struct。"
        ),
        "why_faster": {
            "AllTypes_JSONDecode": (
                "C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string "
                "buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，"
                "也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，"
                "on-demand 与 DOM 接近（ValueTypes 上 on-demand 更快）。"
            ),
            "ValueTypes_JSONDecode": (
                "ValueTypes 只有 232 字节；simdjson 的 SIMD 结构索引固定开销极低，DOM parse + 遍历"
                "只读取 14 个标量，不物化 Go 结构体。相比 BaoHuLu 的 `fastjson` AST 构建，"
                "simdjson 更接近“解析并读取全部值”的下限。"
            ),
        },
        "platform_overrides": {
            "linux/amd64": {
                "implementation": (
                    "simdjson 是 SIMD 加速的 JSON 解析器，不提供 JSON 编码器，也不把字段物化为 Go 结构体。"
                    "本机为 amd64 且支持 AVX2+CLMUL，因此仓库中的 Go 包 `minio/simdjson-go` 也会运行（见下方详细结果）；"
                    "为与 arm64 报告保持同一口径，核心结果/排行榜使用 `simdjson/native/main.cpp` 编译的 C++ simdjson v5.5.0。"
                ),
                "performance_notes": (
                    "主指标使用 DOM parse + 完整遍历，最接近 `simdjson-go` 的 Parse+walk 语义，也避免只测 parse "
                    "而高估解码能力。C++ simdjson 的 SIMD 结构索引、内部 buffer 复用和“不物化 Go 结构体”使它"
                    "在 JSON decode 上超过 BaoHuLu；附录中的 parse-only 更快，on-demand 在本机两种输入上都与 DOM 接近"
                    "（差异在 ±3% 以内，快慢方向随运行波动）。Go 版 `minio/simdjson-go` 则明显慢于 C++ 版，也慢于 BaoHuLu："
                    "本次 AllTypes 为 {{ratio:simdjson_go:AllTypes_JSONDecode}}（{{allocs:simdjson_go:AllTypes_JSONDecode}} allocs/op），"
                    "ValueTypes 为 {{ratio:simdjson_go:ValueTypes_JSONDecode}}（{{allocs:simdjson_go:ValueTypes_JSONDecode}} allocs/op），"
                    "小消息上的固定开销尤其明显。"
                ),
                "why_faster": {
                    "AllTypes_JSONDecode": (
                        "C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string "
                        "buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，"
                        "也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，"
                        "on-demand 与 DOM 接近。"
                    ),
                    "ValueTypes_JSONDecode": (
                        "ValueTypes 只有 232 字节；simdjson 的 SIMD 结构索引固定开销极低，DOM parse + 遍历"
                        "只读取 14 个标量，不物化 Go 结构体。相比 BaoHuLu 的 `fastjson` AST 构建，"
                        "simdjson 更接近“解析并读取全部值”的下限。"
                    ),
                },
            },
        },
    },
]
LIB_BY_ID = {lib["id"]: lib for lib in LIBRARIES}
LIB_ORDER = [lib["id"] for lib in LIBRARIES]


# ---------------------------------------------------------------------------
# Benchmark execution and parsing
# ---------------------------------------------------------------------------

BENCH_LINE_RE = re.compile(
    r"^(Benchmark\w+?)(?:-\d+)?\s+(\d+)\s+([0-9.]+)\s+ns/op"
    r"(?:\s+([0-9.]+)\s+MB/s)?"
    r"(?:\s+(\d+)\s+B/op)?"
    r"(?:\s+(\d+)\s+allocs/op)?"
)


def find_go_binary() -> str:
    go_bin = os.environ.get("GO") or shutil.which("go")
    if not go_bin:
        raise SystemExit("未找到 go 命令。请设置 PATH 或环境变量 GO=/path/to/go。")
    return go_bin


def run_command(
    command: list[str],
    cwd: Path | None = None,
    env: dict[str, str] | None = None,
) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        command,
        cwd=str(cwd) if cwd else None,
        env=env,
        text=True,
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        check=False,
    )


def sysctl_value(name: str) -> str:
    result = run_command(["sysctl", "-n", name])
    return result.stdout.strip() if result.returncode == 0 else ""


def parse_positive_int(value: str) -> int | None:
    try:
        number = int(value)
    except ValueError:
        return None
    return number if number > 0 else None


def detect_cpu_binding(mode: str) -> CPUBinding:
    """Configure macOS Apple Silicon P-core binding.

    macOS has no public hard CPU-affinity API.  The strongest supported user-space
    approach is to raise the task QoS to the highest latency/throughput tiers
    (`taskpolicy -t 0 -l 0`), which makes the scheduler P-core-recommended, and to
    cap the Go runtime at the number of P cores (`GOMAXPROCS`).
    """
    if mode == "off":
        return CPUBinding(False, None, None, "", "", None, "disabled")
    if platform.system() != "Darwin" or platform.machine() != "arm64":
        if mode == "on":
            raise SystemExit("--bind-pcores=on 仅支持 macOS arm64（Apple Silicon）。")
        return CPUBinding(False, None, None, "", "", None, "disabled")

    p_cores = parse_positive_int(sysctl_value("hw.perflevel0.logicalcpu"))
    e_cores = parse_positive_int(sysctl_value("hw.perflevel1.logicalcpu"))
    perflevel0_name = sysctl_value("hw.perflevel0.name")
    perflevel1_name = sysctl_value("hw.perflevel1.name")
    taskpolicy = shutil.which("taskpolicy")
    if not taskpolicy and Path("/usr/sbin/taskpolicy").exists():
        taskpolicy = "/usr/sbin/taskpolicy"
    if p_cores and taskpolicy:
        method = f"taskpolicy -t 0 -l 0 (P-core QoS) + GOMAXPROCS={p_cores}"
        return CPUBinding(
            True,
            p_cores,
            e_cores,
            perflevel0_name,
            perflevel1_name,
            taskpolicy,
            method,
        )
    if mode == "on":
        raise SystemExit(
            "无法启用 P 核绑定：需要 macOS arm64、taskpolicy 与 hw.perflevel0.logicalcpu。"
        )
    return CPUBinding(False, p_cores, e_cores, perflevel0_name, perflevel1_name, None, "disabled")


def pcore_prefix(binding: CPUBinding) -> list[str]:
    if binding.enabled and binding.taskpolicy:
        return [binding.taskpolicy, "-t", "0", "-l", "0"]
    return []


def pcore_env(binding: CPUBinding) -> dict[str, str] | None:
    if not binding.enabled or not binding.p_cores:
        return None
    env = os.environ.copy()
    env["GOMAXPROCS"] = str(binding.p_cores)
    return env


def binding_display_prefix(binding: CPUBinding, include_gomaxprocs: bool = True) -> list[str]:
    parts: list[str] = []
    if include_gomaxprocs and binding.enabled and binding.p_cores:
        parts.append(f"GOMAXPROCS={binding.p_cores}")
    if binding.enabled and binding.taskpolicy:
        parts.extend([Path(binding.taskpolicy).name, "-t", "0", "-l", "0"])
    return parts


def parse_go_bench_output(output: str) -> dict[str, list[dict[str, Any]]]:
    samples: dict[str, list[dict[str, Any]]] = {}
    for line in output.splitlines():
        match = BENCH_LINE_RE.match(line.strip())
        if not match:
            continue
        name = match.group(1).removeprefix("Benchmark")
        sample = {
            "iterations": int(match.group(2)),
            "ns_per_op": float(match.group(3)),
            "reported_mb_per_sec": float(match.group(4)) if match.group(4) else None,
            "b_per_op": int(match.group(5)) if match.group(5) else 0,
            "allocs_per_op": int(match.group(6)) if match.group(6) else 0,
        }
        samples.setdefault(name, []).append(sample)
    return samples


def median_int(values: list[int]) -> int:
    if not values:
        return 0
    return int(round(statistics.median(values)))


def build_benchmark_result(samples: list[dict[str, Any]], payload_bytes: int) -> dict[str, Any]:
    ns_values = [s["ns_per_op"] for s in samples]
    ns_per_op = float(statistics.median(ns_values))
    mb_per_sec = payload_bytes * 1e9 / ns_per_op / 1e6
    return {
        "status": "ok",
        "samples": len(samples),
        "bytes": payload_bytes,
        "ns_per_op": ns_per_op,
        "mb_per_sec": mb_per_sec,
        "ops_per_sec": 1e9 / ns_per_op,
        "b_per_op": median_int([s["b_per_op"] for s in samples]),
        "allocs_per_op": median_int([s["allocs_per_op"] for s in samples]),
        "raw_samples": samples,
    }


def payload_sizes() -> dict[str, int]:
    files = {
        "AllTypes_JSONEncode": "AllTypes.json",
        "AllTypes_JSONDecode": "AllTypes.json",
        "ValueTypes_JSONEncode": "ValueTypes.json",
        "ValueTypes_JSONDecode": "ValueTypes.json",
        "AllTypes_ProtobufEncode": "AllTypes.pb",
        "AllTypes_ProtobufDecode": "AllTypes.pb",
        "ValueTypes_ProtobufEncode": "ValueTypes.pb",
        "ValueTypes_ProtobufDecode": "ValueTypes.pb",
    }
    sizes: dict[str, int] = {}
    for metric, filename in files.items():
        path = DATA_DIR / filename
        if not path.exists():
            raise SystemExit(f"缺少 benchmark 数据文件：{path}。请先运行 `go run ./cmd/gendata`。")
        sizes[metric] = path.stat().st_size
    return sizes


def collect_environment(go_bin: str, binding: CPUBinding) -> dict[str, Any]:
    def output(args: list[str]) -> str:
        result = run_command(args)
        return result.stdout.strip() if result.returncode == 0 else ""

    cpu = platform.processor()
    if platform.system() == "Darwin":
        cpu = output(["sysctl", "-n", "machdep.cpu.brand_string"]) or cpu
    elif platform.system() == "Linux":
        try:
            for line in Path("/proc/cpuinfo").read_text().splitlines():
                if line.lower().startswith("model name"):
                    cpu = line.split(":", 1)[1].strip()
                    break
        except OSError:
            pass
    goos = output([go_bin, "env", "GOOS"])
    goarch = output([go_bin, "env", "GOARCH"])
    extra: dict[str, Any] = {}
    if hasattr(os, "sched_getaffinity"):
        affinity = sorted(os.sched_getaffinity(0))
        extra["cpu_affinity"] = format_cpu_list(affinity)
        extra["gomaxprocs"] = int(os.environ.get("GOMAXPROCS") or len(affinity))
        core_types = linux_hybrid_core_types()
        if core_types:
            extra["hybrid_core_types"] = {k: format_cpu_list(v) for k, v in core_types.items()}
            pinned = [label for label, cpus in core_types.items() if set(affinity) <= set(cpus)]
            extra["cpu_affinity_core_type"] = pinned[0] if pinned else "mixed"
        cpufreq = Path(f"/sys/devices/system/cpu/cpu{affinity[0]}/cpufreq")
        for key, filename in (
            ("cpufreq_governor", "scaling_governor"),
            ("cpufreq_energy_performance_preference", "energy_performance_preference"),
            ("cpufreq_max_khz", "cpuinfo_max_freq"),
        ):
            try:
                extra[key] = (cpufreq / filename).read_text().strip()
            except OSError:
                pass
    return {
        **extra,
        "os": f"{platform.system()} {platform.release()}",
        "arch": platform.machine(),
        "cpu": cpu or "unknown",
        "logical_cpus": os.cpu_count(),
        "p_cores": binding.p_cores,
        "e_cores": binding.e_cores,
        "perflevel0_name": binding.perflevel0_name,
        "perflevel1_name": binding.perflevel1_name,
        "cpu_binding_enabled": binding.enabled,
        "cpu_binding": binding.method,
        "taskpolicy": binding.taskpolicy or "",
        "go_version": output([go_bin, "version"]),
        "goos": goos,
        "goarch": goarch,
        "clang_version": output(["clang++", "--version"]).splitlines()[0] if shutil.which("clang++") else "",
        "cxxflags": os.environ.get("CXXFLAGS") or DEFAULT_CXXFLAGS,
        "python_version": platform.python_version(),
    }


def parse_benchtime_ms(benchtime: str) -> int:
    value = benchtime.strip().lower()
    if value.endswith("ms"):
        return max(1, int(float(value[:-2])))
    if value.endswith("s"):
        return max(1, int(float(value[:-1]) * 1000))
    raise SystemExit(f"无法解析 --benchtime={benchtime!r}；支持 500ms、1s 这类格式。")


def run_go_library(
    go_bin: str,
    lib: dict[str, Any],
    benchtime: str,
    count: int,
    sizes: dict[str, int],
    binding: CPUBinding,
) -> dict[str, Any]:
    package = lib["package"]
    go_args = [
        go_bin, "test", package,
        "-run", "^$",
        "-bench", ".",
        "-benchmem",
        "-benchtime", benchtime,
        "-count", str(count),
    ]
    command = [*pcore_prefix(binding), *go_args]
    result = run_command(command, cwd=BENCH_ROOT, env=pcore_env(binding))
    RAW_DIR.mkdir(parents=True, exist_ok=True)
    raw_path = RAW_DIR / f"{lib['id']}.txt"
    display_command = [*binding_display_prefix(binding), "go", *go_args[1:]]
    raw_header = f"# command: {' '.join(display_command)}\n"
    if binding.enabled:
        raw_header += f"# cpu_binding: {binding.method}\n"
    raw_path.write_text(raw_header + result.stdout, encoding="utf-8")
    if result.returncode != 0:
        raise SystemExit(
            f"运行 {lib['id']} benchmark 失败（exit {result.returncode}）：\n{result.stdout}"
        )

    parsed = parse_go_bench_output(result.stdout)
    benchmarks: dict[str, Any] = {}
    for name, samples in parsed.items():
        metric = METRIC_BY_KEY.get(name)
        if metric is None:
            # Extra benchmark names still get bytes when derivable, otherwise skip
            # bytes=0; appendix benchmarks use the same canonical payload size.
            payload = 0
            for candidate, size in sizes.items():
                if name.startswith(candidate):
                    payload = size
                    break
        else:
            payload = sizes[metric.key]
        benchmarks[name] = build_benchmark_result(samples, payload)

    entry: dict[str, Any] = {"benchmarks": benchmarks}
    if not benchmarks:
        entry["benchmarks_status"] = {
            "status": "skipped",
            "reason": "该包没有可运行的 benchmark（本机架构不支持或全部跳过）。",
        }
    return entry


def run_native_simdjson(count: int, benchtime: str, binding: CPUBinding) -> dict[str, Any]:
    duration_ms = parse_benchtime_ms(benchtime)
    script = BENCH_ROOT / "simdjson" / "native" / "run.sh"
    native_args = [str(script), "--samples", str(count), "--duration-ms", str(duration_ms)]
    command = [*pcore_prefix(binding), *native_args]
    result = run_command(command, cwd=BENCH_ROOT, env=pcore_env(binding))
    RAW_DIR.mkdir(parents=True, exist_ok=True)
    raw_path = RAW_DIR / "simdjson_native.jsonl"
    display_command = [
        *binding_display_prefix(binding, include_gomaxprocs=False),
        "./simdjson/native/run.sh",
        *native_args[1:],
    ]
    raw_header = f"# command: {' '.join(display_command)}\n"
    if binding.enabled:
        raw_header += f"# cpu_binding: {binding.method}\n"
    raw_path.write_text(raw_header + result.stdout, encoding="utf-8")
    if result.returncode != 0:
        raise SystemExit(
            f"运行 native simdjson benchmark 失败（exit {result.returncode}）：\n{result.stdout}"
        )

    native: dict[str, dict[str, Any]] = {}
    for line in result.stdout.splitlines():
        line = line.strip()
        if not line.startswith("{"):
            continue
        row = json.loads(line)
        name = row["benchmark"]
        mode = row["mode"]
        bytes_ = int(row["bytes"])
        ns_per_op = float(row["ns_per_op"])
        native.setdefault(name, {})[mode] = {
            "status": "ok",
            "mode": mode,
            "samples": count,
            "bytes": bytes_,
            "iterations": int(row["iterations"]),
            "ns_per_op": ns_per_op,
            "mb_per_sec": bytes_ * 1e9 / ns_per_op / 1e6,
            "ops_per_sec": 1e9 / ns_per_op,
            "checksum": int(row["checksum"]),
        }
    if not native:
        raise SystemExit("native simdjson 没有输出任何结果")
    return native


def read_loadavg() -> str:
    try:
        return " ".join(Path("/proc/loadavg").read_text().split()[:3])
    except OSError:
        return ""


def run_all(args: argparse.Namespace) -> dict[str, Any]:
    go_bin = find_go_binary()
    binding = detect_cpu_binding(args.bind_pcores)
    if binding.enabled:
        print(f"==> CPU binding: {binding.method}", flush=True)
    loadavg_start = read_loadavg()
    sizes = payload_sizes()
    selected = set(args.only) if args.only else set(LIB_ORDER)

    existing: dict[str, Any] = {}
    if args.only and RESULTS_PATH.exists():
        existing = json.loads(RESULTS_PATH.read_text(encoding="utf-8"))

    libraries: dict[str, Any] = existing.get("libraries", {}) if args.only else {}
    for lib in LIBRARIES:
        lib_id = lib["id"]
        if lib_id not in selected:
            continue
        print(f"==> running {lib_id} ...", flush=True)
        if lib_id == "simdjson":
            go_entry = run_go_library(go_bin, lib, args.benchtime, args.count, sizes, binding)
            native: dict[str, Any] = {}
            if not args.skip_native:
                native = run_native_simdjson(args.count, args.benchtime, binding)
            elif existing.get("libraries", {}).get("simdjson", {}).get("native"):
                native = existing["libraries"]["simdjson"]["native"]
            go_entry["native"] = native
            if not go_entry.get("benchmarks"):
                go_entry["benchmarks_status"] = {
                    "status": "skipped",
                    "reason": (
                        "minio/simdjson-go 仅支持 amd64 AVX2+CLMUL；本机为 "
                        f"{platform.machine()}，已改用 native C++ simdjson 覆盖 simdjson 实现。"
                    ),
                }
            libraries[lib_id] = go_entry
        else:
            libraries[lib_id] = run_go_library(go_bin, lib, args.benchtime, args.count, sizes, binding)

    ordered_libraries = {lib_id: libraries[lib_id] for lib_id in LIB_ORDER if lib_id in libraries}
    binding_prefix = " ".join(binding_display_prefix(binding))
    if binding_prefix:
        binding_prefix += " "
    try:
        output_dir = str(REPORTS_DIR.relative_to(BENCH_ROOT))
    except ValueError:
        output_dir = str(REPORTS_DIR)
    results = {
        "schema_version": 1,
        "generated_at": datetime.now().astimezone().isoformat(timespec="seconds"),
        "benchtime": args.benchtime,
        "count": args.count,
        "output_dir": output_dir,
        "benchmark_command": (
            f"{binding_prefix}go test <package> -run '^$' -bench . -benchmem "
            f"-benchtime={args.benchtime} -count={args.count}"
        ),
        "cpu_binding": {
            "enabled": binding.enabled,
            "p_cores": binding.p_cores,
            "e_cores": binding.e_cores,
            "perflevel0_name": binding.perflevel0_name,
            "perflevel1_name": binding.perflevel1_name,
            "method": binding.method,
        },
        "environment": {
            **collect_environment(go_bin, binding),
            "loadavg_start": loadavg_start,
            "loadavg_end": read_loadavg(),
        },
        "payloads": sizes,
        "libraries": ordered_libraries,
    }
    REPORTS_DIR.mkdir(parents=True, exist_ok=True)
    RESULTS_PATH.write_text(json.dumps(results, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    print(f"==> wrote {RESULTS_PATH}", flush=True)
    return results


# ---------------------------------------------------------------------------
# Result access helpers
# ---------------------------------------------------------------------------


def results_platform(results: dict[str, Any]) -> str:
    env = results.get("environment", {})
    return f"{env.get('goos', '')}/{env.get('goarch', '')}"


def lib_text(lib: dict[str, Any], key: str, results: dict[str, Any], default: Any = "") -> Any:
    """Return a library's prose field, preferring a per-platform override.

    The base prose was written against the darwin/arm64 (Apple M5 Ultra) run;
    `platform_overrides["linux/amd64"]` replaces fields whose analysis differs
    on other platforms. Override dicts (e.g. why_faster) replace, not merge.
    """
    override = lib.get("platform_overrides", {}).get(results_platform(results), {})
    if key in override:
        return fill_placeholders(override[key], results)
    return lib.get(key, default)


PLACEHOLDER_RE = re.compile(r"\{\{(ratio|allocs|ns|kb):([a-z0-9_]+):(\w+)\}\}")


def fill_placeholders(value: Any, results: dict[str, Any]) -> Any:
    """Substitute `{{kind:lib:Benchmark}}` with numbers from this run.

    kind: ratio (MB/s ÷ BaoHuLu MB/s, e.g. 0.91×), allocs (allocs/op),
    ns (ns/op), kb (B/op in KB). lib `simdjson_go` means the minio/simdjson-go
    Go benchmark rather than the C++ primary metric. Keeps platform prose in
    sync with the data when the suite is rerun after code changes.
    """
    if isinstance(value, dict):
        return {k: fill_placeholders(v, results) for k, v in value.items()}
    if not isinstance(value, str):
        return value

    def lookup(lib_id: str, name: str) -> dict[str, Any] | None:
        libs = results.get("libraries", {})
        if lib_id == "simdjson_go":
            row = libs.get("simdjson", {}).get("benchmarks", {}).get(name)
            return row if row and row.get("status") == "ok" else None
        metric = METRIC_BY_KEY.get(name)
        if metric is not None:
            return metric_result(results, lib_id, metric)
        row = libs.get(lib_id, {}).get("benchmarks", {}).get(name)
        return row if row and row.get("status") == "ok" else None

    def replace(match: re.Match[str]) -> str:
        kind, lib_id, name = match.groups()
        row = lookup(lib_id, name)
        if row is None:
            return "N/A"
        if kind == "ratio":
            base_name = name if name in METRIC_BY_KEY else name
            base = lookup("baohulu", base_name)
            return f"{row['mb_per_sec'] / base['mb_per_sec']:.2f}×" if base else "N/A"
        if kind == "allocs":
            return fmt_int(row.get("allocs_per_op", 0))
        if kind == "ns":
            return fmt_float(row["ns_per_op"], 1)
        return f"{row.get('b_per_op', 0) / 1000:.0f} KB"

    return PLACEHOLDER_RE.sub(replace, value)


def library_capability(lib: dict[str, Any], metric: Metric) -> bool:
    return bool(lib["capabilities"].get(metric.capability, False))


def na_reason(lib: dict[str, Any], metric: Metric) -> str:
    lib_id = lib["id"]
    if lib_id == "simdjson":
        if metric.capability == "json_encode":
            return "simdjson 只解析 JSON，不提供编码器"
        if metric.format == "protobuf":
            return "simdjson 只处理 JSON"
    if metric.format == "protobuf" and lib["capabilities"].get("json_encode"):
        return "仅支持 JSON"
    if metric.format == "json" and lib["capabilities"].get("protobuf_encode"):
        return "仅支持 protobuf"
    return "该库不提供该维度"


def metric_result(results: dict[str, Any], lib_id: str, metric: Metric) -> dict[str, Any] | None:
    lib_result = results.get("libraries", {}).get(lib_id, {})
    if lib_id == "simdjson" and metric.format == "json" and metric.operation == "decode":
        native = lib_result.get("native", {}).get(metric.key, {})
        primary_mode = LIB_BY_ID["simdjson"].get("native_primary_mode", "dom-walk")
        value = native.get(primary_mode)
        if value:
            return dict(value, source=f"simdjson C++ v5.5.0 ({primary_mode})")
        # Fall back to the Go implementation when native was skipped (e.g. amd64
        # host with --skip-native) and simdjson-go is supported there.
    bench = lib_result.get("benchmarks", {}).get(metric.key)
    if bench and bench.get("status") == "ok":
        return dict(bench, source=LIB_BY_ID[lib_id]["name"])
    return None


def library_benchmark_status(results: dict[str, Any], lib_id: str, metric: Metric) -> str:
    lib = LIB_BY_ID[lib_id]
    if not library_capability(lib, metric):
        return "na"
    if metric_result(results, lib_id, metric) is not None:
        return "ok"
    entry = results.get("libraries", {}).get(lib_id, {})
    if lib_id == "simdjson" and entry.get("benchmarks_status", {}).get("status") == "skipped":
        return "skipped"
    if entry.get("benchmarks_status", {}).get("status") == "skipped":
        return "skipped"
    return "missing"


def fmt_float(value: float, digits: int = 2) -> str:
    if value >= 1000:
        return f"{value:,.{digits}f}"
    return f"{value:.{digits}f}"


def fmt_int(value: float | int) -> str:
    return f"{int(round(value)):,}"


def ratio_text(lib_id: str, metric: Metric, results: dict[str, Any]) -> str:
    current = metric_result(results, lib_id, metric)
    baseline = metric_result(results, "baohulu", metric)
    if not current or not baseline:
        return "—"
    ratio = current["mb_per_sec"] / baseline["mb_per_sec"]
    if lib_id == "baohulu":
        return "1.00×（基线）"
    return f"{ratio:.2f}×"


def make_result_cells(result: dict[str, Any] | None, status: str, lib: dict[str, Any], metric: Metric, results: dict[str, Any]) -> list[str]:
    if status == "na":
        return ["—", "—", "—", "—", "—", f"—（{na_reason(lib, metric)}）"]
    if status == "skipped":
        return ["—", "—", "—", "—", "—", "—（已跳过）"]
    if result is None:
        return ["—", "—", "—", "—", "—", "—（未运行）"]
    b_per_op = result.get("b_per_op")
    allocs = result.get("allocs_per_op")
    return [
        fmt_float(result["mb_per_sec"]),
        fmt_int(result["ops_per_sec"]),
        fmt_float(result["ns_per_op"]),
        fmt_int(b_per_op) if b_per_op is not None else "N/A",
        fmt_int(allocs) if allocs is not None else "N/A",
        ratio_text(lib["id"], metric, results),
    ]


# ---------------------------------------------------------------------------
# SVG charts
# ---------------------------------------------------------------------------


def write_svg_chart(
    metric: Metric,
    rows: list[dict[str, Any]],
    payload_bytes: int,
    output_path: Path,
    benchtime: str,
    count: int,
    value_key: str = "mb_per_sec",
) -> None:
    """Render a horizontal bar ranking. value_key: "mb_per_sec" or "ops_per_sec"."""
    if not rows:
        return
    if value_key == "ops_per_sec":
        title_unit = "ops/s"
        formula = "ops/s = 10^9 / (ns/op)"

        def format_value(value: float) -> str:
            return f"{value:,.0f} ops/s"
    else:
        title_unit = "MB/s"
        formula = "MB/s = bytes / (ns/op) / 10^6"

        def format_value(value: float) -> str:
            return f"{value:,.2f} MB/s"
    rows = sorted(rows, key=lambda row: (-row[value_key], row["chart_name"]))
    row_height = 30
    top = 58
    left = 220
    bar_max = 500
    right = 140
    width = left + bar_max + right
    height = top + row_height * len(rows) + 24
    max_value = max(row[value_key] for row in rows) or 1.0
    baseline_value = next((row[value_key] for row in rows if row["id"] == "baohulu"), None)

    def esc(text: str) -> str:
        return html_escape(str(text), quote=True)

    lines = [
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{width}" height="{height}" viewBox="0 0 {width} {height}" role="img" aria-label="{esc(metric.label)} benchmark ranking">',
        '<rect width="100%" height="100%" fill="#ffffff"/>',
        '<style>',
        '  text { font-family: ui-sans-serif, system-ui, -apple-system, "Segoe UI", sans-serif; fill: #1f2937; }',
        '  .title { font-size: 17px; font-weight: 700; }',
        '  .subtitle { font-size: 11px; fill: #6b7280; }',
        '  .label { font-size: 12px; }',
        '  .label-baseline { font-size: 12px; font-weight: 700; fill: #1d4ed8; }',
        '  .value { font-size: 11px; fill: #374151; }',
        '  .legend { font-size: 11px; fill: #4b5563; }',
        '</style>',
        f'<text x="16" y="24" class="title">{esc(metric.label)} — {title_unit} ranking</text>',
        f'<text x="16" y="42" class="subtitle">payload {payload_bytes:,} bytes · median of {count} run(s), benchtime {esc(benchtime)} · {formula}</text>',
        f'<rect x="16" y="48" width="10" height="10" fill="#2563eb"/><text x="31" y="57" class="legend">BaoHuLu (baseline)</text>',
        f'<rect x="150" y="48" width="10" height="10" fill="#16a34a"/><text x="165" y="57" class="legend">faster than BaoHuLu</text>',
        f'<rect x="310" y="48" width="10" height="10" fill="#94a3b8"/><text x="325" y="57" class="legend">slower than BaoHuLu</text>',
    ]

    for index, row in enumerate(rows):
        y = top + index * row_height
        bar_width = max(2.0, row[value_key] / max_value * bar_max)
        if row["id"] == "baohulu":
            color = "#2563eb"
            label_class = "label-baseline"
        elif baseline_value is not None and row[value_key] > baseline_value:
            color = "#16a34a"
            label_class = "label"
        else:
            color = "#94a3b8"
            label_class = "label"
        label = row["chart_name"]
        lines.append(f'<text x="{left - 10}" y="{y + 17}" text-anchor="end" class="{label_class}">{esc(label)}</text>')
        lines.append(f'<rect x="{left}" y="{y + 5}" width="{bar_width:.2f}" height="18" rx="3" fill="{color}"/>')
        value_label = format_value(row[value_key])
        lines.append(f'<text x="{left + bar_width + 8:.2f}" y="{y + 18}" class="value">{esc(value_label)}</text>')

    lines.append('</svg>')
    output_path.write_text("\n".join(lines) + "\n", encoding="utf-8")


# ---------------------------------------------------------------------------
# Markdown reports
# ---------------------------------------------------------------------------


def sorted_ranking_rows(results: dict[str, Any], metric: Metric) -> list[dict[str, Any]]:
    rows: list[dict[str, Any]] = []
    for lib in LIBRARIES:
        result = metric_result(results, lib["id"], metric)
        if result is None:
            continue
        rows.append(
            {
                "id": lib["id"],
                "name": lib["name"],
                "chart_name": lib["chart_name"],
                "mb_per_sec": result["mb_per_sec"],
                "ops_per_sec": result["ops_per_sec"],
                "ns_per_op": result["ns_per_op"],
                "result": result,
            }
        )
    rows.sort(key=lambda row: (-row["mb_per_sec"], row["chart_name"]))
    return rows


def results_binding_prefix(results: dict[str, Any], include_gomaxprocs: bool = True) -> str:
    env = results.get("environment", {})
    parts: list[str] = []
    if env.get("cpu_binding_enabled"):
        if include_gomaxprocs and env.get("p_cores"):
            parts.append(f"GOMAXPROCS={env['p_cores']}")
        taskpolicy = env.get("taskpolicy")
        if taskpolicy:
            parts.extend([Path(taskpolicy).name, "-t", "0", "-l", "0"])
    return " ".join(parts) + (" " if parts else "")


def render_library_report(lib: dict[str, Any], results: dict[str, Any], payloads: dict[str, int]) -> str:
    lib_id = lib["id"]
    lines: list[str] = []
    lines.append(f"# {lib['name']} 性能报告")
    lines.append("")
    lines.append("返回 [全局报告](global.md)。")
    lines.append("")
    lines.append("| 项目 | 内容 |")
    lines.append("|---|---|")
    lines.append(f"| 库 | {lib['name']} |")
    lines.append(f"| 版本 | {lib['version']} |")
    lines.append(f"| 语言 | {lib['language']} |")
    lines.append(f"| 仓库 | {lib['url']} |")
    lines.append(f"| 测试目录 | `test/benchmark/{lib_id}` |")
    lines.append(f"| 调用 API | {lib['api']} |")
    lines.append("")

    lines.append("## 实现说明")
    lines.append("")
    lines.append(lib_text(lib, "implementation", results))
    lines.append("")

    lines.append("## 核心结果（8 个维度）")
    lines.append("")
    lines.append("| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |")
    lines.append("|---|---:|---:|---:|---:|---:|---:|---:|")
    for metric in METRICS:
        status = library_benchmark_status(results, lib_id, metric)
        result = metric_result(results, lib_id, metric)
        cells = make_result_cells(result, status, lib, metric, results)
        lines.append(
            f"| {metric.label} | {payloads[metric.key]:,} | {cells[0]} | {cells[1]} | {cells[2]} | {cells[3]} | {cells[4]} | {cells[5]} |"
        )
    lines.append("")
    lines.append("> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。")
    lines.append("")

    # Comparison bullets
    lines.append("## 与 BaoHuLu 的对比")
    lines.append("")
    if lib_id == "baohulu":
        lines.append("本报告是基准报告。BaoHuLu 的生成代码在所有 8 个维度上均给出了结果；其它库的报告都以此为比较基准。")
        lines.append("")
        lines.append(lib_text(lib, "performance_notes", results))
        lines.append("")
    else:
        faster: list[tuple[Metric, float, dict[str, Any], dict[str, Any]]] = []
        slower: list[tuple[Metric, float, dict[str, Any], dict[str, Any]]] = []
        for metric in METRICS:
            if not library_capability(lib, metric):
                continue
            current = metric_result(results, lib_id, metric)
            baseline = metric_result(results, "baohulu", metric)
            if not current or not baseline:
                continue
            ratio = current["mb_per_sec"] / baseline["mb_per_sec"]
            if ratio > 1.01:
                faster.append((metric, ratio, current, baseline))
            else:
                slower.append((metric, ratio, current, baseline))

        if faster:
            lines.append("### 超过 BaoHuLu 的维度")
            lines.append("")
            for metric, ratio, current, baseline in faster:
                lines.append(
                    f"- **{metric.label}**：本库 {fmt_float(current['mb_per_sec'])} MB/s，"
                    f"BaoHuLu {fmt_float(baseline['mb_per_sec'])} MB/s，本库快 **{ratio:.2f}×**。"
                )
                why = lib_text(lib, "why_faster", results, {}).get(metric.key)
                if why:
                    lines.append(f"  - 原因：{why}")
            lines.append("")
        else:
            lines.append("本库在所有已测维度上都没有超过 BaoHuLu。")
            lines.append("")

        if slower:
            lines.append("### 低于 BaoHuLu 的维度")
            lines.append("")
            for metric, ratio, current, baseline in slower:
                lines.append(
                    f"- **{metric.label}**：本库 {fmt_float(current['mb_per_sec'])} MB/s，"
                    f"BaoHuLu {fmt_float(baseline['mb_per_sec'])} MB/s，本库为 BaoHuLu 的 **{ratio:.2f}×**。"
                )
            lines.append("")

        lines.append(lib_text(lib, "performance_notes", results))
        lines.append("")

    # Appendix benchmark rows
    entry = results.get("libraries", {}).get(lib_id, {})
    main_keys = {m.key for m in METRICS}
    appendix_names = [
        name for name in sorted(entry.get("benchmarks", {}))
        if name not in main_keys
    ]
    if appendix_names:
        lines.append("## 附录：额外 benchmark")
        lines.append("")
        lines.append("| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |")
        lines.append("|---|---:|---:|---:|---:|---:|")
        for name in appendix_names:
            row = entry["benchmarks"][name]
            if row.get("status") != "ok":
                continue
            lines.append(
                f"| `{name}` | {fmt_float(row['mb_per_sec'])} | {fmt_int(row['ops_per_sec'])} | "
                f"{fmt_float(row['ns_per_op'])} | {fmt_int(row.get('b_per_op', 0))} | {fmt_int(row.get('allocs_per_op', 0))} |"
            )
        lines.append("")

    if lib_id == "simdjson":
        lines.append("## simdjson 详细结果")
        lines.append("")
        go_status = entry.get("benchmarks_status", {})
        go_benchmarks = entry.get("benchmarks", {})
        if go_status.get("status") == "skipped":
            lines.append(f"- **minio/simdjson-go v0.4.5**：已跳过。{go_status.get('reason', '')}")
        elif go_benchmarks:
            lines.append("- **minio/simdjson-go v0.4.5**：本机支持 AVX2+CLMUL，已运行（`Parse` 复用 `ParsedJson` + 全量遍历），结果见下表；"
                         "为了与 arm64 报告口径一致，核心结果/排行榜仍使用 C++ simdjson DOM parse + 遍历。")
        else:
            lines.append("- **minio/simdjson-go v0.4.5**：未运行。")
        lines.append("- **C++ simdjson v5.5.0**：由 `simdjson/native/main.cpp` 编译运行；没有 Go struct 物化，也没有 JSON 编码器。")
        lines.append("")
        if go_benchmarks and go_status.get("status") != "skipped":
            lines.append("| 输入 | 实现 | 数据字节 | ns/op | MB/s | ops/sec | B/op | allocs/op | 相对 BaoHuLu |")
            lines.append("|---|---|---:|---:|---:|---:|---:|---:|---:|")
            for metric_key in ("AllTypes_JSONDecode", "ValueTypes_JSONDecode"):
                row = go_benchmarks.get(metric_key)
                if not row or row.get("status") != "ok":
                    continue
                baseline = metric_result(results, "baohulu", METRIC_BY_KEY[metric_key])
                ratio = f"{row['mb_per_sec'] / baseline['mb_per_sec']:.2f}×" if baseline else "—"
                lines.append(
                    f"| {metric_key.removesuffix('_JSONDecode')} | minio/simdjson-go（Parse + walk） | {row['bytes']:,} | "
                    f"{fmt_float(row['ns_per_op'])} | {fmt_float(row['mb_per_sec'])} | {fmt_int(row['ops_per_sec'])} | "
                    f"{fmt_int(row.get('b_per_op', 0))} | {fmt_int(row.get('allocs_per_op', 0))} | {ratio} |"
                )
            lines.append("")
        native = entry.get("native", {})
        if native:
            lines.append("| 输入 | 模式 | 数据字节 | ns/op | MB/s | ops/sec | 说明 |")
            lines.append("|---|---|---:|---:|---:|---:|---|")
            mode_labels = lib.get("native_mode_labels", {})
            for metric_key in ("AllTypes_JSONDecode", "ValueTypes_JSONDecode"):
                for mode in ("dom-walk", "dom-parse", "ondemand-walk"):
                    row = native.get(metric_key, {}).get(mode)
                    if not row:
                        continue
                    lines.append(
                        f"| {metric_key.removesuffix('_JSONDecode')} | `{mode}` | {row['bytes']:,} | "
                        f"{fmt_float(row['ns_per_op'])} | {fmt_float(row['mb_per_sec'])} | {fmt_int(row['ops_per_sec'])} | "
                        f"{mode_labels.get(mode, mode)} |"
                    )
            lines.append("")
        else:
            lines.append("本机未运行 native simdjson（使用 `--skip-native` 时会出现这种情况）。")
            lines.append("")

    lines.append("## 复现方式")
    lines.append("")
    lines.append("```bash")
    lines.append("cd test/benchmark")
    pin = pin_prefix(results)
    go_prefix = pin + results_binding_prefix(results)
    native_prefix = pin + results_binding_prefix(results, include_gomaxprocs=False)
    lines.append(
        f"{go_prefix}go test {lib['package']} -run '^$' -bench . -benchmem "
        f"-benchtime={results['benchtime']} -count={results['count']}"
    )
    if lib_id == "simdjson":
        lines.append(
            f"{native_prefix}./simdjson/native/run.sh --samples "
            + str(results["count"])
            + " --duration-ms "
            + str(parse_benchtime_ms(results["benchtime"]))
        )
    lines.append("```")
    lines.append("")
    lines.append("完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。")
    lines.append("")
    return "\n".join(lines)


def pin_prefix(results: dict[str, Any]) -> str:
    """`taskset -c LIST ` when the run was pinned to a subset of CPUs, else ""."""
    env = results.get("environment", {})
    affinity = env.get("cpu_affinity")
    logical = env.get("logical_cpus")
    if not affinity or not logical or affinity == format_cpu_list(list(range(int(logical)))):
        return ""
    return f"taskset -c {affinity} "


def bench_root_link() -> str:
    try:
        return os.path.relpath(BENCH_ROOT, REPORTS_DIR)
    except ValueError:
        return str(BENCH_ROOT)


def simdjson_go_note(results: dict[str, Any]) -> str:
    entry = results.get("libraries", {}).get("simdjson", {})
    if entry.get("benchmarks_status", {}).get("status") == "skipped" or not entry.get("benchmarks"):
        arch = results.get("environment", {}).get("arch", "")
        return f"`simdjson` 的 Go 包只支持 amd64 AVX2+CLMUL，本机 {arch} 上跳过；"
    return ("`simdjson` 的 Go 包（minio/simdjson-go）在本机 amd64 AVX2+CLMUL 上已运行，结果见 "
            "[simdjson 报告](simdjson.md)，但不计入排行榜；")


def render_global_report(results: dict[str, Any], payloads: dict[str, int]) -> str:
    env = results["environment"]
    lines: list[str] = []
    lines.append("# BaoHuLu 序列化/反序列化性能对比报告")
    lines.append("")
    lines.append("本报告比较 BaoHuLu 与 13 个 JSON/protobuf 库在 `AllTypes`、`ValueTypes` 两种消息上的 "
                 "JSON/protobuf encode/decode 性能，共 8 个核心维度。所有代码位于 "
                 f"[`test/benchmark/`]({bench_root_link()})。")
    lines.append("")
    lines.append("## 测试环境")
    lines.append("")
    lines.append("| 项目 | 值 |")
    lines.append("|---|---|")
    lines.append(f"| 运行时间 | {results['generated_at']} |")
    lines.append(f"| 操作系统 | {env.get('os', '')} |")
    lines.append(f"| 架构 | {env.get('arch', '')} |")
    lines.append(f"| CPU | {env.get('cpu', '')} ({env.get('logical_cpus', '?')} logical CPUs) |")
    p_cores = env.get("p_cores")
    e_cores = env.get("e_cores")
    if p_cores:
        lines.append(
            f"| P/E 核 | P 核（perflevel0 / {env.get('perflevel0_name', '')}）: {p_cores} 核；"
            f"E 核（perflevel1 / {env.get('perflevel1_name', '')}）: {e_cores or '?'} 核 |"
        )
    if not env.get("cpu_affinity"):
        lines.append(f"| CPU 绑定 | {env.get('cpu_binding', 'disabled')} |")
    output_dir = results.get("output_dir")
    if output_dir:
        output_display = output_dir if Path(output_dir).is_absolute() else f"test/benchmark/{output_dir}"
        lines.append(f"| 报告目录 | `{output_display}` |")
    lines.append(f"| Go | {env.get('go_version', '')} ({env.get('goos', '')}/{env.get('goarch', '')}) |")
    lines.append(f"| C++ 编译器 | {env.get('clang_version', '')} |")
    if env.get("cpu_affinity"):
        affinity = f"`{env['cpu_affinity']}`"
        core_type = env.get("cpu_affinity_core_type")
        if core_type:
            types = env.get("hybrid_core_types", {})
            type_desc = "，".join(f"{k}: `{v}`" for k, v in types.items())
            affinity += f"（{core_type}；本机 {type_desc}）"
        affinity += f"；GOMAXPROCS={env.get('gomaxprocs', '?')}。`go test` 测试进程与 C++ simdjson 进程都继承该 CPU 亲和性"
        lines.append(f"| CPU 绑定 | {affinity} |")
    if env.get("loadavg_start"):
        lines.append(f"| 系统负载 | loadavg（1/5/15 分钟）开始 `{env['loadavg_start']}`，结束 `{env.get('loadavg_end', '')}`；"
                     "机器为多用户共享，未绑定的其它进程不受限制 |")
    if env.get("cpufreq_governor"):
        freq = env.get("cpufreq_max_khz")
        freq_text = f"，绑定核心最高 {int(freq) / 1e6:.1f} GHz" if freq and freq.isdigit() else ""
        epp = env.get("cpufreq_energy_performance_preference")
        lines.append(f"| 调频 | governor `{env['cpufreq_governor']}`" + (f"，EPP `{epp}`" if epp else "") + f"{freq_text} |")
    lines.append(f"| 命令 | `{results['benchmark_command']}`；C++ simdjson 使用 `{env.get('cxxflags') or DEFAULT_CXXFLAGS}` |")
    lines.append(f"| 采样 | benchtime `{results['benchtime']}`，`-count={results['count']}`；表中取中位数 |")
    if pin_prefix(results):
        reports_rel = os.path.relpath(REPORTS_DIR, BENCH_ROOT)
        lines.append(f"| 复现 | `python3 scripts/bench_report.py --cpus {env['cpu_affinity']} --reports-dir {reports_rel} "
                     f"--benchtime {results['benchtime']} --count {results['count']}` |")
    lines.append("")
    lines.append("## 数据与口径")
    lines.append("")
    lines.append("| 消息 | JSON 字节 | Protobuf 字节 |")
    lines.append("|---|---:|---:|")
    lines.append(f"| AllTypes | {payloads['AllTypes_JSONDecode']:,} | {payloads['AllTypes_ProtobufDecode']:,} |")
    lines.append(f"| ValueTypes | {payloads['ValueTypes_JSONDecode']:,} | {payloads['ValueTypes_ProtobufDecode']:,} |")
    lines.append("")
    lines.append("- `AllTypes` 包含所有 protobuf wire type、多个 101 项 map/slice（覆盖全部 map key 类型）、含转义字符的字符串、bytes、枚举、嵌套消息和递归字段；"
                 "`ValueTypes` 只包含标量/枚举字段。")
    lines.append("- 核心指标是每秒处理字节数（MB/s）：`bytes / (ns/op) * 10^9 / 10^6`。同时给出 ops/sec、ns/op、B/op、allocs/op。")
    lines.append("- MB/s 使用 canonical payload 大小。`go-faster/jx`、`bytedance/sonic`、`json-iterator`、`easyjson` 在 AllTypes 上会把 "
                 "`\\b`/`\\f` 写成 `\\u0008`/`\\u000c`，输出多 24 字节（0.019%）；为公平比较语义相同的数据，统一按 canonical 大小计算。")
    lines.append("- JSON encode 主指标优先使用各库的复用 buffer/append API；`easyjson` 使用复用 `jwriter.Writer`，分配版在附录。"
                 "Protobuf encode 主指标使用各库的安全复用 buffer API，并把必需的 size 计算计入计时：`vtprotobuf.MarshalToVT`、"
                 "`gogo.MarshalTo`、`fastpb.Size+FastWrite`、`google MarshalAppend`、`BaoHuLu ToProtobuf`。")
    lines.append("- Decode 每个迭代都会重置目标对象：BaoHuLu 复用 `Readonly*` 并在每次解码后调用 `Reset()`"
                 "（保留 map/slice 容量与 parser cache；字符串 arena 在 `Reset()` 时释放、下次解码重建），其它库使用零值结构体"
                 "（BaoHuLu 的复用是其 API 设计的一部分，因此 AllTypes decode 分配显著更低；这不是遗漏 reset）。")
    if env.get("cpu_binding_enabled"):
        lines.append(
            f"- CPU 绑定：本机 macOS Apple Silicon 有 P/E 两类核；macOS 没有公开的硬亲和 API，因此使用 "
            f"`taskpolicy -t 0 -l 0` 将任务提升到最高 latency/throughput QoS（调度器推荐 P 核），并设置 "
            f"`GOMAXPROCS={env.get('p_cores')}` 限制 Go runtime 到 P 核数量；C++ simdjson 同样通过 "
            f"`taskpolicy -t 0 -l 0` 运行。"
        )
    lines.append("- map 迭代顺序不确定，但所有编码器的 protobuf/JSON 字节长度一致（除上面 24 字节转义差异），语义一致性由各包测试验证。")
    lines.append(f"- {simdjson_go_note(results)}C++ simdjson v5.5.0 在同一台机器上运行。"
                 "全局榜单使用 DOM parse + 全量遍历作为主指标（最接近 decode 全部字段），on-demand 和 parse-only 放在附录；它不物化 Go struct。")
    lines.append("")

    # Faster-than-BaoHuLu summary
    lines.append("## 超过 BaoHuLu 的库及原因")
    lines.append("")
    faster_found = False
    for lib in LIBRARIES:
        if lib["id"] == "baohulu":
            continue
        wins: list[tuple[Metric, float, dict[str, Any], dict[str, Any]]] = []
        for metric in METRICS:
            if not library_capability(lib, metric):
                continue
            current = metric_result(results, lib["id"], metric)
            baseline = metric_result(results, "baohulu", metric)
            if not current or not baseline:
                continue
            ratio = current["mb_per_sec"] / baseline["mb_per_sec"]
            if ratio > 1.01:
                wins.append((metric, ratio, current, baseline))
        if not wins:
            continue
        faster_found = True
        lines.append(f"### {lib['name']}")
        lines.append("")
        for metric, ratio, current, baseline in wins:
            lines.append(
                f"- **{metric.label}**：本库 {fmt_float(current['mb_per_sec'])} MB/s，BaoHuLu "
                f"{fmt_float(baseline['mb_per_sec'])} MB/s，快 **{ratio:.2f}×**。"
            )
            why = lib_text(lib, "why_faster", results, {}).get(metric.key)
            if why:
                lines.append(f"  - {why}")
        lines.append("")
    if not faster_found:
        lines.append("没有任何库在任一维度上超过 BaoHuLu。")
        lines.append("")

    # Rankings and charts
    lines.append("## 8 个维度的排行榜与柱图")
    lines.append("")
    for metric in METRICS:
        rows = sorted_ranking_rows(results, metric)
        lines.append(f"### {metric.label}")
        lines.append("")
        lines.append(f"数据大小：{payloads[metric.key]:,} bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：")
        lines.append("")
        lines.append(f"![{metric.label} MB/s 排行榜](charts/{metric.chart_id}.svg)")
        lines.append("")
        lines.append(f"![{metric.label} ops/s 排行榜](charts/{metric.chart_id}_ops.svg)")
        lines.append("")
        if not rows:
            lines.append("本维度没有可用的测量结果。")
            lines.append("")
            continue
        lines.append("| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |")
        lines.append("|---:|---|---:|---:|---:|---:|---:|---:|")
        baseline = metric_result(results, "baohulu", metric)
        for rank, row in enumerate(rows, start=1):
            name = row["chart_name"]
            if row["id"] == "baohulu":
                name = f"**{name}（基线）**"
            result = row["result"]
            b_per_op = result.get("b_per_op")
            allocs = result.get("allocs_per_op")
            ratio = row["mb_per_sec"] / baseline["mb_per_sec"] if baseline else None
            ratio_str = "—" if ratio is None else ("1.00×" if row["id"] == "baohulu" else f"{ratio:.2f}×")
            lines.append(
                f"| {rank} | {name} | {fmt_float(row['mb_per_sec'])} | {fmt_int(row['ops_per_sec'])} | "
                f"{fmt_float(row['ns_per_op'])} | {fmt_int(b_per_op) if b_per_op is not None else 'N/A'} | "
                f"{fmt_int(allocs) if allocs is not None else 'N/A'} | {ratio_str} |"
            )
        lines.append("")
        if metric.format == "json" and metric.operation == "decode":
            go_row = results.get("libraries", {}).get("simdjson", {}).get("benchmarks", {}).get(metric.key)
            if go_row and go_row.get("status") == "ok":
                go_text = f"`minio/simdjson-go v0.4.5` 为 {fmt_float(go_row['mb_per_sec'])} MB/s（不计入排名）"
            else:
                arch = results.get("environment", {}).get("arch", "")
                go_text = f"`minio/simdjson-go v0.4.5` 在 {arch} 上跳过"
            lines.append(f"> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；{go_text}，"
                         "详见 [simdjson 报告](simdjson.md)。")
            lines.append("")

    # Library report links
    lines.append("## 各库报告")
    lines.append("")
    lines.append("| 库 | 版本 | 报告 | 主要特点 |")
    lines.append("|---|---|---|---|")
    for lib in LIBRARIES:
        lines.append(f"| {lib['name']} | {lib['version']} | [{lib['id']}.md]({lib['id']}.md) | {lib['api']} |")
    lines.append("")
    lines.append("## 结论")
    lines.append("")
    for metric in METRICS:
        rows = sorted_ranking_rows(results, metric)
        if not rows:
            continue
        top = rows[0]
        baseline = metric_result(results, "baohulu", metric)
        base_rank = next((i for i, row in enumerate(rows, start=1) if row["id"] == "baohulu"), None)
        if baseline and base_rank:
            if top["id"] == "baohulu":
                summary = f"BaoHuLu 第 1（{fmt_float(baseline['mb_per_sec'])} MB/s）"
            else:
                summary = (
                    f"第一名 {top['chart_name']}（{fmt_float(top['mb_per_sec'])} MB/s），"
                    f"BaoHuLu 第 {base_rank}/{len(rows)}（{fmt_float(baseline['mb_per_sec'])} MB/s，"
                    f"为第一名的 {baseline['mb_per_sec'] / top['mb_per_sec']:.2f}×）"
                )
        else:
            summary = f"第一名 {top['chart_name']}（{fmt_float(top['mb_per_sec'])} MB/s）"
        lines.append(f"- **{metric.label}**：{summary}。")
    lines.append("")

    for format_name, op_name, title in (
        ("json", "encode", "JSON encode"),
        ("json", "decode", "JSON decode"),
        ("protobuf", "encode", "Protobuf encode"),
        ("protobuf", "decode", "Protobuf decode"),
    ):
        relevant = [m for m in METRICS if m.format == format_name and m.operation == op_name]
        faster_names: list[str] = []
        for lib in LIBRARIES:
            if lib["id"] == "baohulu":
                continue
            for metric in relevant:
                current = metric_result(results, lib["id"], metric)
                baseline = metric_result(results, "baohulu", metric)
                if current and baseline and current["mb_per_sec"] > baseline["mb_per_sec"] * 1.01:
                    faster_names.append(lib["chart_name"])
                    break
        if faster_names:
            lines.append(
                f"- **{title} 超过 BaoHuLu 的库**：{'、'.join(faster_names)}；"
                "各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。"
            )
        else:
            lines.append(f"- **{title}**：没有库超过 BaoHuLu（差异 >1% 视为超过）。")
    lines.append("")

    pb_decode = METRIC_BY_KEY["AllTypes_ProtobufDecode"]
    baseline_pb = metric_result(results, "baohulu", pb_decode)
    if baseline_pb:
        comparisons = []
        for lib in LIBRARIES:
            if lib["id"] == "baohulu":
                continue
            res = metric_result(results, lib["id"], pb_decode)
            if res and res.get("allocs_per_op") is not None:
                comparisons.append(f"{lib['chart_name']} {fmt_int(res['allocs_per_op'])}")
        alloc_text = "、".join(comparisons)
        lines.append(
            f"- **AllTypes Protobuf decode 的分配优势**：BaoHuLu 为 {fmt_int(baseline_pb.get('allocs_per_op', 0))} allocs/op"
            + (f"，对比 {alloc_text}" if alloc_text else "")
            + "；这来自 `Readonly*` + `Reset()` 对 map/slice 容量和 parser cache 的复用（字符串 arena 在 `Reset()` 后重建）。"
        )
    lines.append(
        "- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；"
        "simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。"
    )
    lines.append("")
    lines.append("完整原始结果见 [results.json](results.json)，原始 `go test` 输出见 [`raw/`](raw/)。")
    lines.append("")
    return "\n".join(lines)


def generate_reports(results: dict[str, Any]) -> None:
    REPORTS_DIR.mkdir(parents=True, exist_ok=True)
    CHARTS_DIR.mkdir(parents=True, exist_ok=True)
    payloads = results["payloads"]

    # Charts for all 8 categories.
    for metric in METRICS:
        rows = sorted_ranking_rows(results, metric)
        write_svg_chart(
            metric,
            rows,
            payloads[metric.key],
            CHARTS_DIR / f"{metric.chart_id}.svg",
            results["benchtime"],
            results["count"],
        )
        write_svg_chart(
            metric,
            rows,
            payloads[metric.key],
            CHARTS_DIR / f"{metric.chart_id}_ops.svg",
            results["benchtime"],
            results["count"],
            value_key="ops_per_sec",
        )

    # Per-library reports.
    for lib in LIBRARIES:
        report = render_library_report(lib, results, payloads)
        (REPORTS_DIR / f"{lib['id']}.md").write_text(report, encoding="utf-8")

    # Global report.
    global_report = render_global_report(results, payloads)
    (REPORTS_DIR / "global.md").write_text(global_report, encoding="utf-8")


def parse_args(argv: list[str]) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Run BaoHuLu benchmark suite and generate Markdown/SVG reports.")
    parser.add_argument("--benchtime", default="1s", help="Go benchmark benchtime (default: 1s)")
    parser.add_argument("--count", type=int, default=3, help="Number of benchmark runs / native samples (default: 3)")
    parser.add_argument("--only", action="append", choices=LIB_ORDER, help="Only run selected library id(s); may be repeated")
    parser.add_argument("--report-only", action="store_true", help="Regenerate reports from <output-dir>/results.json without running benchmarks")
    parser.add_argument("--skip-native", action="store_true", help="Skip the native C++ simdjson benchmark")
    parser.add_argument(
        "--output-dir",
        "--reports-dir",
        dest="output_dir",
        default="reports",
        help="Report output directory (relative to test/benchmark or absolute; default: reports). "
             "--reports-dir is an alias.",
    )
    parser.add_argument(
        "--bind-pcores",
        choices=("auto", "on", "off"),
        default="auto",
        help="Bind macOS Apple Silicon benchmarks to P cores via taskpolicy + GOMAXPROCS (default: auto)",
    )
    parser.add_argument("--cpus", default=None,
                        help="Linux only: pin this script and every benchmark child process to these CPUs, "
                             "e.g. 8-19 (the E-cores of an Intel hybrid CPU)")
    args = parser.parse_args(argv)
    if args.count < 1:
        parser.error("--count must be >= 1")
    return args


def main(argv: list[str]) -> int:
    args = parse_args(argv)
    configure_output_dir(args.output_dir)
    if args.cpus and not args.report_only:
        if not hasattr(os, "sched_setaffinity"):
            raise SystemExit("--cpus 只在 Linux 上可用")
        cpus = parse_cpu_list(args.cpus)
        os.sched_setaffinity(0, cpus)
        print(f"==> pinned to CPUs {format_cpu_list(sorted(os.sched_getaffinity(0)))}", flush=True)
    if args.report_only:
        if not RESULTS_PATH.exists():
            raise SystemExit(f"找不到 {RESULTS_PATH}；请先运行 benchmark。")
        results = json.loads(RESULTS_PATH.read_text(encoding="utf-8"))
    else:
        results = run_all(args)
    generate_reports(results)
    print(f"==> wrote reports to {REPORTS_DIR}", flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
