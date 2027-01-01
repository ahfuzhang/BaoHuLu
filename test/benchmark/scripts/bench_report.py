#!/usr/bin/env python3
"""Run the BaoHuLu serialization benchmarks and generate Markdown/SVG reports.

The script is intentionally dependency-free (Python 3 standard library only).
It runs each Go benchmark package with `go test -bench`, runs the native C++
simdjson binary, the Rust crate in rust/ and the C# BenchmarkDotNet classes in
csharp/, stores raw output plus a normalized JSON result file, and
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

# Prose for the Rust libraries. `{{kind:lib:Benchmark}}` placeholders are filled
# from the current results (see fill_placeholders), so numbers stay in sync when
# the suite is rerun or run on another platform. Profile percentages quoted in
# why_faster come from CPU profiles taken on the Apple M5 host (`go test
# -cpuprofile` for BaoHuLu, macOS `sample` for the Rust binary) and are labelled so.
RUST_CONCLUSION = (
    "- **Rust 库对比**：JSON 方面，sonic-rs 的 AllTypes 编码为 BaoHuLu 的 {{ratio:sonic_rs:AllTypes_JSONEncode}}、"
    "ValueTypes 编码为 {{ratio:sonic_rs:ValueTypes_JSONEncode}}；AllTypes 解码 simd-json 为 BaoHuLu 的 "
    "{{ratio:simd_json:AllTypes_JSONDecode}}、sonic-rs 为 {{ratio:sonic_rs:AllTypes_JSONDecode}}，"
    "ValueTypes 解码 sonic-rs 为 {{ratio:sonic_rs:ValueTypes_JSONDecode}}、simd-json 为 {{ratio:simd_json:ValueTypes_JSONDecode}}"
    "（BaoHuLu 的 JSON 解码用单遍读取器 `jsonscan`），"
    "但 AllTypes 解码要 {{allocs:simd_json:AllTypes_JSONDecode}}～{{allocs:sonic_rs:AllTypes_JSONDecode}} allocs/op"
    "（BaoHuLu {{allocs:baohulu:AllTypes_JSONDecode}}）。Protobuf 方面，quick-protobuf 的 AllTypes 编码为 BaoHuLu 的 "
    "{{ratio:quick_protobuf:AllTypes_ProtobufEncode}}、prost 为 {{ratio:prost:AllTypes_ProtobufEncode}}；其余 3 个 Protobuf 维度 "
    "BaoHuLu 领先：ValueTypes 编码 {{ns:baohulu:ValueTypes_ProtobufEncode}} ns/op（prost {{ns:prost:ValueTypes_ProtobufEncode}}、"
    "quick-protobuf {{ns:quick_protobuf:ValueTypes_ProtobufEncode}}），AllTypes 解码 {{ns:baohulu:AllTypes_ProtobufDecode}} ns/op"
    "（quick-protobuf {{ns:quick_protobuf:AllTypes_ProtobufDecode}}、prost {{ns:prost:AllTypes_ProtobufDecode}}；"
    "即使是零拷贝 `Cow` 版本 {{ns:quick_protobuf:AllTypes_ProtobufDecodeBorrowed}}、hashbrown 版本 "
    "{{ns:quick_protobuf:AllTypes_ProtobufDecodeHashbrown}} ns/op 也仍落后）。这与 BaoHuLu `Readonly*` + `Reset()` 复用 map/slice 容量的 "
    "设计一致（{{allocs:baohulu:AllTypes_ProtobufDecode}} allocs/op），而 Rust 库在“每次新建对象”的口径下要逐条分配。"
    "Rust 编码领先的主因是 map 迭代：2026-12-26 Apple M5 拆解实验中，遍历一个 map entry Go 需要 4.24 ns（每个元素一次非内联的 "
    "`runtime.mapIterNext`），Rust 只要 0.51 ns；2026-12-31 的 profile 中 BaoHuLu AllTypes Protobuf 编码（约 40 µs）61% 的时间"
    "花在 map 迭代上，写字节约 15 µs，已少于 quick-protobuf（≈30 µs），而 quick-protobuf 遍历 map 的次数反而多 1.8 倍。"
    "JSON 编码的 profile 中 map 迭代也约占 BaoHuLu 的 21%。剩下可做的是减少 map 遍历次数：`next`/`children` 这类含 map 的嵌套消息"
    "仍先 `ProtobufSize()` 再写入（约占 28%），改为先预留长度前缀、写完后回填即可省掉第二遍。"
)

RUST_SONIC_IMPLEMENTATION = (
    "CloudWeGo（字节跳动）的 Rust 版 sonic：serde 兼容、基于 SIMD（aarch64 NEON；x86 上需要 "
    "`-C target-cpu=native` 才启用 AVX2）的 JSON 库。解码时直接从 JSON 字节流驱动 serde visitor 写入结构体，"
    "不构建中间 tape/DOM；编码用 SIMD（16/32 字节一组）检查需要转义的字符，整数用 itoa、浮点用 zmij 格式化，"
    "并通过 `WriteExt::reserve_with` 预留容量后直接写入调用方的 `Vec<u8>`。"
    "本 benchmark 与 simd-json 共用 `rust/src/json_model.rs` 中同一份手写 serde 模型（字段名与 Go 模型的 JSON tag 一致，"
    "map 为 `std::collections::HashMap`，`next` 为 `Option<Box<AllTypes>>`，bytes 用 base64 newtype，零值省略）。"
    "编码复用调用方 buffer；解码每次构造新的结构体，字符串/bytes/map key 都从输入复制，与 Go 第三方库口径一致。"
)
RUST_SONIC_NOTES = (
    "AllTypes 编码 {{ns:sonic_rs:AllTypes_JSONEncode}} ns/op（BaoHuLu 的 {{ratio:sonic_rs:AllTypes_JSONEncode}}），"
    "0 allocs/op；ValueTypes 编码 {{ns:sonic_rs:ValueTypes_JSONEncode}} ns/op，与 BaoHuLu（{{ns:baohulu:ValueTypes_JSONEncode}} ns/op）"
    "基本持平（{{ratio:sonic_rs:ValueTypes_JSONEncode}}）。解码：AllTypes 为 BaoHuLu 的 {{ratio:sonic_rs:AllTypes_JSONDecode}}"
    "（{{allocs:sonic_rs:AllTypes_JSONDecode}} allocs/op、~{{kb:sonic_rs:AllTypes_JSONDecode}}/op，BaoHuLu 为 "
    "{{allocs:baohulu:AllTypes_JSONDecode}} allocs/op；同口径下 simd-json 为 {{ratio:simd_json:AllTypes_JSONDecode}}），"
    "ValueTypes 为 {{ratio:sonic_rs:ValueTypes_JSONDecode}}（0 allocs/op，simd-json 为 {{ratio:simd_json:ValueTypes_JSONDecode}}）。"
    "AllTypes 解码的分配来自 map key 字符串、`Tags`、`m13` 的 bytes 以及每个 map 自身，"
    "这是“每次解码新建对象”口径下的固有成本。"
)
RUST_SONIC_WHY = {
    "AllTypes_JSONEncode": (
        "Apple M5（darwin/arm64）上的 CPU profile：BaoHuLu `AllTypes.ToJSON` 约 21% 时间在 Go 运行时 map 迭代（`runtime.mapIterNext`，每个元素一次非内联调用），"
        "约 25% 在 `strconv.AppendInt/AppendUint`（10 个整数 key map 的 key 和值），约 17% 在逐字节查表转义的 `utils.EncodeJSONString`。"
        "sonic-rs 的 serde 派生代码按具体类型单态化，`HashMap` 迭代和 itoa 整数格式化都内联进序列化代码，profile 热点只剩 "
        "SIMD 字符串转义（`serialize_str`）和 memcpy；输出用 `reserve_with` 预留后裸指针写入复用 buffer，0 allocs/op。"
    ),
    "ValueTypes_JSONEncode": (
        "serde 单态化的序列化代码直接写入复用 buffer，14 个标量字段用 itoa/zmij 格式化，0 allocs/op。"
    ),
    "AllTypes_JSONDecode": (
        "sonic-rs 不建 AST/tape，SIMD 扫描字符串和空白后直接由 serde visitor 写入目标结构体；"
        "BaoHuLu (golang) 也是单遍读取（`jsonscan`），但不用 SIMD，并把字符串拷贝进 arena。sonic-rs 每次解码都要重新分配 map/字符串"
        "（{{allocs:sonic_rs:AllTypes_JSONDecode}} allocs/op）。"
    ),
    "ValueTypes_JSONDecode": (
        "232 字节的纯标量消息：serde 生成的字段匹配 + SIMD 空白/字符串扫描直接写入结构体，0 allocs/op。"
    ),
}

RUST_SIMD_JSON_IMPLEMENTATION = (
    "simdjson 的 Rust 移植（simd-lite）：stage 1 用 SIMD 一次性定位结构字符并校验 UTF-8，stage 2 生成 tape，"
    "serde 反序列化再遍历 tape 写入结构体。它在原地反转义字符串，因此 API 需要可变输入 `&mut [u8]`："
    "主指标每次迭代把 canonical 输入拷贝到复用的 `Vec<u8>`（这次拷贝计入计时），并复用 `simd_json::Buffers`"
    "（结构索引与字符串缓冲）；不复用的 `clone()` + `from_slice` 放在附录。编码走 serde 序列化器，字符串转义使用 "
    "`value-trait` 的 SIMD 扫描（aarch64 NEON / x86 AVX2·SSE2），整数/浮点用 itoa/ryu；主指标用 `to_writer` 写入复用的 "
    "`Vec<u8>`（经由通用 `io::Write`），分配版 `to_vec` 放在附录。与 sonic-rs 共用同一份 serde 模型（`rust/src/json_model.rs`）。"
)
RUST_SIMD_JSON_NOTES = (
    "AllTypes 解码为 BaoHuLu 的 {{ratio:simd_json:AllTypes_JSONDecode}}（Rust 库中最快），"
    "B/op 约 {{kb:simd_json:AllTypes_JSONDecode}}（每次解码新建的 tape + 结构体内容），{{allocs:simd_json:AllTypes_JSONDecode}} allocs/op；"
    "ValueTypes 解码为 {{ratio:simd_json:ValueTypes_JSONDecode}}，每次仍分配 1 次 tape。不复用输入拷贝和 `Buffers` 的附录版本在 AllTypes 上"
    "几乎没有差别（{{ns:simd_json:AllTypes_JSONDecodeNoReuse}} ns/op），在 ValueTypes 上则慢约一倍"
    "（{{ns:simd_json:ValueTypes_JSONDecodeNoReuse}} vs {{ns:simd_json:ValueTypes_JSONDecode}} ns/op），小消息上缓冲复用很重要。"
    "编码 AllTypes 为 BaoHuLu 的 {{ratio:simd_json:AllTypes_JSONEncode}}、ValueTypes 为 {{ratio:simd_json:ValueTypes_JSONEncode}}，"
    "明显慢于同为 serde + SIMD 转义的 sonic-rs（AllTypes {{ns:simd_json:AllTypes_JSONEncode}} vs {{ns:sonic_rs:AllTypes_JSONEncode}} ns/op）；"
    "主指标的 `to_writer` 经由通用 `io::Write` 写入，附录中分配版 `to_vec`（内部直接写 `Vec`）反而更快"
    "（AllTypes {{ns:simd_json:AllTypes_JSONEncodeAlloc}} ns/op）。"
)
RUST_SIMD_JSON_WHY = {
    "AllTypes_JSONDecode": (
        "stage 1 用 SIMD 一次性完成结构索引和 UTF-8 校验，字符串在输入缓冲内原地反转义；"
        "serde 单态化代码随后顺序遍历 tape 写入结构体。BaoHuLu (golang) 的 `jsonscan` 不建 tape，逐字节单遍读取并直接写字段；"
        "simd-json 每次要拷贝 128 KB 输入、为 map/字符串分配内存。"
    ),
    "ValueTypes_JSONDecode": (
        "232 字节输入上 SIMD 结构索引和 serde 单态化字段匹配的固定开销很低；`Buffers` 复用后每次只分配 1 次 tape。"
    ),
    "AllTypes_JSONEncode": (
        "serde 单态化的序列化代码直接写入复用 buffer（0 allocs/op），字符串转义用 SIMD 扫描，整数/浮点用 itoa/ryu。"
    ),
    "ValueTypes_JSONEncode": (
        "serde 单态化的序列化代码直接写入复用 buffer，0 allocs/op。"
    ),
}

RUST_PROST_IMPLEMENTATION = (
    "Rust 生态事实标准的 protobuf 实现（tonic 默认使用）。`prost-build` 从 `proto/bench.proto` 生成普通 Rust struct"
    "（`String`/`Vec<u8>`/`std::collections::HashMap`，递归字段为 `Option<Box<AllTypes>>`）和 `#[derive(Message)]` "
    "展开的编解码代码，无反射。`encode` 先计算 `encoded_len()` 检查容量，再写入复用的 `Vec<u8>`；嵌套消息和 map entry "
    "的长度前缀在写入时再计算一次。prost 会省略 map entry 中等于默认值的 key/value（例如 key 为 0），"
    "所以 AllTypes 输出为 80,717 字节，比 canonical 少 122 字节，语义一致（MB/s 仍按 canonical 80,839 字节计算）。"
    "附录包含分配版 `encode_to_vec` 和复用消息的 `clear()` + `merge()` 解码。"
)
RUST_PROST_NOTES = (
    "AllTypes 编码为 BaoHuLu 的 {{ratio:prost:AllTypes_ProtobufEncode}}（基本持平）；Apple M5 上的 profile 中约 44% 时间在非内联的 "
    "`prost::encoding::varint::encode_varint`（逐字节 `BufMut::put_u8`）。ValueTypes 编码 {{ns:prost:ValueTypes_ProtobufEncode}} ns/op"
    "（BaoHuLu {{ns:baohulu:ValueTypes_ProtobufEncode}} ns/op：BaoHuLu 对纯值类型消息按生成期已知的最大长度一次预留、单遍写入，"
    "省掉了 `encoded_len()` 这一遍）。AllTypes 解码为 BaoHuLu 的 {{ratio:prost:AllTypes_ProtobufDecode}}"
    "（{{allocs:prost:AllTypes_ProtobufDecode}} allocs/op，BaoHuLu 为 {{allocs:baohulu:AllTypes_ProtobufDecode}}）；"
    "复用消息的 `clear()+merge()` 附录为 {{ns:prost:AllTypes_ProtobufDecodeReuse}} ns/op，只保留了顶层容量，"
    "嵌套消息、map 条目和字符串每次仍重新分配（{{allocs:prost:AllTypes_ProtobufDecodeReuse}} allocs/op）。"
    "ValueTypes 解码为 BaoHuLu 的 {{ratio:prost:ValueTypes_ProtobufDecode}}。"
)
RUST_PROST_WHY = {
    "AllTypes_ProtobufEncode": (
        "prost 同样享有 Rust `HashMap` 内联迭代的低成本（见 quick-protobuf 报告中的拆解：Go 4.24 ns/entry，Rust 0.51 ns/entry），"
        "但 Apple M5 上的 profile 显示它约 44% 时间在非内联的 `encode_varint`（逐字节 `BufMut::put_u8`），写字节部分明显慢于 "
        "quick-protobuf，把 map 迭代上的优势基本抵消，因此只比 BaoHuLu 略快；另外 prost 省略 map entry 中的默认 key，少写 122 字节。"
    ),
    "ValueTypes_ProtobufEncode": (
        "14 个标量字段的 `encoded_len` + 写入内联为直线代码，写入复用 `Vec<u8>`（`BufMut`）。"
    ),
    "ValueTypes_ProtobufDecode": (
        "`decode` 对每个字段号生成内联的 `match` 分派和 varint/fixed 读取，纯标量消息 0 allocs/op。"
    ),
    "AllTypes_ProtobufDecode": (
        "生成的 `merge_field` 直接按字段号分派并内联 varint 读取；但每次解码都要新建 map、字符串和嵌套消息。"
    ),
}

RUST_QPB_IMPLEMENTATION = (
    "纯 Rust 的 protobuf 实现，`pb-rs` 在构建时生成 struct 与 `MessageRead`/`MessageWrite` 实现"
    "（按完整 tag 值 `match` 分派、直接读写，无反射）。pb-rs 默认生成借用输入的 `Cow<'a, str>`/`Cow<'a, [u8]>`"
    "（零拷贝）；为了与其它库“字符串/bytes 从输入复制”的口径一致，主指标使用 `dont_use_cow` 生成的 owned 版本"
    "（`String`/`Vec<u8>`，map 为 `std::collections::HashMap`），零拷贝版本和 `hashbrown`（foldhash）map 版本放在附录。"
    "编码先调用 `get_size()`，再通过 `Writer<BytesWriter>` 写入复用的字节切片（size 计算计入计时，"
    "与 Go 套件的 `fastpb.Size + FastWrite` 口径一致）；输出与 canonical 等长（80,839 字节）。"
)
RUST_QPB_NOTES = (
    "AllTypes 编码 {{ns:quick_protobuf:AllTypes_ProtobufEncode}} ns/op（BaoHuLu 的 {{ratio:quick_protobuf:AllTypes_ProtobufEncode}}），"
    "ValueTypes 编码 {{ns:quick_protobuf:ValueTypes_ProtobufEncode}} ns/op（BaoHuLu 的 {{ratio:quick_protobuf:ValueTypes_ProtobufEncode}}；"
    "`get_size()` + 带边界检查的 `BytesWriter` 写入，对 59 字节消息固定开销偏高）。AllTypes 解码为 BaoHuLu 的 "
    "{{ratio:quick_protobuf:AllTypes_ProtobufDecode}}（{{allocs:quick_protobuf:AllTypes_ProtobufDecode}} allocs/op）；"
    "附录中零拷贝 `Cow` 版本降到 {{allocs:quick_protobuf:AllTypes_ProtobufDecodeBorrowed}} allocs/op、"
    "{{ns:quick_protobuf:AllTypes_ProtobufDecodeBorrowed}} ns/op，只把 map 换成 hashbrown（foldhash）的版本为 "
    "{{ns:quick_protobuf:AllTypes_ProtobufDecodeHashbrown}} ns/op（主指标 {{ns:quick_protobuf:AllTypes_ProtobufDecode}} ns/op），"
    "说明逐条复制字符串/bytes 和 std SipHash-1-3 哈希插入 map 都是 AllTypes 解码的显著成本；但单独去掉其中任一项后仍慢于 BaoHuLu"
    "（{{ns:baohulu:AllTypes_ProtobufDecode}} ns/op），差距主要与 BaoHuLu `Readonly*` + `Reset()` 复用 map/slice 容量有关"
    "（{{allocs:baohulu:AllTypes_ProtobufDecode}} allocs/op）。"
    "ValueTypes 解码为 BaoHuLu 的 {{ratio:quick_protobuf:ValueTypes_ProtobufDecode}}。"
)
RUST_QPB_WHY = {
    "AllTypes_ProtobufEncode": (
        "两者做的是同一类工作（每个 map entry 都写 tag、长度、key、value），而且 quick-protobuf 做得更多："
        "`get_size()` 先算整棵树，写 `next`/`children` 时 `Writer::write_message` 又各算一次，每次编码共遍历 map entry "
        "12,726 次，BaoHuLu 只需 7,070 次（顶层 1 次，`next`、`children[0]` 各 2 次）。2026-12-26 在 Apple M5 上的拆解实验："
        "只遍历一遍全部 4,243 个 map entry、不编码，Go 需要 18.0 µs（4.24 ns/entry，`for range` 每个元素一次非内联的 "
        "`runtime.mapIterNext` 调用），Rust 只要 2.18 µs（0.51 ns/entry，hashbrown 迭代器内联为按控制字节组的位掩码扫描）。"
        "按访问次数折算，map 迭代在 BaoHuLu 中约占 25~30 µs（2026-12-31 Apple M5 Ultra profile：约 61%），在 quick-protobuf 中约 6.5 µs。"
        "2026-12-31 起 BaoHuLu 写字节的部分（tag 在生成时展开为字节常量、`AppendVarint` 的 1 字节快路径内联、ValueTypes 这类"
        "定长标量 message 单遍写入后回填长度）降到约 15 µs，已少于 quick-protobuf 的约 30 µs；剩下的差距全部来自 Go 的 map 迭代开销，"
        "而不是 quick-protobuf 少做了工作。"
        "（整棵树的 size 计算：quick-protobuf `get_size()` 4.45 µs，BaoHuLu `ProtobufSize()` 20.0 µs，差别同样主要来自 map 迭代。）"
    ),
    "ValueTypes_ProtobufEncode": (
        "生成代码对 14 个标量字段直接 `write_with_tag`，`get_size` + 写入全部内联。"
    ),
    "ValueTypes_ProtobufDecode": (
        "`from_reader` 按完整 tag 值 `match` 分派，每个字段一次内联读取，0 allocs/op。"
    ),
    "AllTypes_ProtobufDecode": (
        "按完整 tag 值 `match` 分派、packed 字段直接读取；但每次解码都会新建 map、字符串和嵌套消息。"
    ),
}

RUST_BHL_IMPLEMENTATION = (
    "本仓库 `templates/rust` 生成的代码（`gen/baohulu_rust`），运行库为 `dependencies/rust/baohulu`。每个 message 生成写类型 "
    "`X`（`to_protobuf` / `to_json` 追加到复用的 `Vec<u8>`）和只读类型 `ReadonlyX<'a>`（`from_protobuf` / `from_json`）。"
    "只读类型的 string/bytes 是借用输入的 `Cow<'a, ...>`（protobuf 零拷贝；JSON 中含转义的字符串和 base64 解码出的 bytes 才分配），"
    "借用检查保证输入比解码结果活得久；`reset()` 清空字段但保留 map/Vec 容量，并把嵌套 message（递归的 `next`、"
    "`children` 的值）放进内部对象池复用。每个字段只调用一次运行库的泛型 helper（codec 标记类型作为类型参数、tag 作为 const 泛型），"
    "由 rustc 单态化并内联；读写游标从不以引用形式传给非内联函数，整段编解码函数里游标都在寄存器中。"
    "map 为 `std::collections::HashMap` + foldhash（每进程随机种子）。"
)
RUST_BHL_NOTES = (
    "解码与 Go 版 BaoHuLu 同口径：复用同一个只读对象，每次迭代 `reset()` 后解码"
    "（AllTypes Protobuf 解码 {{allocs:baohulu_rust:AllTypes_ProtobufDecode}} allocs/op，"
    "JSON 解码 {{allocs:baohulu_rust:AllTypes_JSONDecode}} allocs/op：含转义的字符串和 base64 bytes 的缓冲区由 `reset()` 还给每线程池后复用）。"
    "附录给出每次新建对象（`*DecodeFresh`）和“解码后拷贝为 owned 写类型”（`AllTypes_ProtobufDecodeOwned`，与其它 Rust 库"
    "从输入复制字符串的口径相同）的数字。Protobuf 编码单遍写入：嵌套 message 和 map entry 的长度前缀先占 1 字节、写完回填，"
    "标量 map entry 不超过 127 字节，永远不需要计算 size；连续的标量字段合成一组，按编译期求出的最大长度只做一次容量检查。"
)
RUST_BHL_WHY = {
    "AllTypes_JSONEncode": (
        "与 Go 版同样逐字段追加到复用 buffer，但：map 迭代被内联为 hashbrown 按控制字节组的位掩码扫描（Go 每个元素一次非内联的 "
        "`runtime.mapIterNext`，约占 Go `ToJSON` 的 21%）；整数格式化内联为两位查表；对象成员一律先写逗号、闭合时把第一个逗号改成 `{`，"
        "省去每个字段的“是否第一个成员”判断；写游标在整个函数内保存在寄存器中。"
    ),
    "AllTypes_JSONDecode": (
        "流式解析，不建 AST（Go 版同样单遍读取，用 `jsonscan`）；字段名按 8/4/2 字节字比较；"
        "字符串借用输入，只有含转义的字符串和 base64 bytes 才需要 owned 缓冲区，而 `reset()` 会把这些缓冲区还给每线程池供下次解码复用；"
        "`reset()` 同时保留 map 容量和嵌套 message 的容器，因此复用对象时为 {{allocs:baohulu_rust:AllTypes_JSONDecode}} allocs/op。"
    ),
    "ValueTypes_JSONEncode": (
        "14 个标量字段：整数两位查表格式化、浮点数用 ryu 最短表示（与 Go 输出逐字节一致），成员先写逗号最后回填 `{`，"
        "写游标在寄存器中，没有任何函数调用开销。"
    ),
    "ValueTypes_JSONDecode": (
        "单遍流式扫描直接写字段：读取器只有两个指针、整个循环在寄存器中；字段名字比较；整数逐位累加、浮点数走 Clinger 快速路径"
        "（尾数 < 2^53 且 |指数| ≤ 22 时一次乘/除即为正确舍入结果）。Go 版（`jsonscan`）同样单遍读取，"
        "并按 ToJSON 顺序预测字段名；差别在调用方式：Go 版每个成员调用一次非内联的 `Next` 和一个泛型 helper，"
        "游标经 `*Decoder` 在内存中读写。"
    ),
    "AllTypes_ProtobufEncode": (
        "单遍正向写入：map entry 与嵌套 message 的长度前缀先占 1 字节、写完回填（≥128 字节时整体后移一次），"
        "不需要先 `ProtobufSize()` 再写入的两遍遍历（Go 版 2026-12-31 起只对 ValueTypes 这类定长标量 message 单遍写入、回填长度，"
        "`next`/`children` 仍是两遍）；tag 在编译期算出、一次写入；"
        "标量 map entry 的长度前缀永远是 1 字节，整条 entry 只做一次容量检查；hashbrown 迭代内联。"
    ),
    "AllTypes_ProtobufDecode": (
        "字符串和 bytes 零拷贝借用输入（Go 版要复制进 arena）；`reset()` 复用 map 容量和嵌套 message（`next`、`children` 值）的对象池；"
        "map 首次填充前数出紧邻的同字段 entry 个数一次性 reserve；tag 和 varint 的 1~2 字节快速路径内联，读取器在寄存器中。"
    ),
    "ValueTypes_ProtobufEncode": (
        "与 Go 版同形：`to_protobuf` 是每个 message 一个非内联函数（`pb::encode` 内联生成的 `write_fields`），游标是局部变量；"
        "14 个标量字段合成一组，最大编码长度在编译期由各 codec 求和，只做一次容量检查，随后无检查写入。"
        "比 Go 版快在 store 次数：小于 128 的 varint、fixed32/float 与 tag 合成一次 store，14 个字段约 28 次 store 减到 17 次；"
        "Go 版每个字段 tag 与值分开写。（2026-12-26 之前 rust 版为 7.4 ns、慢于 Go 版：`pb::encode` 以 `&mut Writer` 调用非内联的 "
        "`write_pb`，4 个字的游标每次经内存传递；`Writer::new` 把 buffer 基址与长度合成一条 `ldp`，读到 `buf.clear()` 刚写入的长度，"
        "store-to-load forwarding 失败。现在先 `reserve` 再单独读取基址。）"
    ),
    "ValueTypes_ProtobufDecode": (
        "按完整 tag 值（字段号 + wire type）一次 match 分派为跳转表，varint 单字节快速路径内联，"
        "读取器两个指针始终在寄存器中；Go 版每字段还要额外检查 wire type。"
    ),
}

# Prose for BaoHuLu (csharp): code generated by templates/csharp, run by the
# BenchmarkDotNet suite in csharp/ (see run_csharp()) together with the C#
# ecosystem libraries below.
CSHARP_BHL_IMPLEMENTATION = (
    "`hulu -template.dir=builtin:csharp` 生成的代码（`csharp/gen/baohulu`），运行库为 QiWa.Common（默认引用 NuGet 包 0.3.0，本次实际使用的来源见下文“C# 构建与测量方式”）。"
    "每个 message 生成可写的 `AllTypes`（编码）和只读的 `ReadonlyAllTypes`（解码）两个 `partial struct`。"
    "编码直接向 `RentedBuffer`（`ArrayPool` 租借的 byte[]）追加 UTF-8 字节，字段名是 `\"...\"u8` 常量，不经过反射或 `Utf8JsonWriter`；"
    "protobuf 编码先预留上界并用局部游标写入定长字段，嵌套 message / map entry 先算 `ProtobufSize()` 再顺序写入。"
    "JSON 解码使用 QiWa.Common 的流式读取器 `QiWa.Common.Json.JsonReader`（ref struct，不建 DOM、不抛异常）："
    "成员名按长度 + 字比较，数字直接在 UTF-8 字节上解析（浮点数走 Clinger 快速路径），map/list 由 `JsonDecode.Map/List` 泛型 helper 读取"
    "（codec 结构体作为泛型参数，由 JIT 特化并内联）。protobuf 解码按字段号 `switch` 读取 varint/fixed。"
    "解码复用同一个 `Readonly*`，每次之后调用 `Reset()`：清空 map/list 但保留容量，嵌套 message 的 wrapper 置空、下次解码重新分配。"
)
CSHARP_BHL_NOTES = (
    "C# 版与 Go 版是同一套设计（写类型/只读类型分离、编码追加到调用方 buffer、解码复用 `Readonly*` + `Reset()`），"
    "JSON 解码两者都是单遍流式读取（Go 版用 `jsonscan`）。C# 的 AllTypes / ValueTypes JSON 解码分别为 "
    "BaoHuLu (golang) 的 {{ratio:baohulu_csharp:AllTypes_JSONDecode}} / {{ratio:baohulu_csharp:ValueTypes_JSONDecode}}。"
    ".NET 没有 Go 那样的 allocs/op 计数，表中 allocs/op 为 N/A；B/op 是 BenchmarkDotNet `MemoryDiagnoser` 统计的托管堆分配。"
    "AllTypes 解码每次分配 {{kb:baohulu_csharp:AllTypes_JSONDecode}}（JSON）/ {{kb:baohulu_csharp:AllTypes_ProtobufDecode}}（protobuf），"
    "Go 版为 {{kb:baohulu:AllTypes_JSONDecode}} / {{kb:baohulu:AllTypes_ProtobufDecode}}：Go 版把字符串集中分配在 arena 中，"
    "C# 版每个字符串单独分配，`Reset()` 还会丢弃嵌套 wrapper（复用 wrapper 会改变 `Reset()` 的语义，尚未采用）。"
    "C# 版 JSON 把 64 位整数写成带引号的字符串（AllTypes 多 3,060 字节、ValueTypes 多 10 字节），MB/s 仍按 canonical 大小计算。"
    "与 System.Text.Json、SpanJson、Google.Protobuf 等 C# 库的对比见全局报告的排行榜（标注 `(csharp)` 的库）。"
)
CSHARP_BHL_WHY = {
    "AllTypes_JSONDecode": (
        "单遍流式读取、直接写字段，不建 AST（Go 版同样单遍读取，用 `jsonscan`）；成员名按长度 + 字比较；"
        "数字直接在 UTF-8 字节上解析；map/list 由泛型 helper 读取（JIT 特化后内联）；短 ASCII 字符串（map key 等）经每线程缓存"
        "复用同一个 string 实例。代价是分配更多：{{kb:baohulu_csharp:AllTypes_JSONDecode}}/op，Go 版 {{kb:baohulu:AllTypes_JSONDecode}}/op。"
    ),
    "ValueTypes_JSONDecode": (
        "同样单遍流式读取 14 个标量字段：读取位置保存在局部变量中（.NET JIT 不会把经 `ref` 传入的结构体字段放进寄存器），"
        "`Peek` 对无空白的紧凑 JSON 有快速路径，0 B/op。"
    ),
    "AllTypes_ProtobufEncode": (
        "与 Go 版算法基本相同（`next`/`children` 先算 `ProtobufSize()` 再写入；Go 版 2026-12-31 起对 ValueTypes 这类定长标量 message "
        "改为单遍写入、回填长度，C# 版仍先算大小），差别在 map 遍历：Go 每个元素一次非内联的 "
        "`runtime.mapIterNext`（2026-12-26 Apple M5 实测 4.24 ns/entry；2026-12-31 profile 中约占 Go 版 AllTypes protobuf 编码 61% 时间），"
        "而 .NET `Dictionary` 的 struct 枚举器是对内部 entries 数组的顺序扫描，可被 JIT 内联。"
    ),
}

# Prose for the C# ecosystem libraries. They are the BenchmarkDotNet classes in
# csharp/Libraries/ (the same classes csharp/scripts/bench_report.py runs);
# implementation notes follow csharp/scripts/libraries.py. Numbers come from
# `{{kind:lib:Benchmark}}` placeholders so the text stays in sync with each run.
CSHARP_POCO_NOTE = (
    "POCO 模型 `csharp/Models/JsonModels.cs` 由 4 个 C# JSON 库共用（字段名与 canonical JSON 的 key 一致，枚举写整数、"
    "bytes 写 base64、null 省略），编码输入是参考解码器（System.Text.Json）从 canonical JSON 解出的同一个对象图；"
    "解码每次新建对象图，字符串/bytes/map key 从输入复制。"
)
CSHARP_STJ_IMPLEMENTATION = (
    ".NET 内置的官方 JSON 库，默认（反射）模式：首次使用时通过反射构建 `JsonTypeInfo` 元数据并缓存，之后由通用的 converter 状态机"
    "读写 `Utf8JsonWriter` / `Utf8JsonReader`；属性名匹配使用按 UTF-8 前 8 字节打包成 `ulong` 的缓存 + 字典回退。"
    "选项：`WhenWritingNull` 忽略 null、`UnsafeRelaxedJsonEscaping`（默认 encoder 会把非 ASCII 和 HTML 敏感字符写成 Unicode 转义，输出变长）。"
    "编码复用同一个 `Utf8JsonWriter`（`Reset`）和 `ArrayBufferWriter`；分配版 `SerializeToUtf8Bytes` 在附录。"
    + CSHARP_POCO_NOTE
)
CSHARP_STJ_NOTES = (
    "AllTypes JSON 编码为 BaoHuLu (golang) 的 {{ratio:system_text_json:AllTypes_JSONEncode}}"
    "（BaoHuLu (csharp) 为 {{ratio:baohulu_csharp:AllTypes_JSONEncode}}），复用 writer 后每次只分配 {{bytes:system_text_json:AllTypes_JSONEncode}}；"
    "ValueTypes 编码 {{ns:system_text_json:ValueTypes_JSONEncode}} ns/op。解码走通用 converter 状态机 + 反射元数据，每次新建对象图："
    "AllTypes 解码为 {{ratio:system_text_json:AllTypes_JSONDecode}}、分配 {{kb:system_text_json:AllTypes_JSONDecode}}/op"
    "（BaoHuLu (csharp) 复用 `Readonly*` 为 {{kb:baohulu_csharp:AllTypes_JSONDecode}}/op），"
    "ValueTypes 解码 {{ns:system_text_json:ValueTypes_JSONDecode}} ns/op（BaoHuLu (golang) {{ns:baohulu:ValueTypes_JSONDecode}} ns/op）。"
    "与 source generator 版的差别见 [System.Text.Json source-gen 报告](system_text_json_sourcegen.md)。"
)
CSHARP_STJ_SG_IMPLEMENTATION = (
    "System.Text.Json 的 Roslyn 源生成器（`JsonSerializerContext`）在编译期生成元数据和序列化“快速路径”"
    "（直接调用 `writer.WritePropertyName` / `WriteNumber` 的代码），省掉反射和启动开销，并支持 Native AOT；"
    "反序列化仍走通用 converter（源生成器只为序列化生成快速路径）。选项、writer 复用和解码方式与反射版相同，"
    "只是传入编译期生成的 `JsonTypeInfo<T>`。" + CSHARP_POCO_NOTE
)
CSHARP_STJ_SG_NOTES = (
    "AllTypes / ValueTypes 编码 {{ns:system_text_json_sourcegen:AllTypes_JSONEncode}} / {{ns:system_text_json_sourcegen:ValueTypes_JSONEncode}} ns/op，"
    "反射版为 {{ns:system_text_json:AllTypes_JSONEncode}} / {{ns:system_text_json:ValueTypes_JSONEncode}} ns/op；"
    "解码 {{ns:system_text_json_sourcegen:AllTypes_JSONDecode}} / {{ns:system_text_json_sourcegen:ValueTypes_JSONDecode}} ns/op，"
    "反射版为 {{ns:system_text_json:AllTypes_JSONDecode}} / {{ns:system_text_json:ValueTypes_JSONDecode}} ns/op。"
    "元数据缓存建立之后，稳态吞吐与反射版基本相同（以往的 C# 套件运行中两者差 1%–2%，先后顺序会互换）；"
    "源生成器的价值主要在启动时间和 Native AOT，而不是稳态吞吐。"
)
CSHARP_NEWTONSOFT_IMPLEMENTATION = (
    "Json.NET，.NET 生态下载量最大的 JSON 库。基于 UTF-16 的 `TextWriter` / `TextReader`，通过反射 + 缓存的 contract"
    "（`JsonObjectContract`）和委托访问属性；`JsonTextReader` 读到的基础类型值经 `object`（`reader.Value`）装箱后再转换，"
    "map 的非字符串 key 通过 `TypeConverter` 与字符串互转。为了与其它库处理同一份 UTF-8 字节，编码经 UTF-8 `StreamWriter` 写入复用的 "
    "`MemoryStream`（每次一个轻量 `JsonTextWriter`，它不能 reset），解码经 UTF-8 `StreamReader` 读取，UTF-8 ↔ UTF-16 转码计入计时；"
    "直接输出 `string` 的 `JsonConvert.SerializeObject` 在附录。" + CSHARP_POCO_NOTE
)
CSHARP_NEWTONSOFT_NOTES = (
    "AllTypes 编码 / 解码为 BaoHuLu (golang) 的 {{ratio:newtonsoft_json:AllTypes_JSONEncode}} / {{ratio:newtonsoft_json:AllTypes_JSONDecode}}，"
    "分别分配 {{kb:newtonsoft_json:AllTypes_JSONEncode}} / {{kb:newtonsoft_json:AllTypes_JSONDecode}}/op；"
    "ValueTypes 编码 / 解码为 {{ratio:newtonsoft_json:ValueTypes_JSONEncode}} / {{ratio:newtonsoft_json:ValueTypes_JSONDecode}}。"
    "差距来自 UTF-16 管线（UTF-8 转码）、反射 contract、基础类型装箱和 map key 的字符串互转；"
    "附录中不经 UTF-8 转码的 `JsonConvert.SerializeObject` 为 {{ns:newtonsoft_json:AllTypes_JSONEncodeToString}} ns/op、"
    "{{kb:newtonsoft_json:AllTypes_JSONEncodeToString}}/op，也没有更快。"
)
CSHARP_SPANJSON_IMPLEMENTATION = (
    "基于 `Span<T>` 的 UTF-8 / UTF-16 双模式序列化器。首次使用时用表达式树为每个类型编译专用 formatter，"
    "成员名内联为 UTF-8 常量；反序列化按成员名长度分组，再用整数分块比较做 switch 匹配（类似自动机），直接在 UTF-8 字节上解析数字和字符串，"
    "没有通用 tokenizer 这一层。自定义 resolver：原始大小写、忽略 null、枚举写整数、`byte[]` 写 base64。"
    "编码主指标为 `SerializeToArrayPool`（从 `ArrayPool` 租借 buffer，计时内归还），返回新数组的 `Serialize` 在附录。"
    + CSHARP_POCO_NOTE
)
CSHARP_SPANJSON_NOTES = (
    "C# 第三方 JSON 库中解码最快的一个：AllTypes 解码为 BaoHuLu (golang) 的 {{ratio:spanjson:AllTypes_JSONDecode}}"
    "（BaoHuLu (csharp) 为 {{ratio:baohulu_csharp:AllTypes_JSONDecode}}），每次新建对象图、分配 {{kb:spanjson:AllTypes_JSONDecode}}/op；"
    "ValueTypes 解码 {{ns:spanjson:ValueTypes_JSONDecode}} ns/op（BaoHuLu (golang) {{ns:baohulu:ValueTypes_JSONDecode}}、"
    "BaoHuLu (csharp) {{ns:baohulu_csharp:ValueTypes_JSONDecode}} ns/op）。"
    "编码 AllTypes 为 {{ratio:spanjson:AllTypes_JSONEncode}}、ValueTypes {{ns:spanjson:ValueTypes_JSONEncode}} ns/op；"
    "`SerializeToArrayPool` 要从池中租借并在结束时归还 buffer，AllTypes 每次仍分配 {{bytes:spanjson:AllTypes_JSONEncode}}。"
)
CSHARP_SPANJSON_WHY = {
    "AllTypes_JSONDecode": (
        "SpanJson 为 `JsonAllTypes` 编译了专用 formatter：成员名按长度分组后做整数分块比较，数字/字符串直接在 UTF-8 字节上解析，"
        "不经过通用 tokenizer；BaoHuLu (golang) 的 `jsonscan` 同样单遍读取，但每个嵌套 message / map / repeated 字段都经一次泛型 helper，"
        "字符串先拷进 arena。SpanJson 每次解码要新建完整的对象图（{{kb:spanjson:AllTypes_JSONDecode}}/op）。"
    ),
}
CSHARP_UTF8JSON_IMPLEMENTATION = (
    "neuecc 的 UTF-8 直写序列化器：运行时用 IL Emit 为每个类型生成 formatter，属性名预编码成 UTF-8 字节常量，"
    "反序列化用基于 `ulong` 分块比较的自动机（AutomataDictionary）匹配属性名。resolver：枚举写底层整数 + `StandardResolver.ExcludeNull`。"
    "编码主指标为 `SerializeUnsafe`（返回内部线程静态 buffer 的切片，库的免分配 API），返回新数组的 `Serialize` 在附录；"
    "项目自 2018 年起停止维护，但仍能在 .NET 10 上运行。" + CSHARP_POCO_NOTE
)
CSHARP_UTF8JSON_NOTES = (
    "AllTypes 解码为 BaoHuLu (golang) 的 {{ratio:utf8json:AllTypes_JSONDecode}}（{{kb:utf8json:AllTypes_JSONDecode}}/op），"
    "ValueTypes 解码 {{ns:utf8json:ValueTypes_JSONDecode}} ns/op。AllTypes 编码为 {{ratio:utf8json:AllTypes_JSONEncode}}，"
    "但 `SerializeUnsafe` 每次仍分配 {{kb:utf8json:AllTypes_JSONEncode}}：内部线程静态 buffer 默认只有 64 KB，"
    "128 KB 的输出每次都要扩容复制（根据分配量与 buffer 大小推断）；ValueTypes 编码 {{ns:utf8json:ValueTypes_JSONEncode}} ns/op、0 分配。"
)
CSHARP_GPB_IMPLEMENTATION = (
    "官方 C# protobuf 运行时（Grpc.Tools 调用 protoc 从 `csharp/proto/bench_google.proto` 生成，与 `proto/bench.proto` 只差 "
    "`csharp_namespace`）。生成的 `WriteTo` / `MergeFrom` / `CalculateSize` 基于 `ref struct` 的 `WriteContext` / `ParseContext` 直接读写 span；"
    "map 字段为 `MapField<K,V>` + 预生成的 `MapField.Codec`。Protobuf 编码主指标为 `CalculateSize()` + `WriteTo(Span<byte>)` 写入复用的 "
    "byte[]（size 计算计入计时，与 Go 的 `MarshalAppend` 口径相同），`ToByteArray()` 在附录；解码为 `Parser.ParseFrom(ReadOnlySpan<byte>)`，"
    "C# 运行时没有 Clear/Reset，每次新建消息。它会省略 map entry 中值为 0 的 key（proto3 合法），AllTypes 输出比 canonical 少 122 字节。"
    "JSON 维度用官方 `JsonFormatter` / `JsonParser`（proto3 JSON 映射，基于描述符反射，经 UTF-16 `TextWriter` / `TextReader`；"
    "设置为保留 proto 字段名、枚举写整数）：它的输出不是 canonical JSON——64 位整数加引号、`:` / `,` 后带空格、"
    "`Child.child_id` 用 proto 字段名，AllTypes 输出约 149 KB；JSON 解码读的是它自己的输出，MB/s 仍按 canonical 大小计算。"
)
CSHARP_GPB_NOTES = (
    "Protobuf：AllTypes 编码 / 解码为 BaoHuLu (golang) 的 {{ratio:google_protobuf_csharp:AllTypes_ProtobufEncode}} / "
    "{{ratio:google_protobuf_csharp:AllTypes_ProtobufDecode}}（BaoHuLu (csharp) 为 {{ratio:baohulu_csharp:AllTypes_ProtobufEncode}} / "
    "{{ratio:baohulu_csharp:AllTypes_ProtobufDecode}}）：`MapField` 的每个 entry 都要经泛型 codec 计算大小并写入，"
    "解码时每个 map entry / 嵌套消息都新建对象（{{kb:google_protobuf_csharp:AllTypes_ProtobufDecode}}/op）。"
    "ValueTypes 编码 {{ns:google_protobuf_csharp:ValueTypes_ProtobufEncode}} ns/op（含 `CalculateSize()`）、"
    "解码 {{ns:google_protobuf_csharp:ValueTypes_ProtobufDecode}} ns/op；protoc 生成的写入代码用常量 tag 字节和 1 字节 varint 快路径，"
    "但写入位置 `state.position` 经 `ref` 保存在内存中，每写一个字节都要 load/store 一次。"
    "JSON（`JsonFormatter` / `JsonParser`）是本报告中最慢的 C# JSON 实现：AllTypes 编码 / 解码为 BaoHuLu (golang) 的 "
    "{{ratio:google_protobuf_csharp:AllTypes_JSONEncode}} / {{ratio:google_protobuf_csharp:AllTypes_JSONDecode}}，解码分配 "
    "{{kb:google_protobuf_csharp:AllTypes_JSONDecode}}/op——描述符反射、字段值装箱、UTF-16 管线，并严格实现 proto3 JSON 映射；"
    "它的定位是互操作而不是性能。"
)
CSHARP_PBNET_IMPLEMENTATION = (
    "最流行的 code-first protobuf 库（v3）。类型由 protobuf-net.BuildTools 源生成器从 `csharp/proto/bench_pbnet.proto` 生成"
    "（带 `[ProtoContract]` / `[ProtoMember]`），序列化逻辑由 `RuntimeTypeModel` 在运行时通过 IL Emit 生成。"
    "编码主指标为 `Serializer.Serialize(Stream, T)` 写入复用的 `MemoryStream`（子消息先写入内部缓冲再回填长度前缀）；"
    "`IBufferWriter` 版本不能回填，只能对每个长度前缀的子消息先完整测量一遍长度再写入，放在附录。"
    "解码为 `Serializer.Deserialize<T>(ReadOnlySpan<byte>)`，每次新建对象。与 Google.Protobuf 一样省略 map entry 中值为 0 的 key"
    "（AllTypes 少 122 字节）。"
)
CSHARP_PBNET_NOTES = (
    "AllTypes 编码为 BaoHuLu (golang) 的 {{ratio:protobuf_net:AllTypes_ProtobufEncode}}；附录中 `IBufferWriter` 版本为 "
    "{{ns:protobuf_net:AllTypes_ProtobufEncodeBufferWriter}} ns/op（主指标 {{ns:protobuf_net:AllTypes_ProtobufEncode}} ns/op），"
    "因为每个子消息都要先测量一遍。AllTypes 解码为 {{ratio:protobuf_net:AllTypes_ProtobufDecode}}（{{kb:protobuf_net:AllTypes_ProtobufDecode}}/op）。"
    "小消息上固定开销高：ValueTypes 编码 {{ns:protobuf_net:ValueTypes_ProtobufEncode}} ns/op、解码 {{ns:protobuf_net:ValueTypes_ProtobufDecode}} ns/op"
    "（BaoHuLu (golang) {{ns:baohulu:ValueTypes_ProtobufEncode}} / {{ns:baohulu:ValueTypes_ProtobufDecode}} ns/op）。"
)
CSHARP_LIGHTPROTO_IMPLEMENTATION = (
    "protobuf-net 风格 API 的新一代库：Roslyn 源生成器在编译期为每个 `[ProtoContract]` 生成 reader/writer，"
    "无运行时反射 / IL Emit，支持 Native AOT（契约 `csharp/gen/lightproto/bench.g.cs` 由 lightproto-gen 从 `proto/bench.proto` 生成），"
    "定位接近 Go 生态的 vtprotobuf / fastpb。编码主指标为 `Serializer.Serialize(IBufferWriter<byte>, T)` 写入复用的 `ArrayBufferWriter`，"
    "Stream 版本与分配版 `ToByteArray()` 在附录；解码为 `Serializer.Deserialize<T>(ReadOnlySpan<byte>)`，每次新建对象。输出与 canonical 等长。"
)
CSHARP_LIGHTPROTO_NOTES = (
    "C# 第三方 protobuf 库中 AllTypes 解码最快：为 BaoHuLu (golang) 的 {{ratio:lightproto:AllTypes_ProtobufDecode}}"
    "（Google.Protobuf {{ratio:google_protobuf_csharp:AllTypes_ProtobufDecode}}、protobuf-net {{ratio:protobuf_net:AllTypes_ProtobufDecode}}），"
    "每次新建对象、分配 {{kb:lightproto:AllTypes_ProtobufDecode}}/op。AllTypes 编码为 {{ratio:lightproto:AllTypes_ProtobufEncode}}，"
    "Stream 版本（附录）为 {{ns:lightproto:AllTypes_ProtobufEncodeStream}} ns/op。ValueTypes 编码 {{ns:lightproto:ValueTypes_ProtobufEncode}} ns/op、"
    "解码 {{ns:lightproto:ValueTypes_ProtobufDecode}} ns/op，固定开销低于 protobuf-net。"
)
CSHARP_JSON_VERIFY = (
    "运行前执行 `verify`：编码输出与 canonical JSON 做语义比较（忽略 key 顺序，数字按值比较）；解码结果用参考序列化器"
    "（System.Text.Json）重新编码后与 canonical 比较；解码连续执行 3 次，检查状态泄漏。"
)
CSHARP_PB_VERIFY = (
    "运行前执行 `verify`：编码输出用 Google.Protobuf 解析后与 canonical 消息 `Equals`；解码结果由本库重新编码后同样比较；解码连续执行 3 次。"
)
CSHARP_CONCLUSION = (
    "- **C# 库对比**：C# 第三方 JSON 库中，AllTypes 编码最快的是 System.Text.Json（反射版 / source-gen 为 BaoHuLu (golang) 的 "
    "{{ratio:system_text_json:AllTypes_JSONEncode}} / {{ratio:system_text_json_sourcegen:AllTypes_JSONEncode}}，两者基本持平；"
    "BaoHuLu (csharp) {{ratio:baohulu_csharp:AllTypes_JSONEncode}}），AllTypes 解码最快的 SpanJson 为 {{ratio:spanjson:AllTypes_JSONDecode}}"
    "（BaoHuLu (csharp) {{ratio:baohulu_csharp:AllTypes_JSONDecode}}）；ValueTypes JSON 解码 SpanJson {{ns:spanjson:ValueTypes_JSONDecode}} ns/op、"
    "System.Text.Json {{ns:system_text_json:ValueTypes_JSONDecode}} ns/op，BaoHuLu (csharp) {{ns:baohulu_csharp:ValueTypes_JSONDecode}} ns/op。"
    "Protobuf 方面，AllTypes 编码 protobuf-net / LightProto / Google.Protobuf 为 {{ratio:protobuf_net:AllTypes_ProtobufEncode}} / "
    "{{ratio:lightproto:AllTypes_ProtobufEncode}} / {{ratio:google_protobuf_csharp:AllTypes_ProtobufEncode}}"
    "（BaoHuLu (csharp) {{ratio:baohulu_csharp:AllTypes_ProtobufEncode}}），AllTypes 解码 LightProto {{ratio:lightproto:AllTypes_ProtobufDecode}}、"
    "Google.Protobuf {{ratio:google_protobuf_csharp:AllTypes_ProtobufDecode}}（BaoHuLu (csharp) {{ratio:baohulu_csharp:AllTypes_ProtobufDecode}}）；"
    "ValueTypes 编码 Google.Protobuf {{ns:google_protobuf_csharp:ValueTypes_ProtobufEncode}} ns/op、LightProto {{ns:lightproto:ValueTypes_ProtobufEncode}} ns/op，"
    "BaoHuLu (csharp) {{ns:baohulu_csharp:ValueTypes_ProtobufEncode}} ns/op。AllTypes 解码的托管堆分配："
    "BaoHuLu (csharp) JSON {{kb:baohulu_csharp:AllTypes_JSONDecode}} / protobuf {{kb:baohulu_csharp:AllTypes_ProtobufDecode}}，"
    "SpanJson {{kb:spanjson:AllTypes_JSONDecode}}、System.Text.Json {{kb:system_text_json:AllTypes_JSONDecode}}、"
    "LightProto {{kb:lightproto:AllTypes_ProtobufDecode}}、Google.Protobuf {{kb:google_protobuf_csharp:AllTypes_ProtobufDecode}}"
    "（其它 C# 库每次解码都新建对象图，BaoHuLu (csharp) 复用 `Readonly*` 的 map/list 容量）。"
)

# Shown in the "BaoHuLu 三种语言实现对比" section when that implementation is
# slower than BaoHuLu (golang) in the dimension (ratio < 0.99).
BAOHULU_GAP_NOTES = {
    # Only shown for runs made before the rust top-level encode fix (rust slower than golang there).
    ("baohulu_rust", "ValueTypes_ProtobufEncode"): (
        "这次运行使用的是优化前的 rust 版：顶层编码以 `&mut Writer` 调用非内联的 `write_pb`，4 个字的游标每次经栈内存传递（约 2 ns）；"
        "`Writer::new` 把 buffer 基址和长度合成一条 `ldp`，紧跟在调用方 `buf.clear()` 之后读到刚写入的长度，store-to-load forwarding 失败"
        "（约 1.3 ns）。之后改为每个 message 一个非内联的 `pb::encode`（内联 `write_fields`）并新增 `Writer::with_reserve`，"
        "同机约 3.5～4.0 ns，快于 Go 版（见 CHANGE_LOG）。"
    ),
    ("baohulu_csharp", "AllTypes_JSONEncode"): (
        "C# 版把 64 位整数写成带引号的字符串，AllTypes 输出 131,294 字节（比 canonical 多 3,060 字节，MB/s 仍按 canonical 计算）；"
        "其余写法与 Go 版相同（逐字段追加到复用 buffer）。"
    ),
    ("baohulu_csharp", "ValueTypes_ProtobufEncode"): (
        "两者都按最大长度一次预留后写入 14 个标量；Go 版的写入全部使用无边界检查的 `PutVarintNoCheck` / `PutFixed*NoCheck`。"
    ),
    ("baohulu_csharp", "ValueTypes_JSONDecode"): (
        "两者都是单遍读取、0 B/op。差别在字段名匹配：Go 版按 ToJSON 顺序预测下一个字段名，两次 8 字节比较即可确认，"
        "不扫描 key；C# 版 `NextMember` 先扫出成员名，再依次与各字段名 `SequenceEqual`（第 k 个字段要比较 k 次）。"
    ),
    ("baohulu_csharp", "AllTypes_ProtobufDecode"): (
        "C# 版每个字符串/bytes 单独分配，`Reset()` 丢弃嵌套 wrapper，每次分配 {{kb:baohulu_csharp:AllTypes_ProtobufDecode}}；"
        "Go 版字符串集中分配在 arena 中（{{kb:baohulu:AllTypes_ProtobufDecode}}，{{allocs:baohulu:AllTypes_ProtobufDecode}} allocs/op）。"
    ),
}

LIBRARIES: list[dict[str, Any]] = [
    {
        "id": "baohulu",
        "name": "BaoHuLu (golang)",
        "chart_name": "BaoHuLu (golang)",
        "version": "local workspace (current checkout)",
        "language": "Go",
        "url": "https://github.com/ahfuzhang/BaoHuLu",
        "package": "./baohulu",
        "capabilities": BOTH_CAPS,
        "api": "生成代码：`ToJSON` / `FromJSON` / `ToProtobuf` / `FromProtobuf`，配合 `Readonly*` + `Reset()` 复用状态",
        "implementation": (
            "BaoHuLu 是 schema 驱动的 Go 代码生成器。JSON 编码直接向调用方 buffer append，"
            "不经过反射。JSON 解码使用内置的单遍读取器 `jsonscan`，不建 AST，游标从头扫到尾、值直接写入字段；"
            "按 ToJSON 输出顺序预测下一个字段名，用两次 8 字节比较确认，猜错时按 key 的第一个 8 字节查哈希表。"
            "嵌套 message、repeated 和 map 字段各由一个泛型 helper 读取；字符串和 bytes 拷贝进每个对象一块的 `strArena`"
            "（`Reset()` 释放，下次解码重新创建），解码结果不引用输入；`Readonly*` 对象复用 map/slice 的底层容量，"
            "字段还没有容量时先数一遍元素个数再一次分配。"
            "Protobuf 编码根据消息形状选择路径：所有字段均为定长标量的消息在 `ToProtobuf` 中预留最大编码上界后"
            "单遍前向写入（`PutVarintNoCheck` / `PutFixed*NoCheck`），含 map/嵌套 message 的消息使用 "
            "`ToProtobufByAppend`：tag 在生成时展开为字节常量，`AppendVarint` 只保留可内联的 1 字节快路径；"
            "只含定长标量的嵌套 message（如 ValueTypes，最多 112 字节）先写 1 字节长度占位、写完再回填"
            "（长度需要 2 字节以上时 memmove 一次），不再先调用 `ProtobufSize()`；其他嵌套 message 仍先算大小再写入。"
            "`ToProtobufVT` 作为 backward-fill 对照保留在附录。"
            "Protobuf 解码同样使用 `Readonly*` 复用 map/slice 容量，并在 `Reset()` 中清空 map。"
        ),
        "performance_notes": (
            "AllTypes Protobuf 解码利用 "
            "`Readonly*` + `Reset()` 复用 map/slice 容量，把分配控制在 "
            "{{allocs:baohulu:AllTypes_ProtobufDecode}} allocs/op"
            "（B/op 中约 60%–70% 来自每次 `Reset()` 后重建的字符串 arena），远低于通用生成器的数千次分配。"
            "ValueTypes Protobuf 采用单遍预留上界写入：编码为 {{ns:baohulu:ValueTypes_ProtobufEncode}} ns/op"
            "（vtprotobuf {{ns:vtprotobuf:ValueTypes_ProtobufEncode}}、gogo {{ns:gogo_protobuf:ValueTypes_ProtobufEncode}} ns/op），"
            "解码为 {{ns:baohulu:ValueTypes_ProtobufDecode}} ns/op"
            "（vtprotobuf {{ns:vtprotobuf:ValueTypes_ProtobufDecode}}、gogo {{ns:gogo_protobuf:ValueTypes_ProtobufDecode}} ns/op）。"
            "JSON 解码走单遍读取器 `jsonscan`：ValueTypes {{ns:baohulu:ValueTypes_JSONDecode}} ns/op、"
            "{{allocs:baohulu:ValueTypes_JSONDecode}} allocs/op；AllTypes {{ns:baohulu:AllTypes_JSONDecode}} ns/op、"
            "{{allocs:baohulu:AllTypes_JSONDecode}} allocs/op。"
        ),
        "platform_overrides": {
            "linux/amd64": {
                "performance_notes": (
                    "BaoHuLu 在 JSON 编码和全部 4 个 Protobuf 维度上表现突出。AllTypes Protobuf 解码利用 "
                    "`Readonly*` + `Reset()` 复用 map/slice 容量，把分配控制在 "
                    "{{allocs:baohulu:AllTypes_ProtobufDecode}} allocs/op，远低于通用生成器的数千次分配。"
                    "Protobuf 编码对 fixed32/fixed64/float/double 使用 `binary.LittleEndian.PutUint32/PutUint64`，"
                    "ValueTypes 编码为 {{ns:baohulu:ValueTypes_ProtobufEncode}} ns/op"
                    "（vtprotobuf {{ns:vtprotobuf:ValueTypes_ProtobufEncode}}、gogo {{ns:gogo_protobuf:ValueTypes_ProtobufEncode}} ns/op）。"
                    "`FromProtobuf` 内联了 tag 解析（1/2 字节 tag 快速路径，仅字段号 ≥ 2048 时回退到 `utils.ConsumeTag`）"
                    "和 varint 解码（单字节快速路径，局部变量累加），fixed 字段直接用 `binary.LittleEndian.Uint64/Uint32` 读取；"
                    "ValueTypes 解码为 {{ns:baohulu:ValueTypes_ProtobufDecode}} ns/op"
                    "（vtprotobuf {{ns:vtprotobuf:ValueTypes_ProtobufDecode}}、gogo {{ns:gogo_protobuf:ValueTypes_ProtobufDecode}} ns/op），"
                    "AllTypes 解码为 {{ns:baohulu:AllTypes_ProtobufDecode}} ns/op。"
                    "JSON 解码走单遍读取器 `jsonscan`：ValueTypes {{ns:baohulu:ValueTypes_JSONDecode}} ns/op，"
                    "AllTypes {{ns:baohulu:AllTypes_JSONDecode}} ns/op。"
                ),
            },
        },
    },
    {
        "id": "encoding_json",
        "name": "encoding/json (golang)",
        "chart_name": "encoding/json (golang)",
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
            "（编码约 3,878 allocs/op，解码约 1,966 allocs/op），因此吞吐显著低于代码生成/专用扫描器方案。"
        ),
    },
    {
        "id": "encoding_json_v2",
        "name": "encoding/json/v2 (golang)",
        "chart_name": "encoding/json/v2 (golang)",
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
        "name": "bytedance/sonic (golang)",
        "chart_name": "bytedance/sonic (golang)",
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
            "AllTypes 解码快于 BaoHuLu（本次约 {{ratio:sonic:AllTypes_JSONDecode}}），说明其 arm64 原生汇编/优化解码路径对复杂结构有效；"
            "但 AllTypes 编码仍走通用反射路径并产生约 {{allocs:sonic:AllTypes_JSONEncode}} allocs/op，因此编码明显慢于 BaoHuLu 的生成代码。"
            "同时 sonic 的 AllTypes 解码分配明显高于 BaoHuLu（{{allocs:sonic:AllTypes_JSONDecode}} vs {{allocs:baohulu:AllTypes_JSONDecode}} allocs/op），复用场景下差距更大。"
        ),
        "why_faster": {
            "AllTypes_JSONDecode": (
                "bytedance/sonic v1.16.0 在 arm64 上启用了原生汇编/优化 decoder（Go 1.20+），"
                "用汇编扫描字符串、匹配字段，常见标量/集合类型直接写入目标结构体。虽然 sonic 仍为 map/slice 分配较多"
                "内存（约 {{allocs:sonic:AllTypes_JSONDecode}} allocs/op，而 BaoHuLu 约 {{allocs:baohulu:AllTypes_JSONDecode}} allocs/op），但解析阶段本身更快，因此 "
                "AllTypes JSON decode 为 BaoHuLu 的 {{ratio:sonic:AllTypes_JSONDecode}}；BaoHuLu 在 JSON encode 和内存复用上仍明显占优。"
            ),
        },
        "platform_overrides": {
            "linux/amd64": {
                "performance_notes": (
                    "amd64 上 sonic 启用 JIT 编解码器，表现与 arm64 明显不同：AllTypes 编码为 BaoHuLu 的 "
                    "{{ratio:sonic:AllTypes_JSONEncode}}（M5/arm64 上约 0.41×），但 `sonic.Marshal` 每次返回新 buffer，"
                    "仍有 {{allocs:sonic:AllTypes_JSONEncode}} allocs/op、~{{kb:sonic:AllTypes_JSONEncode}}/op；"
                    "AllTypes 解码为 BaoHuLu 的 {{ratio:sonic:AllTypes_JSONDecode}}（M5/arm64 上约 1.04×），分配 "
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
        "name": "goccy/go-json (golang)",
        "chart_name": "goccy/go-json (golang)",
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
            "ValueTypes 解码是 goccy 的强项：14 个标量字段直接扫描写入，0 allocs/op，为 BaoHuLu 的 "
            "{{ratio:goccy_go_json:ValueTypes_JSONDecode}}。但 AllTypes 的 15 个 map、嵌套对象和大量 key "
            "需要约 {{allocs:goccy_go_json:AllTypes_JSONDecode}} allocs/op。"
        ),
        "why_faster": {
            "ValueTypes_JSONDecode": (
                "goccy/go-json 对 14 个标量字段的简单结构体走直接字节扫描/反射缓存路径，"
                "单遍写入字段，0 allocs/op。"
            ),
        },
    },
    {
        "id": "json_iterator",
        "name": "json-iterator/go (golang)",
        "chart_name": "json-iterator/go (golang)",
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
        "name": "segmentio/encoding/json (golang)",
        "chart_name": "segmentio/encoding/json (golang)",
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
                "14 个标量字段，单遍写入，0 allocs/op。"
            ),
        },
    },
    {
        "id": "go_faster_jx",
        "name": "go-faster/jx (golang)",
        "chart_name": "go-faster/jx (golang)",
        "version": "v1.2.0",
        "language": "Go",
        "url": "https://github.com/go-faster/jx",
        "package": "./go_faster_jx",
        "capabilities": JSON_CAPS,
        "api": "`jx.Encoder` / `jx.Decoder` + `internal/jxcodec` 手写 schema 专用编解码",
        "implementation": (
            "jx 本身是一个低层流式 JSON 编解码库，不提供反射式结构体映射。为了公平测试，本 benchmark "
            "在 `internal/jxcodec` 中为 `AllTypes`/`ValueTypes` 手写了 schema 专用编解码器：编码复用 "
            "`jx.Encoder`；解码与其它第三方库一致，每次迭代把目标 `AllTypes`/`ValueTypes` 赋为零值，"
            "map 按需创建，嵌套消息用 `new` 分配，字符串/字节/map key 从输入复制（不使用预分配 map、"
            "对象池或 arena），只复用 `jx.Decoder`；直接按 key 扫描字段，不构建 AST。"
        ),
        "performance_notes": (
            "jx 解码不构建 AST，ValueTypes（纯标量、0 allocs/op）JSON decode 为 BaoHuLu 的 "
            "{{ratio:go_faster_jx:ValueTypes_JSONDecode}}；"
            "AllTypes 解码需要为每个 map、嵌套消息、字符串和字节切片分配内存，分配成本与 easyjson "
            "等生成式解码器同一量级。其编码输出把 `\\b`/`\\f` 转义为 `\\u0008`/`\\u000c`，AllTypes 输出"
            "比 canonical JSON 多 24 字节。本报告 MB/s 仍按 canonical 数据大小计算，且语义一致性测试通过。"
        ),
        "why_faster": {
            "AllTypes_JSONDecode": (
                "jx 是流式低层解码器，`internal/jxcodec` 直接按字段扫描写入目标结构体，不构建 AST；"
                "每次解码都要重新分配 map/嵌套消息/字符串。"
            ),
            "ValueTypes_JSONDecode": (
                "ValueTypes 只有 14 个标量字段；jx 的专用扫描器不需要 AST，直接读取字段并写入零值结构体，0 allocs/op。"
            ),
        },
    },
    {
        "id": "gojay",
        "name": "francoispqt/gojay (golang)",
        "chart_name": "francoispqt/gojay (golang)",
        "version": "v1.2.13",
        "language": "Go",
        "url": "https://github.com/francoispqt/gojay",
        "package": "./gojay",
        "capabilities": JSON_CAPS,
        "api": (
            "`gojay.UnmarshalJSONObject` / 复用的 `gojay.Encoder.EncodeObject` + `internal/gojaycodec` 手写 "
            "`UnmarshalerJSONObject`/`MarshalerJSONObject` 实现"
        ),
        "implementation": (
            "gojay 不做反射式结构体映射，类型通过实现 `UnmarshalerJSONObject`（`UnmarshalJSONObject(dec, key)` + "
            "`NKeys()`）和 `MarshalerJSONObject`（`MarshalJSONObject(enc)` + `IsNil()`）来编解码，map 和 slice "
            "同样通过在 map/slice 类型上实现这些接口完成；gojay 自带的代码生成器生成的也是这类方法。本 benchmark 在 "
            "`internal/gojaycodec` 中为 `AllTypes`/`ValueTypes`/`Child` 及各个 map、slice 手写了这些方法"
            "（`NKeys()` 按 gojay 惯例返回消息字段数，map 返回 0 表示解析全部 key）。"
            "解码主指标使用安全 API `gojay.UnmarshalJSONObject`：每次调用都把输入拷贝到新分配的缓冲区"
            "（gojay 会原地反转义字符串，解码出的 string 和 map key 直接引用这份拷贝），目标结构体每次迭代赋零值，"
            "map 按需创建，嵌套消息用 `new` 分配，decoder 来自 gojay 内部池。编码主指标复用一个 `gojay.Encoder`："
            "`EncodeObject` 写完后把内部 buffer 交给 writer 并保留容量。gojay 没有 bytes/base64 类型，"
            "bytes 字段用 `base64` 编码到栈上 buffer 后经 `EmbeddedJSON` 写入，解码时先读字符串再 base64 解码。"
            "附录给出分配版 `gojay.MarshalJSONObject` 和不拷贝输入的 `gojay.Unsafe.UnmarshalJSONObject`"
            "（仅 ValueTypes：它没有字符串字段，不会被原地反转义改写）。"
        ),
        "performance_notes": (
            "ValueTypes 解码为 BaoHuLu 的 {{ratio:gojay:ValueTypes_JSONDecode}}"
            "（goccy/go-json 为 {{ratio:goccy_go_json:ValueTypes_JSONDecode}}）。gojay 单遍扫描、直接写字段，但每次调用都要分配并拷贝一份输入"
            "（{{allocs:gojay:ValueTypes_JSONDecode}} allocs/op），每个字段还要经过 `nextKey` 逐字节扫描 key、一次接口方法调用"
            "（`UnmarshalJSONObject`）和对 key 的字符串 `switch`；不拷贝输入的 `Unsafe` 版本（附录）为 "
            "{{ns:gojay:ValueTypes_JSONDecodeUnsafe}} ns/op。AllTypes 解码为 {{ratio:gojay:AllTypes_JSONDecode}}，"
            "需要 {{allocs:gojay:AllTypes_JSONDecode}} allocs/op、~{{kb:gojay:AllTypes_JSONDecode}}/op（BaoHuLu "
            "{{allocs:baohulu:AllTypes_JSONDecode}} allocs/op）。编码复用 encoder 后为 0 allocs/op，但浮点数走 "
            "`strconv.AppendFloat`、整数 key 先格式化成字符串再写入，AllTypes 编码为 {{ratio:gojay:AllTypes_JSONEncode}}、"
            "ValueTypes 编码为 {{ratio:gojay:ValueTypes_JSONEncode}}。"
        ),
        "why_faster": {
            "ValueTypes_JSONDecode": (
                "gojay 在一个游标上单遍扫描字段并直接写入目标结构体；每次调用拷贝一份输入"
                "（{{allocs:gojay:ValueTypes_JSONDecode}} alloc/op），不拷贝输入的 `Unsafe` 版本为 "
                "{{ns:gojay:ValueTypes_JSONDecodeUnsafe}} ns/op。"
            ),
        },
        "appendix_notes": {
            "AllTypes_JSONEncodeAlloc": "`gojay.MarshalJSONObject`：从池中借 encoder，返回新分配的结果切片。",
            "ValueTypes_JSONEncodeAlloc": "`gojay.MarshalJSONObject`：从池中借 encoder，返回新分配的结果切片。",
            "ValueTypes_JSONDecodeUnsafe": (
                "`gojay.Unsafe.UnmarshalJSONObject`：不拷贝输入，0 allocs/op。gojay 会原地反转义字符串，"
                "所以这个 API 只适用于不再复用的输入；ValueTypes 没有字符串字段，因此可以在循环中重复解码同一份输入。"
            ),
        },
    },
    {
        "id": "easyjson",
        "name": "mailru/easyjson (golang)",
        "chart_name": "mailru/easyjson (golang)",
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
        "name": "google.golang.org/protobuf (golang)",
        "chart_name": "google.golang.org/protobuf (golang)",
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
        "name": "planetscale/vtprotobuf (golang)",
        "chart_name": "planetscale/vtprotobuf (golang)",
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
            "vtprotobuf 的生成代码非常精简，但本次 BaoHuLu 的单遍 `ToProtobuf` 快路径在 ValueTypes 编码/解码上"
            "都领先（编码 {{ns:vtprotobuf:ValueTypes_ProtobufEncode}} vs {{ns:baohulu:ValueTypes_ProtobufEncode}} ns/op，"
            "解码 {{ns:vtprotobuf:ValueTypes_ProtobufDecode}} vs {{ns:baohulu:ValueTypes_ProtobufDecode}} ns/op）。"
            "AllTypes 解码仍为 {{allocs:vtprotobuf:AllTypes_ProtobufDecode}} allocs/op（没有 BaoHuLu 的 `Readonly*` + `Reset()` 复用），"
            "AllTypes 编码也需要两次遍历 map（SizeVT + backward-fill），因此复杂消息上落后于 BaoHuLu。"
        ),
        "why_faster": {},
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
        "name": "cloudwego/fastpb (golang)",
        "chart_name": "cloudwego/fastpb (golang)",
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
        "name": "gogo/protobuf (golang)",
        "chart_name": "gogo/protobuf (golang)",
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
            "gogo 的 ValueTypes 编解码生成代码与 vtprotobuf 类似，但本次 BaoHuLu 的单遍 `ToProtobuf` 快路径更快"
            "（编码 {{ns:gogo_protobuf:ValueTypes_ProtobufEncode}} vs {{ns:baohulu:ValueTypes_ProtobufEncode}} ns/op，"
            "解码 {{ns:gogo_protobuf:ValueTypes_ProtobufDecode}} vs {{ns:baohulu:ValueTypes_ProtobufDecode}} ns/op）。"
            "AllTypes 的 packed repeated `Numbers` 生成代码在每次递归编码时执行 "
            "`make([]byte, len(Numbers)*10)`，导致 3 allocs/op、约 3 KB/op，编码落后于 BaoHuLu。"
            "AllTypes 解码也缺少 BaoHuLu 的 `Readonly*` + `Reset()` 复用（约 2,506 allocs/op）。"
        ),
        "why_faster": {},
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
        "name": "simdjson (c++)",
        "chart_name": "simdjson v5.5.0 (c++)",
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
            "在 AllTypes JSON decode 上超过 BaoHuLu（ValueTypes 为 {{ratio:simdjson:ValueTypes_JSONDecode}}）；"
            "附录中的 parse-only 更快，on-demand 在 ValueTypes 上更快、"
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
                "只读取 14 个标量，不物化 Go 结构体，"
                "更接近“解析并读取全部值”的下限。"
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
                    "在 AllTypes JSON decode 上超过 BaoHuLu；附录中的 parse-only 更快，on-demand 在本机两种输入上都与 DOM 接近"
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
                        "只读取 14 个标量，不物化 Go 结构体，"
                        "更接近“解析并读取全部值”的下限。"
                    ),
                },
            },
        },
    },
    # -----------------------------------------------------------------------
    # Rust libraries: one crate in rust/ (run by rust/run.sh), see run_rust().
    # -----------------------------------------------------------------------
    {
        "id": "baohulu_rust",
        "name": "BaoHuLu (rust)",
        "chart_name": "BaoHuLu (rust)",
        "version": "local workspace（`templates/rust` + `dependencies/rust/baohulu`）",
        "language": "Rust",
        "url": "https://github.com/ahfuzhang/BaoHuLu",
        "package": "./rust",
        "test_dir": "rust",
        "runner": "rust",
        "capabilities": BOTH_CAPS,
        "api": "生成代码：`to_json` / `to_protobuf`（追加到复用 `Vec<u8>`）/ `ReadonlyX::from_json` / `from_protobuf`，配合 `reset()` 复用",
        "implementation": RUST_BHL_IMPLEMENTATION,
        "performance_notes": RUST_BHL_NOTES,
        "why_faster": RUST_BHL_WHY,
        "appendix_notes": {
            "AllTypes_JSONEncodeAlloc": "每次新建 `Vec<u8>` 的编码。",
            "AllTypes_ProtobufEncodeAlloc": "每次新建 `Vec<u8>` 的编码。",
            "AllTypes_JSONDecodeFresh": "每次新建只读对象（不复用、不 `reset()`）。",
            "AllTypes_ProtobufDecodeFresh": "每次新建只读对象（不复用、不 `reset()`）。",
            "AllTypes_ProtobufDecodeOwned": "复用只读对象解码后再 `to_message()` 拷贝成 owned 写类型（字符串、bytes、map key 全部复制），与其它 Rust 库“从输入复制字符串”的口径相同。",
        },
    },
    {
        "id": "sonic_rs",
        "name": "sonic-rs (rust)",
        "chart_name": "sonic-rs (rust)",
        "version": "0.5.12",
        "language": "Rust",
        "url": "https://github.com/cloudwego/sonic-rs",
        "package": "./rust",
        "test_dir": "rust",
        "runner": "rust",
        "capabilities": JSON_CAPS,
        "api": "`sonic_rs::to_writer(&mut Vec<u8>, &T)`（复用 buffer）/ `sonic_rs::from_slice::<T>`；serde 模型见 `rust/src/json_model.rs`",
        "implementation": RUST_SONIC_IMPLEMENTATION,
        "performance_notes": RUST_SONIC_NOTES,
        "why_faster": RUST_SONIC_WHY,
        "appendix_notes": {
            "AllTypes_JSONEncodeAlloc": "`sonic_rs::to_vec` 分配版编码（每次返回新 `Vec<u8>`）。",
            "ValueTypes_JSONEncodeAlloc": "`sonic_rs::to_vec` 分配版编码（ValueTypes）。",
        },
    },
    {
        "id": "simd_json",
        "name": "simd-json (rust)",
        "chart_name": "simd-json (rust)",
        "version": "0.19.0",
        "language": "Rust",
        "url": "https://github.com/simd-lite/simd-json",
        "package": "./rust",
        "test_dir": "rust",
        "runner": "rust",
        "capabilities": JSON_CAPS,
        "api": "`simd_json::serde::to_writer`（复用 buffer）/ `simd_json::serde::from_slice_with_buffers`（复用 `Buffers`，每次拷贝输入）",
        "implementation": RUST_SIMD_JSON_IMPLEMENTATION,
        "performance_notes": RUST_SIMD_JSON_NOTES,
        "why_faster": RUST_SIMD_JSON_WHY,
        "appendix_notes": {
            "AllTypes_JSONEncodeAlloc": "`simd_json::serde::to_vec` 分配版编码。",
            "ValueTypes_JSONEncodeAlloc": "`simd_json::serde::to_vec` 分配版编码（ValueTypes）。",
            "AllTypes_JSONDecodeNoReuse": "最简用法：`data.clone()` + `simd_json::serde::from_slice`，不复用输入拷贝和 `Buffers`。",
            "ValueTypes_JSONDecodeNoReuse": "最简用法 `data.clone()` + `simd_json::serde::from_slice`（ValueTypes），不复用输入拷贝和 `Buffers`。",
        },
    },
    {
        "id": "prost",
        "name": "prost (rust)",
        "chart_name": "prost (rust)",
        "version": "0.14.6（prost-build 0.14.6 生成代码）",
        "language": "Rust",
        "url": "https://github.com/tokio-rs/prost",
        "package": "./rust",
        "test_dir": "rust",
        "runner": "rust",
        "capabilities": PROTO_CAPS,
        "api": "`Message::encode(&mut Vec<u8>)`（内部 `encoded_len()` + 写入，复用 buffer）/ `Message::decode(&[u8])`",
        "implementation": RUST_PROST_IMPLEMENTATION,
        "performance_notes": RUST_PROST_NOTES,
        "why_faster": RUST_PROST_WHY,
        "appendix_notes": {
            "AllTypes_ProtobufEncodeAlloc": "`encode_to_vec()` 分配版编码。",
            "ValueTypes_ProtobufEncodeAlloc": "`encode_to_vec()` 分配版编码（ValueTypes）。",
            "AllTypes_ProtobufDecodeReuse": "复用同一个消息：`clear()` + `merge()`，保留顶层 map/Vec/String 容量（最接近 BaoHuLu `Readonly*` + `Reset()` 的用法）。",
            "ValueTypes_ProtobufDecodeReuse": "复用同一个 ValueTypes 消息：`clear()` + `merge()`。",
        },
    },
    {
        "id": "quick_protobuf",
        "name": "quick-protobuf (rust)",
        "chart_name": "quick-protobuf (rust)",
        "version": "0.8.1（pb-rs 0.10.0 生成代码）",
        "language": "Rust",
        "url": "https://github.com/tafia/quick-protobuf",
        "package": "./rust",
        "test_dir": "rust",
        "runner": "rust",
        "capabilities": PROTO_CAPS,
        "api": "`get_size()` + `write_message(&mut Writer<BytesWriter>)`（复用 buffer）/ `MessageRead::from_reader(&mut BytesReader, &[u8])`",
        "implementation": RUST_QPB_IMPLEMENTATION,
        "performance_notes": RUST_QPB_NOTES,
        "why_faster": RUST_QPB_WHY,
        "appendix_notes": {
            "AllTypes_ProtobufDecodeBorrowed": "pb-rs 默认生成的 `Cow<'a, str>` / `Cow<'a, [u8]>` 版本：字符串和 bytes 直接借用输入（零拷贝），只剩 map/Vec 本身的分配。",
            "AllTypes_ProtobufEncodeHashbrown": "与主指标相同的 owned 生成代码，但 map 为 `hashbrown::HashMap`（foldhash）。",
            "AllTypes_ProtobufDecodeHashbrown": "与主指标相同的 owned 生成代码，只把 map 换成 `hashbrown::HashMap`（hasher 从 std SipHash-1-3 换成 foldhash），用于量化 hasher 的成本。",
        },
    },
    # -----------------------------------------------------------------------
    # C# libraries: the BenchmarkDotNet project in csharp/, see run_csharp().
    # -----------------------------------------------------------------------
    {
        "id": "baohulu_csharp",
        "name": "BaoHuLu (csharp)",
        "chart_name": "BaoHuLu (csharp)",
        "version": "local workspace（`templates/csharp`）+ QiWa.Common 0.3.0（NuGet）",
        "language": "C#",
        "url": "https://github.com/ahfuzhang/BaoHuLu",
        "package": "./csharp",
        "test_dir": "csharp/Libraries/BaoHuLu",
        "runner": "csharp",
        "csharp_class": "BaoHuLuBenchmarks",
        "capabilities": BOTH_CAPS,
        "api": "生成代码：`ToJSON(ref RentedBuffer)` / `ToProtobuf(ref RentedBuffer)`（复用 buffer）/ `ReadonlyX.FromJSON(ReadOnlySpan<byte>)` / `FromProtobuf`，配合 `Reset()` 复用",
        "implementation": CSHARP_BHL_IMPLEMENTATION,
        "performance_notes": CSHARP_BHL_NOTES,
        "why_faster": CSHARP_BHL_WHY,
        "appendix_notes": {
            "AllTypes_JSONEncodeToArray": "每次新建 `RentedBuffer` 编码后 `ToArray()`（分配版）。",
            "AllTypes_ProtobufEncodeToArray": "每次新建 `RentedBuffer` 编码后 `ToArray()`（分配版）。",
            "AllTypes_JSONDecodeFresh": "每次 `new ReadonlyAllTypes()`（不复用、不 `Reset()`）。",
            "AllTypes_ProtobufDecodeFresh": "每次 `new ReadonlyAllTypes()`（不复用、不 `Reset()`）。",
        },
    },
    {
        "id": "system_text_json",
        "name": "System.Text.Json (csharp)",
        "chart_name": "System.Text.Json (csharp)",
        "version": ".NET 10 内置（System.Text.Json 10.0，反射元数据）",
        "language": "C#",
        "url": "https://learn.microsoft.com/dotnet/standard/serialization/system-text-json/overview",
        "package": "./csharp",
        "test_dir": "csharp/Libraries/SystemTextJson",
        "runner": "csharp",
        "csharp_class": "SystemTextJsonBenchmarks",
        "capabilities": JSON_CAPS,
        "api": "`JsonSerializer.Serialize(Utf8JsonWriter, T, options)`（复用 writer + `ArrayBufferWriter`）/ `JsonSerializer.Deserialize<T>(ReadOnlySpan<byte>, options)`",
        "implementation": CSHARP_STJ_IMPLEMENTATION,
        "performance_notes": CSHARP_STJ_NOTES,
        "csharp_verify": CSHARP_JSON_VERIFY,
        "appendix_notes": {
            "AllTypes_JSONEncodeToArray": "`JsonSerializer.SerializeToUtf8Bytes`（内部池化 buffer，返回新数组）。",
        },
    },
    {
        "id": "system_text_json_sourcegen",
        "name": "System.Text.Json source-gen (csharp)",
        "chart_name": "System.Text.Json source-gen (csharp)",
        "version": ".NET 10 内置（System.Text.Json 10.0 source generator）",
        "language": "C#",
        "url": "https://learn.microsoft.com/dotnet/standard/serialization/system-text-json/source-generation",
        "package": "./csharp",
        "test_dir": "csharp/Libraries/SystemTextJsonSourceGen",
        "runner": "csharp",
        "csharp_class": "SystemTextJsonSourceGenBenchmarks",
        "capabilities": JSON_CAPS,
        "api": "同反射版，传入编译期生成的 `JsonTypeInfo<T>`（`BenchJsonContext.Default.JsonAllTypes` 等）",
        "implementation": CSHARP_STJ_SG_IMPLEMENTATION,
        "performance_notes": CSHARP_STJ_SG_NOTES,
        "csharp_verify": CSHARP_JSON_VERIFY,
        "appendix_notes": {
            "AllTypes_JSONEncodeToArray": "`JsonSerializer.SerializeToUtf8Bytes(value, typeInfo)`（返回新数组）。",
        },
    },
    {
        "id": "newtonsoft_json",
        "name": "Newtonsoft.Json (csharp)",
        "chart_name": "Newtonsoft.Json (csharp)",
        "version": "13.0.4",
        "language": "C#",
        "url": "https://github.com/JamesNK/Newtonsoft.Json",
        "package": "./csharp",
        "test_dir": "csharp/Libraries/NewtonsoftJson",
        "runner": "csharp",
        "csharp_class": "NewtonsoftJsonBenchmarks",
        "capabilities": JSON_CAPS,
        "api": "缓存的 `JsonSerializer` + `JsonTextWriter`（UTF-8 `StreamWriter` → 复用 `MemoryStream`）/ `JsonTextReader`（UTF-8 `StreamReader`）",
        "implementation": CSHARP_NEWTONSOFT_IMPLEMENTATION,
        "performance_notes": CSHARP_NEWTONSOFT_NOTES,
        "csharp_verify": CSHARP_JSON_VERIFY,
        "appendix_notes": {
            "AllTypes_JSONEncodeToString": "`JsonConvert.SerializeObject`（输出 UTF-16 `string`，不含 UTF-8 转码）。",
        },
    },
    {
        "id": "spanjson",
        "name": "SpanJson (csharp)",
        "chart_name": "SpanJson (csharp)",
        "version": "4.2.1",
        "language": "C#",
        "url": "https://github.com/Tornhoof/SpanJson",
        "package": "./csharp",
        "test_dir": "csharp/Libraries/SpanJson",
        "runner": "csharp",
        "csharp_class": "SpanJsonBenchmarks",
        "capabilities": JSON_CAPS,
        "api": "`JsonSerializer.Generic.Utf8.SerializeToArrayPool<T, TResolver>`（池化 buffer，用后归还）/ `Deserialize<T, TResolver>(ReadOnlySpan<byte>)`",
        "implementation": CSHARP_SPANJSON_IMPLEMENTATION,
        "performance_notes": CSHARP_SPANJSON_NOTES,
        "why_faster": CSHARP_SPANJSON_WHY,
        "csharp_verify": CSHARP_JSON_VERIFY,
        "appendix_notes": {
            "AllTypes_JSONEncodeToArray": "`JsonSerializer.Generic.Utf8.Serialize`（返回新数组）。",
        },
    },
    {
        "id": "utf8json",
        "name": "Utf8Json (csharp)",
        "chart_name": "Utf8Json (csharp)",
        "version": "1.3.7（2018 年后停止维护）",
        "language": "C#",
        "url": "https://github.com/neuecc/Utf8Json",
        "package": "./csharp",
        "test_dir": "csharp/Libraries/Utf8Json",
        "runner": "csharp",
        "csharp_class": "Utf8JsonBenchmarks",
        "capabilities": JSON_CAPS,
        "api": "`JsonSerializer.SerializeUnsafe(T, resolver)`（返回内部线程静态 buffer 的切片）/ `Deserialize<T>(byte[], resolver)`",
        "implementation": CSHARP_UTF8JSON_IMPLEMENTATION,
        "performance_notes": CSHARP_UTF8JSON_NOTES,
        "csharp_verify": CSHARP_JSON_VERIFY,
        "appendix_notes": {
            "AllTypes_JSONEncodeToArray": "`JsonSerializer.Serialize`（返回新数组）。",
        },
    },
    {
        "id": "google_protobuf_csharp",
        "name": "Google.Protobuf (csharp)",
        "chart_name": "Google.Protobuf (csharp)",
        "version": "3.37.1（Grpc.Tools 2.86.0 / protoc 生成）",
        "language": "C#",
        "url": "https://github.com/protocolbuffers/protobuf/tree/main/csharp",
        "package": "./csharp",
        "test_dir": "csharp/Libraries/GoogleProtobuf",
        "runner": "csharp",
        "csharp_class": "GoogleProtobufBenchmarks",
        "capabilities": BOTH_CAPS,
        "api": (
            "Protobuf：`CalculateSize()` + `WriteTo(Span<byte>)`（复用 byte[]）/ `Parser.ParseFrom(ReadOnlySpan<byte>)`；"
            "JSON：`JsonFormatter.Format(msg, TextWriter)`（UTF-8 `StreamWriter`）/ `JsonParser.Parse<T>(TextReader)`（proto3 JSON 映射）"
        ),
        "implementation": CSHARP_GPB_IMPLEMENTATION,
        "performance_notes": CSHARP_GPB_NOTES,
        "csharp_verify": (
            "运行前执行 `verify`：protobuf 编码输出用 Google.Protobuf 解析后与 canonical 消息 `Equals`，解码结果与 canonical 消息 `Equals`；"
            "JSON 编码输出（复用 writer）与一次性 `Format()` 的输出语义相等，ValueTypes 还与 canonical JSON 语义相等"
            "（AllTypes 因 `child_id` 字段名不同而不比较 canonical），JSON 解码结果与 canonical 消息 `Equals`。"
        ),
        "appendix_notes": {
            "AllTypes_ProtobufEncodeToArray": "`ToByteArray()`（分配版）。",
            "AllTypes_JSONEncodeToString": "`JsonFormatter.Format(msg)`（输出 UTF-16 `string`）。",
        },
    },
    {
        "id": "protobuf_net",
        "name": "protobuf-net (csharp)",
        "chart_name": "protobuf-net (csharp)",
        "version": "3.4.68（protobuf-net.BuildTools 3.3.8 生成）",
        "language": "C#",
        "url": "https://github.com/protobuf-net/protobuf-net",
        "package": "./csharp",
        "test_dir": "csharp/Libraries/ProtobufNet",
        "runner": "csharp",
        "csharp_class": "ProtobufNetBenchmarks",
        "capabilities": PROTO_CAPS,
        "api": "`Serializer.Serialize(Stream, T)`（复用 `MemoryStream`）/ `Serializer.Deserialize<T>(ReadOnlySpan<byte>)`",
        "implementation": CSHARP_PBNET_IMPLEMENTATION,
        "performance_notes": CSHARP_PBNET_NOTES,
        "csharp_verify": CSHARP_PB_VERIFY,
        "appendix_notes": {
            "AllTypes_ProtobufEncodeBufferWriter": "`Serializer.Serialize(IBufferWriter<byte>, T)`（复用 `ArrayBufferWriter`）：不能回填长度前缀，每个子消息先测量一遍再写入。",
        },
    },
    {
        "id": "lightproto",
        "name": "LightProto (csharp)",
        "chart_name": "LightProto (csharp)",
        "version": "1.4.1（lightproto-gen 0.3.0 生成）",
        "language": "C#",
        "url": "https://github.com/dameng324/LightProto",
        "package": "./csharp",
        "test_dir": "csharp/Libraries/LightProto",
        "runner": "csharp",
        "csharp_class": "LightProtoBenchmarks",
        "capabilities": PROTO_CAPS,
        "api": "`Serializer.Serialize(IBufferWriter<byte>, T)`（复用 `ArrayBufferWriter`）/ `Serializer.Deserialize<T>(ReadOnlySpan<byte>)`",
        "implementation": CSHARP_LIGHTPROTO_IMPLEMENTATION,
        "performance_notes": CSHARP_LIGHTPROTO_NOTES,
        "csharp_verify": CSHARP_PB_VERIFY,
        "appendix_notes": {
            "AllTypes_ProtobufEncodeStream": "`Serializer.Serialize(Stream, T)`（复用 `MemoryStream`）。",
            "AllTypes_ProtobufEncodeToArray": "`ToByteArray()` 扩展方法（分配版）。",
        },
    },
]
LIB_BY_ID = {lib["id"]: lib for lib in LIBRARIES}
RUST_LIB_IDS = [lib["id"] for lib in LIBRARIES if lib.get("runner") == "rust"]
LIB_ORDER = [lib["id"] for lib in LIBRARIES]
CSHARP_LIB_IDS = [lib["id"] for lib in LIBRARIES if lib.get("runner") == "csharp"]

# Every library name ends with its implementation language in parentheses.
LANG_TAG_BY_LANGUAGE = {"Go": "golang", "Go / C++17": "c++", "Rust": "rust", "C#": "csharp"}
for _lib in LIBRARIES:
    _lib["lang"] = LANG_TAG_BY_LANGUAGE[_lib["language"]]
    assert _lib["name"].endswith(f"({_lib['lang']})") and _lib["chart_name"].endswith(f"({_lib['lang']})"), _lib["id"]
LANG_ORDER = ["golang", "rust", "csharp", "c++"]

# The three BaoHuLu implementations; "baohulu" (golang) is the baseline of every ratio.
BAOHULU_IDS = ["baohulu", "baohulu_rust", "baohulu_csharp"]
BASELINE_NAME = LIB_BY_ID["baohulu"]["chart_name"]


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
        "rustc_version": output(["rustc", "--version"]) if shutil.which("rustc") else "",
        "rustflags": os.environ.get("RUSTFLAGS") or DEFAULT_RUSTFLAGS,
        "rust_crates": rust_crate_versions(),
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


RUST_DIR = BENCH_ROOT / "rust"
DEFAULT_RUSTFLAGS = "-C target-cpu=native"  # Must match the default in rust/run.sh.


def rust_crate_versions() -> dict[str, str]:
    """Versions of the benchmarked crates as pinned by rust/Cargo.lock."""
    wanted = {"sonic-rs", "simd-json", "prost", "prost-build", "quick-protobuf", "pb-rs", "serde", "hashbrown"}
    versions: dict[str, str] = {}
    try:
        text = (RUST_DIR / "Cargo.lock").read_text(encoding="utf-8")
    except OSError:
        return versions
    for block in text.split("[[package]]"):
        name = re.search(r'^name = "([^"]+)"', block, re.M)
        version = re.search(r'^version = "([^"]+)"', block, re.M)
        if name and version and name.group(1) in wanted:
            versions[name.group(1)] = version.group(1)
    return versions


def run_rust(
    lib_ids: list[str],
    count: int,
    benchtime: str,
    binding: CPUBinding,
) -> dict[str, dict[str, Any]]:
    """Build and run rust/run.sh once for all selected Rust libraries.

    The binary verifies every library against the canonical data first, then
    prints one JSON line per sample; samples are grouped exactly like
    `go test -count=N` output so the rest of the pipeline is shared.
    """
    duration_ms = parse_benchtime_ms(benchtime)
    script = RUST_DIR / "run.sh"
    rust_args = [
        str(script),
        "--libs", ",".join(lib_ids),
        "--samples", str(count),
        "--duration-ms", str(duration_ms),
    ]
    command = [*pcore_prefix(binding), *rust_args]
    result = run_command(command, cwd=BENCH_ROOT, env=pcore_env(binding))
    RAW_DIR.mkdir(parents=True, exist_ok=True)
    raw_path = RAW_DIR / "rust.jsonl"
    display_command = [
        *binding_display_prefix(binding, include_gomaxprocs=False),
        "./rust/run.sh",
        *rust_args[1:],
    ]
    raw_header = f"# command: {' '.join(display_command)}\n"
    raw_header += f"# RUSTFLAGS: {os.environ.get('RUSTFLAGS') or DEFAULT_RUSTFLAGS}\n"
    if binding.enabled:
        raw_header += f"# cpu_binding: {binding.method}\n"
    raw_path.write_text(raw_header + result.stdout, encoding="utf-8")
    if result.returncode != 0:
        raise SystemExit(f"运行 Rust benchmark 失败（exit {result.returncode}）：\n{result.stdout}")

    samples: dict[str, dict[str, list[dict[str, Any]]]] = {}
    payload: dict[tuple[str, str], int] = {}
    verify: dict[str, dict[str, Any]] = {}
    for line in result.stdout.splitlines():
        line = line.strip()
        if not line.startswith("{"):
            continue
        row = json.loads(line)
        if "verify" in row:
            verify[row["library"]] = {k: v for k, v in row.items() if k not in ("verify", "library")}
            continue
        lib_id, name = row["library"], row["benchmark"]
        payload[(lib_id, name)] = int(row["bytes"])
        samples.setdefault(lib_id, {}).setdefault(name, []).append(
            {
                "iterations": int(row["iterations"]),
                "ns_per_op": float(row["ns_per_op"]),
                "reported_mb_per_sec": float(row["mb_per_sec"]),
                "b_per_op": int(row["b_per_op"]),
                "allocs_per_op": int(row["allocs_per_op"]),
            }
        )
    entries: dict[str, dict[str, Any]] = {}
    for lib_id in lib_ids:
        benchmarks = {
            name: build_benchmark_result(rows, payload[(lib_id, name)])
            for name, rows in samples.get(lib_id, {}).items()
        }
        if not benchmarks:
            raise SystemExit(f"Rust benchmark 没有输出 {lib_id} 的结果")
        entries[lib_id] = {"benchmarks": benchmarks, "verify": verify.get(lib_id, {})}
    return entries


CSHARP_DIR = BENCH_ROOT / "csharp"
CSHARP_DLL = CSHARP_DIR / "bin" / "Release" / "net10.0" / "BaoHuLu.CSharpBench.dll"
# BenchmarkDotNet job; same defaults as csharp/scripts/bench_report.py. launchCount
# comes from --count (each launch is a separate process, like one `go test -count` run).
CSHARP_JOB = {"warmup_count": 5, "iteration_count": 10, "iteration_time_ms": 250}


def csharp_bdn_args(cls: str, count: int, artifacts: str) -> list[str]:
    return [
        "--filter", f"*.{cls}.*",
        "--launchCount", str(count),
        "--warmupCount", str(CSHARP_JOB["warmup_count"]),
        "--iterationCount", str(CSHARP_JOB["iteration_count"]),
        "--iterationTime", str(CSHARP_JOB["iteration_time_ms"]),
        "--artifacts", artifacts,
    ]


def parse_bdn_full_report(path: Path, sizes: dict[str, int]) -> tuple[dict[str, Any], dict[str, Any]]:
    """Convert a BenchmarkDotNet `*-report-full.json` into this script's result rows.

    ns/op is BenchmarkDotNet's median over all actual workload iterations of all
    launches (same as the C# report). B/op is the managed allocation per operation
    from MemoryDiagnoser; .NET has no allocation count, so allocs_per_op is None.
    """
    data = json.loads(path.read_text(encoding="utf-8"))
    rows: dict[str, Any] = {}
    for bench in data["Benchmarks"]:
        name = bench["Method"]
        payload = next((size for key, size in sizes.items() if name.startswith(key)), 0)
        stats = bench["Statistics"]
        mem = bench.get("Memory") or {}
        total_ops = mem.get("TotalOperations") or 1
        per_launch: dict[int, list[float]] = {}
        for m in bench.get("Measurements", []):
            if m["IterationMode"] == "Workload" and m["IterationStage"] == "Actual":
                per_launch.setdefault(m["LaunchIndex"], []).append(m["Nanoseconds"] / m["Operations"])
        ns_per_op = float(stats["Median"])
        rows[name] = {
            "status": "ok",
            "samples": len(per_launch),
            "iterations": stats["N"],
            "bytes": payload,
            "ns_per_op": ns_per_op,
            "mb_per_sec": payload * 1e9 / ns_per_op / 1e6 if payload else 0.0,
            "ops_per_sec": 1e9 / ns_per_op,
            "b_per_op": mem.get("BytesAllocatedPerOperation"),
            "allocs_per_op": None,
            "gen0_per_1k": mem.get("Gen0Collections", 0) * 1000.0 / total_ops,
            "gen1_per_1k": mem.get("Gen1Collections", 0) * 1000.0 / total_ops,
            "launch_medians_ns": [statistics.median(v) for _, v in sorted(per_launch.items())],
            "stddev_ns": stats["StandardDeviation"],
        }
    return rows, data.get("HostEnvironmentInfo", {})


def csharp_qiwa_common_source() -> str:
    """Where the last `dotnet build` took QiWa.Common from (NuGet package or local project)."""
    try:
        assets = json.loads((CSHARP_DIR / "obj" / "project.assets.json").read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return ""
    for key, value in assets.get("libraries", {}).items():
        name, _, version = key.partition("/")
        if name == "QiWa.Common":
            if value.get("type") == "project":
                return f"QiWa.Common {version}（本地源码，`ProjectReference` `{value.get('path', '')}`）"
            return f"QiWa.Common {version}（NuGet）"
    return ""


def run_csharp(
    lib_ids: list[str],
    count: int,
    binding: CPUBinding,
    sizes: dict[str, int],
) -> tuple[dict[str, dict[str, Any]], dict[str, Any]]:
    """Build csharp/ once, verify each selected class, then run it under BenchmarkDotNet."""
    dotnet = shutil.which("dotnet")
    if not dotnet:
        raise SystemExit("未找到 dotnet（需要 .NET 10 SDK）；可以用 --skip-csharp 跳过 C# benchmark。")
    RAW_DIR.mkdir(parents=True, exist_ok=True)
    build = run_command([dotnet, "build", "-c", "Release", "--nologo"], cwd=CSHARP_DIR)
    (RAW_DIR / "csharp_build.log").write_text(build.stdout, encoding="utf-8")
    if build.returncode != 0:
        raise SystemExit(f"构建 C# benchmark 失败（exit {build.returncode}）：\n{build.stdout[-4000:]}")

    entries: dict[str, dict[str, Any]] = {}
    host: dict[str, Any] = {}
    for lib_id in lib_ids:
        cls = LIB_BY_ID[lib_id]["csharp_class"]
        sizes_path = RAW_DIR / f"{lib_id}_sizes.json"
        verify = run_command([dotnet, str(CSHARP_DLL), "verify", "--sizes-out", str(sizes_path),
                              cls.removesuffix("Benchmarks")], cwd=CSHARP_DIR)
        (RAW_DIR / f"{lib_id}_verify.txt").write_text(verify.stdout, encoding="utf-8")
        if verify.returncode != 0:
            raise SystemExit(f"C# 正确性校验失败（{cls}）：\n{verify.stdout}")
        try:
            encoded_sizes = json.loads(sizes_path.read_text(encoding="utf-8")).get(cls.removesuffix("Benchmarks"), {})
        except (OSError, ValueError):
            encoded_sizes = {}

        artifacts = RAW_DIR / f"{lib_id}_bdn_artifacts"
        shutil.rmtree(artifacts, ignore_errors=True)
        bdn_args = csharp_bdn_args(cls, count, str(artifacts))
        command = [*pcore_prefix(binding), dotnet, str(CSHARP_DLL), *bdn_args]
        result = run_command(command, cwd=CSHARP_DIR, env=pcore_env(binding))
        display = [*binding_display_prefix(binding, include_gomaxprocs=False), "dotnet",
                   "bin/Release/net10.0/BaoHuLu.CSharpBench.dll", *csharp_bdn_args(cls, count, "<dir>")]
        header = f"# command (cwd test/benchmark/csharp): {' '.join(display)}\n"
        (RAW_DIR / f"{lib_id}.log").write_text(header + result.stdout, encoding="utf-8")
        if result.returncode != 0:
            raise SystemExit(f"运行 C# benchmark 失败（{cls}，exit {result.returncode}）：\n{result.stdout[-4000:]}")
        report = next((artifacts / "results").glob(f"*.{cls}-report-full.json"), None)
        if report is None:
            raise SystemExit(f"BenchmarkDotNet 没有输出 {cls} 的 JSON 报告")
        shutil.copy(report, RAW_DIR / f"{lib_id}.json")
        github_md = next((artifacts / "results").glob(f"*.{cls}-report-github.md"), None)
        if github_md:
            shutil.copy(github_md, RAW_DIR / f"{lib_id}.md")
        benchmarks, host = parse_bdn_full_report(report, sizes)
        shutil.rmtree(artifacts, ignore_errors=True)
        entries[lib_id] = {"benchmarks": benchmarks, "verify": verify.stdout.strip(), "encoded_sizes": encoded_sizes}

    env = {
        "runtime": host.get("RuntimeVersion", ""),
        "sdk": host.get("DotNetCliVersion", ""),
        "bdn_version": host.get("BenchmarkDotNetVersion", ""),
        "jit": "RyuJIT" if host.get("HasRyuJit") else "",
        "job": {"launch_count": count, **CSHARP_JOB},
        "qiwa_common": csharp_qiwa_common_source(),
    }
    return entries, env


def read_loadavg() -> str:
    try:
        return " ".join(Path("/proc/loadavg").read_text().split()[:3])
    except OSError:
        pass
    try:
        return " ".join(f"{value:.2f}" for value in os.getloadavg())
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
        if lib_id not in selected or lib.get("runner") in ("rust", "csharp"):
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

    rust_selected = [lib_id for lib_id in RUST_LIB_IDS if lib_id in selected]
    if rust_selected and not args.skip_rust:
        print(f"==> running Rust benchmarks ({', '.join(rust_selected)}) ...", flush=True)
        libraries.update(run_rust(rust_selected, args.count, args.benchtime, binding))
    elif rust_selected:
        # --skip-rust: keep previously recorded Rust results, if any.
        for lib_id in rust_selected:
            if lib_id in existing.get("libraries", {}):
                libraries[lib_id] = existing["libraries"][lib_id]

    csharp_selected = [lib_id for lib_id in CSHARP_LIB_IDS if lib_id in selected]
    csharp_env: dict[str, Any] = existing.get("environment", {}).get("dotnet", {})
    if csharp_selected and not args.skip_csharp:
        print(f"==> running C# benchmarks ({', '.join(csharp_selected)}) ...", flush=True)
        csharp_entries, csharp_env = run_csharp(csharp_selected, args.count, binding, sizes)
        libraries.update(csharp_entries)
    elif csharp_selected:
        # --skip-csharp: keep previously recorded C# results, if any.
        for lib_id in csharp_selected:
            if lib_id in existing.get("libraries", {}):
                libraries[lib_id] = existing["libraries"][lib_id]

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
        "rust_command": (
            f"{' '.join(binding_display_prefix(binding, include_gomaxprocs=False))}"
            f"{' ' if binding.enabled else ''}./rust/run.sh --libs <ids> --samples {args.count} "
            f"--duration-ms {parse_benchtime_ms(args.benchtime)}"
        ),
        "csharp_command": (
            f"{' '.join(binding_display_prefix(binding, include_gomaxprocs=False))}"
            f"{' ' if binding.enabled else ''}dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.<Class>.*' "
            f"--launchCount {args.count} --warmupCount {CSHARP_JOB['warmup_count']} "
            f"--iterationCount {CSHARP_JOB['iteration_count']} --iterationTime {CSHARP_JOB['iteration_time_ms']}"
        ) if csharp_env else "",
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
            **({"dotnet": csharp_env} if csharp_env else {}),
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
    return fill_placeholders(lib.get(key, default), results)


PLACEHOLDER_RE = re.compile(r"\{\{(ratio|allocs|ns|kb|bytes):([a-z0-9_]+):(\w+)\}\}")


def fill_placeholders(value: Any, results: dict[str, Any]) -> Any:
    """Substitute `{{kind:lib:Benchmark}}` with numbers from this run.

    kind: ratio (MB/s ÷ BaoHuLu MB/s, e.g. 0.91×), allocs (allocs/op),
    ns (ns/op), kb (B/op in KB), bytes (B/op in bytes, for small allocations).
    lib `simdjson_go` means the minio/simdjson-go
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
            allocs = row.get("allocs_per_op", 0)
            return "N/A" if allocs is None else fmt_int(allocs)
        if kind == "ns":
            return fmt_float(row["ns_per_op"], 1)
        if kind == "bytes":
            return f"{fmt_int(row.get('b_per_op') or 0)} B"
        return f"{(row.get('b_per_op') or 0) / 1000:.0f} KB"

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


def fmt_opt_int(value: float | int | None) -> str:
    return "N/A" if value is None else fmt_int(value)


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
    baseline_label: str = "BaoHuLu",
    family_ids: tuple[str, ...] = (),
) -> None:
    """Render a horizontal bar ranking. value_key: "mb_per_sec" or "ops_per_sec".

    The row with id "baohulu" is the baseline; rows in `family_ids` (the other
    BaoHuLu implementations) get their own colour instead of faster/slower.
    """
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
    # ~6.8 px per character of the 12px label font; keep the historical 220 px minimum.
    left = max(220, 24 + math.ceil(max(len(row["chart_name"]) for row in rows) * 6.8))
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
        '  .label-family { font-size: 12px; font-weight: 700; fill: #6d28d9; }',
        '  .value { font-size: 11px; fill: #374151; }',
        '  .legend { font-size: 11px; fill: #4b5563; }',
        '</style>',
        f'<text x="16" y="24" class="title">{esc(metric.label)} — {title_unit} ranking</text>',
        f'<text x="16" y="42" class="subtitle">payload {payload_bytes:,} bytes · median of {count} run(s), benchtime {esc(benchtime)} · {formula}</text>',
    ]
    legend = [("#2563eb", f"{baseline_label} (baseline)")]
    if family_ids:
        legend.append(("#7c3aed", "other BaoHuLu implementations"))
    legend += [("#16a34a", f"faster than {baseline_label}"), ("#94a3b8", f"slower than {baseline_label}")]
    legend_x = 16
    for color, text in legend:
        lines.append(f'<rect x="{legend_x}" y="48" width="10" height="10" fill="{color}"/>'
                     f'<text x="{legend_x + 15}" y="57" class="legend">{esc(text)}</text>')
        legend_x += 15 + math.ceil(len(text) * 6.0) + 20
    if legend_x > width:
        width = legend_x
        lines[0] = (f'<svg xmlns="http://www.w3.org/2000/svg" width="{width}" height="{height}" viewBox="0 0 {width} {height}" '
                    f'role="img" aria-label="{esc(metric.label)} benchmark ranking">')

    for index, row in enumerate(rows):
        y = top + index * row_height
        bar_width = max(2.0, row[value_key] / max_value * bar_max)
        if row["id"] == "baohulu":
            color = "#2563eb"
            label_class = "label-baseline"
        elif row["id"] in family_ids:
            color = "#7c3aed"
            label_class = "label-family"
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


LANG_COLORS = {"baohulu": "#2563eb", "baohulu_rust": "#ea580c", "baohulu_csharp": "#7c3aed"}


def write_language_chart(results: dict[str, Any], output_path: Path) -> None:
    """Grouped bars: the BaoHuLu implementations side by side in each of the 8 dimensions.

    Bars are scaled per dimension (the fastest implementation fills the width), labelled
    with MB/s and the ratio to BaoHuLu (golang).
    """
    ids = [lib_id for lib_id in BAOHULU_IDS if lib_id in results.get("libraries", {})]
    if len(ids) < 2:
        return

    def esc(text: str) -> str:
        return html_escape(str(text), quote=True)

    bar_h, gap = 16, 4
    left, bar_max, right = 190, 430, 210
    top = 70
    width = left + bar_max + right
    group_h = 18 + len(ids) * (bar_h + gap) + 12  # group title + bars + spacing
    height = top + group_h * len(METRICS)
    lines = [
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{width}" height="{height}" viewBox="0 0 {width} {height}" role="img" aria-label="BaoHuLu implementations by language">',
        '<rect width="100%" height="100%" fill="#ffffff"/>',
        '<style>',
        '  text { font-family: ui-sans-serif, system-ui, -apple-system, "Segoe UI", sans-serif; fill: #1f2937; }',
        '  .title { font-size: 17px; font-weight: 700; }',
        '  .subtitle { font-size: 11px; fill: #6b7280; }',
        '  .group { font-size: 13px; font-weight: 700; }',
        '  .label { font-size: 12px; }',
        '  .value { font-size: 11px; fill: #374151; }',
        '  .legend { font-size: 11px; fill: #4b5563; }',
        '</style>',
        '<text x="16" y="24" class="title">BaoHuLu: golang vs rust vs csharp — MB/s per dimension</text>',
        '<text x="16" y="42" class="subtitle">bars scaled per dimension (fastest = full width) · ratio = MB/s ÷ BaoHuLu (golang) MB/s</text>',
    ]
    legend_x = 16
    for lib_id in ids:
        name = LIB_BY_ID[lib_id]["chart_name"]
        lines.append(f'<rect x="{legend_x}" y="50" width="10" height="10" fill="{LANG_COLORS[lib_id]}"/>'
                     f'<text x="{legend_x + 15}" y="59" class="legend">{esc(name)}</text>')
        legend_x += 15 + math.ceil(len(name) * 6.0) + 24
    y = top
    for metric in METRICS:
        values = {lib_id: metric_result(results, lib_id, metric) for lib_id in ids}
        best = max((v["mb_per_sec"] for v in values.values() if v), default=0.0) or 1.0
        base = values.get("baohulu")
        lines.append(f'<text x="16" y="{y + 12}" class="group">{esc(metric.label)}</text>')
        for index, lib_id in enumerate(ids):
            by = y + 18 + index * (bar_h + gap)
            lines.append(f'<text x="{left - 10}" y="{by + 12}" text-anchor="end" class="label">{esc(LIB_BY_ID[lib_id]["chart_name"])}</text>')
            value = values[lib_id]
            if not value:
                lines.append(f'<text x="{left}" y="{by + 12}" class="value">not measured</text>')
                continue
            bar_w = max(2.0, value["mb_per_sec"] / best * bar_max)
            lines.append(f'<rect x="{left}" y="{by}" width="{bar_w:.2f}" height="{bar_h}" rx="3" fill="{LANG_COLORS[lib_id]}"/>')
            ratio = f" ({value['mb_per_sec'] / base['mb_per_sec']:.2f}×)" if base else ""
            value_text = f"{value['mb_per_sec']:,.2f} MB/s{ratio}"
            lines.append(f'<text x="{left + bar_w + 8:.2f}" y="{by + 12}" class="value">{esc(value_text)}</text>')
        y += group_h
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
    lines.append(f"| 测试目录 | `test/benchmark/{lib.get('test_dir', lib_id)}` |")
    lines.append(f"| 调用 API | {lib['api']} |")
    lines.append("")

    lines.append("## 实现说明")
    lines.append("")
    lines.append(lib_text(lib, "implementation", results))
    lines.append("")

    lines.append("## 核心结果（8 个维度）")
    lines.append("")
    lines.append(f"| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 {BASELINE_NAME} |")
    lines.append("|---|---:|---:|---:|---:|---:|---:|---:|")
    for metric in METRICS:
        status = library_benchmark_status(results, lib_id, metric)
        result = metric_result(results, lib_id, metric)
        cells = make_result_cells(result, status, lib, metric, results)
        lines.append(
            f"| {metric.label} | {payloads[metric.key]:,} | {cells[0]} | {cells[1]} | {cells[2]} | {cells[3]} | {cells[4]} | {cells[5]} |"
        )
    lines.append("")
    lines.append(f"> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 {BASELINE_NAME} = 本库 MB/s ÷ {BASELINE_NAME} MB/s，`>1.00×` 表示本库更快。")
    lines.append("")

    # Comparison bullets
    lines.append(f"## 与 {BASELINE_NAME} 的对比")
    lines.append("")
    if lib_id == "baohulu":
        lines.append(f"本报告是基准报告。{BASELINE_NAME} 的生成代码在所有 8 个维度上均给出了结果；其它库（包括 BaoHuLu 的 rust / csharp 实现）"
                     "的报告都以此为比较基准。")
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
            lines.append(f"### 超过 {BASELINE_NAME} 的维度")
            lines.append("")
            for metric, ratio, current, baseline in faster:
                lines.append(
                    f"- **{metric.label}**：本库 {fmt_float(current['mb_per_sec'])} MB/s，"
                    f"{BASELINE_NAME} {fmt_float(baseline['mb_per_sec'])} MB/s，本库快 **{ratio:.2f}×**。"
                )
                why = lib_text(lib, "why_faster", results, {}).get(metric.key)
                if why:
                    lines.append(f"  - 原因：{why}")
            lines.append("")
        else:
            lines.append(f"本库在所有已测维度上都没有超过 {BASELINE_NAME}。")
            lines.append("")

        if slower:
            lines.append(f"### 低于 {BASELINE_NAME} 的维度")
            lines.append("")
            for metric, ratio, current, baseline in slower:
                lines.append(
                    f"- **{metric.label}**：本库 {fmt_float(current['mb_per_sec'])} MB/s，"
                    f"{BASELINE_NAME} {fmt_float(baseline['mb_per_sec'])} MB/s，本库为 {BASELINE_NAME} 的 **{ratio:.2f}×**。"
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
                f"{fmt_float(row['ns_per_op'])} | {fmt_opt_int(row.get('b_per_op', 0))} | {fmt_opt_int(row.get('allocs_per_op', 0))} |"
            )
        lines.append("")
        notes = lib.get("appendix_notes", {})
        described = [name for name in appendix_names if name in notes]
        if described:
            for name in described:
                lines.append(f"- `{name}`：{notes[name]}")
            lines.append("")

    if lib.get("runner") == "rust":
        env = results.get("environment", {})
        lines.append("## Rust 构建与测量方式")
        lines.append("")
        lines.append(f"- 编译器：{env.get('rustc_version') or 'rustc'}；`RUSTFLAGS={env.get('rustflags') or DEFAULT_RUSTFLAGS}`；"
                     "release profile：`opt-level=3`、`lto=\"fat\"`、`codegen-units=1`；依赖版本由 `rust/Cargo.lock` 固定。")
        lines.append("- 计时：先做 N 翻倍的 ramp（同时作为预热）估算 ns/op，再按 benchtime 计算固定迭代次数，"
                     f"运行 {results['count']} 个样本，取 ns/op 中位数（与 `go test -count` 的口径一致）。")
        lines.append("- B/op、allocs/op：在计时之外单独运行最多 1,000 次，通过包装默认 `System` 分配器的计数 "
                     "`GlobalAlloc` 统计每次操作的 `alloc`/`realloc` 次数和请求字节数（`realloc` 记为一次分配，"
                     "类似 Go `append` 扩容）；计时循环中计数器关闭，不影响耗时。")
        lines.append("- 解码计时包含上一次结果的 drop（释放内存）；Go 的 GC 则由后台 worker 并发完成，"
                     "两者的内存回收成本计入方式不同。")
        verify = entry.get("verify", {})
        sizes = [
            f"{key.removesuffix('_bytes')} {value:,} 字节"
            for key, value in verify.items()
            if key.endswith("_bytes")
        ]
        lines.append("- 编码输入：先在代码中构造结构体（`rust/src/benchdata.rs`，逐字段对应 Go 的 `benchdata.NewAllTypes()` / "
                     "`NewValueTypes()`，map 预分配 101 容量），再通过结构体对象序列化；运行前校验构造出的结构体与 canonical 数据解码结果完全相等。"
                     "计时循环写出的字节经过 `black_box`，防止编译器省略任何写入。")
        lines.append("- 正确性：运行前先用 canonical 数据校验解码结果与编码输出（JSON 用 serde_json 做语义比较，"
                     "protobuf 用 prost 重新解码比较）；每个编码 benchmark 计时结束后，再校验计时循环本身留在 buffer 中的输出。"
                     + (f"本库实际输出：{'，'.join(sizes)}。" if sizes else ""))
        lines.append("")

    if lib.get("runner") == "csharp":
        dotnet = results.get("environment", {}).get("dotnet", {})
        job = dotnet.get("job", {})
        lines.append("## C# 构建与测量方式")
        lines.append("")
        qiwa = dotnet.get("qiwa_common")
        qiwa_text = f"（BaoHuLu 生成代码的运行库：{qiwa}）" if qiwa and lib_id == "baohulu_csharp" else ""
        lines.append(f"- 运行时：{dotnet.get('runtime') or '.NET 10'}（{dotnet.get('jit') or 'RyuJIT'}），SDK {dotnet.get('sdk') or '?'}，"
                     f"BenchmarkDotNet {dotnet.get('bdn_version') or '?'}；`dotnet build -c Release`，项目见 `csharp/BaoHuLu.CSharpBench.csproj`"
                     f"{qiwa_text}。所有 C# 库在同一个项目中，benchmark 类为 `{lib['csharp_class']}`。")
        lines.append(f"- 计时：BenchmarkDotNet 每次 launch 是一个独立进程，launchCount={job.get('launch_count')}、"
                     f"warmupCount={job.get('warmup_count')}、iterationCount={job.get('iteration_count')}、"
                     f"iterationTime={job.get('iteration_time_ms')}ms；ns/op 取所有 launch 全部实际迭代的中位数"
                     "（每次 launch 的中位数见 results.json 的 `launch_medians_ns`）。")
        lines.append("- B/op：`[MemoryDiagnoser]` 统计的托管堆分配字节数；.NET 不提供分配次数，allocs/op 记为 N/A。")
        verify_text = lib.get("csharp_verify") or (
            "运行前执行 `verify`：编码输出与 canonical 数据做语义比较（protobuf 用 Google.Protobuf 重新解码比较），"
            "解码按 benchmark 的复用方式（解码 → `Reset()`，3 轮）运行后 `Clone()` 再编码比较。")
        sizes = entry.get("encoded_sizes", {})
        size_text = "，".join(f"{name} {value:,} 字节" for name, value in sorted(sizes.items()))
        lines.append(f"- 正确性：{verify_text}" + (f"本库实际输出：{size_text}（MB/s 按 canonical 大小计算）。" if size_text else ""))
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
    if lib.get("runner") == "rust":
        lines.append(
            f"{native_prefix}./rust/run.sh --libs {lib_id} --samples {results['count']} "
            f"--duration-ms {parse_benchtime_ms(results['benchtime'])}"
        )
    elif lib.get("runner") == "csharp":
        job = results.get("environment", {}).get("dotnet", {}).get("job", {})
        cls = lib["csharp_class"]
        lines.append("cd csharp && dotnet build -c Release")
        lines.append(f"dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll verify {cls.removesuffix('Benchmarks')}")
        lines.append(
            f"{native_prefix}dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.{cls}.*' "
            f"--launchCount {job.get('launch_count', results['count'])} --warmupCount {job.get('warmup_count', CSHARP_JOB['warmup_count'])} "
            f"--iterationCount {job.get('iteration_count', CSHARP_JOB['iteration_count'])} "
            f"--iterationTime {job.get('iteration_time_ms', CSHARP_JOB['iteration_time_ms'])}"
        )
    else:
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


def reported_libraries(results: dict[str, Any]) -> list[dict[str, Any]]:
    """Libraries to report on: everything, except Rust/C# libraries absent from
    `results` (e.g. re-rendering a results.json recorded before they existed)."""
    present = results.get("libraries", {})
    return [lib for lib in LIBRARIES if lib.get("runner") not in ("rust", "csharp") or lib["id"] in present]


def fmt_duration(ns: float) -> str:
    if ns >= 1e6:
        return f"{ns / 1e6:,.2f} ms"
    if ns >= 1e3:
        return f"{ns / 1e3:,.2f} µs"
    return f"{ns:.2f} ns"


def near_tie_text(ranking: list[dict[str, Any]]) -> str:
    """'' unless first and second place differ by less than 1% (within run-to-run noise)."""
    if len(ranking) < 2:
        return ""
    gap = ranking[0]["mb_per_sec"] / ranking[1]["mb_per_sec"] - 1
    if gap >= 0.01:
        return ""
    return f"与第 2 名 {ranking[1]['chart_name']} 只差 {gap * 100:.2f}%，属于测量误差范围内的并列"


def render_language_section(results: dict[str, Any]) -> list[str]:
    """The BaoHuLu implementations (golang / rust / csharp) side by side."""
    present = results.get("libraries", {})
    ids = [lib_id for lib_id in BAOHULU_IDS if lib_id in present]
    if len(ids) < 2:
        return []
    names = [LIB_BY_ID[lib_id]["chart_name"] for lib_id in ids]
    lines = ["## BaoHuLu 三种语言实现对比", ""]
    lines.append("同一份 schema（`proto/bench.proto`）分别由 `builtin:golang`、`builtin:rust`、`builtin:csharp` 模板生成，"
                 "三者的 API 形状相同：编码追加到调用方复用的 buffer，解码复用只读对象、每次之后 `Reset()`（rust 为 `reset()`）。"
                 "括号中的“第 N/M”是在下文排行榜（所有语言的库一起排）中的名次，倍数为相对 "
                 f"{BASELINE_NAME} 的 MB/s 比值；每行最快的实现加粗。")
    lines.append("")
    lines.append("![BaoHuLu 三种语言实现对比](charts/baohulu_languages.svg)")
    lines.append("")
    lines.append("| 维度 | " + " | ".join(names) + " |")
    lines.append("|---|" + "---:|" * len(ids))
    first_places = {lib_id: 0 for lib_id in ids}
    near_ties: dict[str, list[str]] = {lib_id: [] for lib_id in ids}
    for metric in METRICS:
        ranking = sorted_ranking_rows(results, metric)
        rank_of = {row["id"]: rank for rank, row in enumerate(ranking, start=1)}
        tie = near_tie_text(ranking)
        if tie and ranking[0]["id"] in near_ties:
            near_ties[ranking[0]["id"]].append(f"{metric.label}：{tie}")
        values = {lib_id: metric_result(results, lib_id, metric) for lib_id in ids}
        base = values.get("baohulu")
        measured = [lib_id for lib_id in ids if values[lib_id]]
        best_id = max(measured, key=lambda lib_id: values[lib_id]["mb_per_sec"]) if measured else None
        cells = []
        for lib_id in ids:
            value = values[lib_id]
            if not value:
                cells.append("—")
                continue
            if rank_of.get(lib_id) == 1:
                first_places[lib_id] += 1
            text = f"{fmt_float(value['mb_per_sec'])} MB/s（第 {rank_of[lib_id]}/{len(ranking)}"
            if base and lib_id != "baohulu":
                text += f"，{value['mb_per_sec'] / base['mb_per_sec']:.2f}×"
            text += "）"
            cells.append(f"**{text}**" if lib_id == best_id else text)
        lines.append(f"| {metric.label} | " + " | ".join(cells) + " |")
    lines.append("")
    lines.append("每次操作的耗时 · B/op · allocs/op（.NET 不提供分配次数，记为 N/A）：")
    lines.append("")
    lines.append("| 维度 | " + " | ".join(names) + " |")
    lines.append("|---|" + "---:|" * len(ids))
    for metric in METRICS:
        cells = []
        for lib_id in ids:
            value = metric_result(results, lib_id, metric)
            if not value:
                cells.append("—")
                continue
            cells.append(f"{fmt_duration(value['ns_per_op'])} · {fmt_opt_int(value.get('b_per_op'))} B · "
                         f"{fmt_opt_int(value.get('allocs_per_op'))}")
        lines.append(f"| {metric.label} | " + " | ".join(cells) + " |")
    lines.append("")

    for lib_id in ids:
        name = LIB_BY_ID[lib_id]["chart_name"]
        text = f"- **{name}**：在全部库中排第 1 的维度 {first_places[lib_id]}/{len(METRICS)} 个"
        if near_ties[lib_id]:
            text += f"（其中 {'；'.join(near_ties[lib_id])}）"
        if lib_id != "baohulu":
            faster, slower, even = [], [], []
            for metric in METRICS:
                current = metric_result(results, lib_id, metric)
                base = metric_result(results, "baohulu", metric)
                if not current or not base:
                    continue
                ratio = round(current["mb_per_sec"] / base["mb_per_sec"], 2)
                item = f"{metric.label} {ratio:.2f}×"
                (faster if ratio > 1.01 else slower if ratio < 0.99 else even).append(item)
            text += f"；相对 golang 版：{len(faster)} 个维度更快"
            if slower:
                text += f"，{len(slower)} 个维度更慢（{'、'.join(slower)}）"
            if even:
                text += f"，{len(even)} 个维度持平（{'、'.join(even)}）"
        lines.append(text + "。")
    lines.append("")

    notes = []
    for lib_id in ids[1:]:
        for metric in METRICS:
            note = BAOHULU_GAP_NOTES.get((lib_id, metric.key))
            current = metric_result(results, lib_id, metric)
            base = metric_result(results, "baohulu", metric)
            if not note or not current or not base:
                continue
            ratio = round(current["mb_per_sec"] / base["mb_per_sec"], 2)
            if ratio < 0.99:
                notes.append(f"- **{LIB_BY_ID[lib_id]['chart_name']} · {metric.label}**（{ratio:.2f}×）："
                             f"{fill_placeholders(note, results)}")
    if notes:
        lines.append("慢于 golang 版的维度：")
        lines.append("")
        lines.extend(notes)
        lines.append("")
    links = "、".join(f"[{lib_id}.md]({lib_id}.md)" for lib_id in ids)
    lines.append(f"rust / csharp 版快于 golang 版的维度及原因见下一节；各实现的完整结果和附录见 {links}。")
    lines.append("")
    return lines


def csharp_ranking_summary(results: dict[str, Any]) -> str:
    """One line: the fastest C# implementation in each dimension (ranked among C# libraries only)."""
    leaders: dict[str, list[str]] = {}
    margins: list[str] = []
    for metric in METRICS:
        rows = [row for row in sorted_ranking_rows(results, metric) if LIB_BY_ID[row["id"]]["lang"] == "csharp"]
        if not rows:
            continue
        top = rows[0]
        leaders.setdefault(top["chart_name"], []).append(metric.label)
        if len(rows) > 1:
            margins.append(f"{metric.label} {top['mb_per_sec'] / rows[1]['mb_per_sec']:.2f}×（第二名 {rows[1]['chart_name']}）")
    if not leaders:
        return ""
    total = sum(len(v) for v in leaders.values())
    parts = [f"{name} {len(labels)}/{total}（{'、'.join(labels)}）" for name, labels in leaders.items()]
    text = "- **C# 库内部排名**（只在标注 `(csharp)` 的库之间比较）：各维度最快的 C# 实现为 " + "；".join(parts) + "。"
    if len(leaders) == 1 and margins:
        text += "领先第二名的倍数：" + "；".join(margins) + "。"
    return text


def render_global_report(results: dict[str, Any], payloads: dict[str, int]) -> str:
    env = results["environment"]
    lines: list[str] = []
    lines.append("# BaoHuLu 序列化/反序列化性能对比报告")
    lines.append("")
    present = results.get("libraries", {})
    has_rust = any(lib.get("runner") == "rust" and lib["id"] in present for lib in LIBRARIES)
    has_csharp = any(lib.get("runner") == "csharp" and lib["id"] in present for lib in LIBRARIES)
    # C# ecosystem libraries other than BaoHuLu (csharp).
    has_csharp_libs = any(lib.get("runner") == "csharp" and lib["id"] != "baohulu_csharp" and lib["id"] in present
                          for lib in LIBRARIES)
    reported = reported_libraries(results)
    bhl_names = [LIB_BY_ID[lib_id]["chart_name"] for lib_id in BAOHULU_IDS if lib_id in present]
    lang_counts = []
    for lang in LANG_ORDER:
        count = sum(1 for lib in reported if lib["lang"] == lang)
        if count:
            lang_counts.append(f"{lang} {count} 个")
    subject = (f"BaoHuLu 的 {len(bhl_names)} 个实现（{'、'.join(bhl_names)}）" if len(bhl_names) > 1 else BASELINE_NAME)
    lines.append(f"本报告把 {subject}与其它 JSON/protobuf 库放在一起比较，"
                 f"共 {len(reported)} 个库（{'、'.join(lang_counts)}），覆盖 `AllTypes`、`ValueTypes` 两种消息上的 "
                 "JSON/protobuf encode/decode，共 8 个核心维度。所有代码位于 "
                 f"[`test/benchmark/`]({bench_root_link()})。")
    lines.append("")
    lines.append(f"**库名后的括号是实现语言**（golang / rust / csharp / c++）。所有比值都以 **{BASELINE_NAME}** 为基线；"
                 "正文中不带语言后缀的“BaoHuLu”也指 golang 版。")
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
    if env.get("rustc_version"):
        crates = env.get("rust_crates", {})
        crate_text = "、".join(f"{name} {version}" for name, version in sorted(crates.items()))
        lines.append(f"| Rust | {env['rustc_version']}；`RUSTFLAGS={env.get('rustflags') or DEFAULT_RUSTFLAGS}`；"
                     "release + `lto=\"fat\"` + `codegen-units=1`"
                     + (f"；crates（Cargo.lock）：{crate_text}" if crate_text else "") + " |")
    dotnet = env.get("dotnet")
    if dotnet:
        job = dotnet.get("job", {})
        lines.append(f"| .NET | {dotnet.get('runtime', '')}（{dotnet.get('jit') or 'RyuJIT'}）；SDK {dotnet.get('sdk', '')}；"
                     f"BenchmarkDotNet {dotnet.get('bdn_version', '')}；Release；job：launchCount={job.get('launch_count')}、"
                     f"warmupCount={job.get('warmup_count')}、iterationCount={job.get('iteration_count')}、"
                     f"iterationTime={job.get('iteration_time_ms')}ms |")
    if env.get("cpu_affinity"):
        affinity = f"`{env['cpu_affinity']}`"
        core_type = env.get("cpu_affinity_core_type")
        if core_type:
            types = env.get("hybrid_core_types", {})
            type_desc = "，".join(f"{k}: `{v}`" for k, v in types.items())
            affinity += f"（{core_type}；本机 {type_desc}）"
        inheritors = "、".join(["`go test` 测试进程", "C++ simdjson"] + (["Rust benchmark"] if has_rust else [])
                               + (["C# BenchmarkDotNet"] if has_csharp else [])) + " 进程都"
        affinity += f"；GOMAXPROCS={env.get('gomaxprocs', '?')}。{inheritors}继承该 CPU 亲和性"
        lines.append(f"| CPU 绑定 | {affinity} |")
    if env.get("loadavg_start"):
        lines.append(f"| 系统负载 | loadavg（1/5/15 分钟）开始 `{env['loadavg_start']}`，结束 `{env.get('loadavg_end', '')}`；"
                     "机器为多用户共享，未绑定的其它进程不受限制 |")
    if env.get("cpufreq_governor"):
        freq = env.get("cpufreq_max_khz")
        freq_text = f"，绑定核心最高 {int(freq) / 1e6:.1f} GHz" if freq and freq.isdigit() else ""
        epp = env.get("cpufreq_energy_performance_preference")
        lines.append(f"| 调频 | governor `{env['cpufreq_governor']}`" + (f"，EPP `{epp}`" if epp else "") + f"{freq_text} |")
    command_text = f"`{results['benchmark_command']}`"
    if results.get("rust_command") and has_rust:
        command_text += f"；Rust：`{results['rust_command']}`"
    if results.get("csharp_command") and has_csharp:
        command_text += f"；C#（`csharp/` 目录）：`{results['csharp_command']}`"
    lines.append(f"| 命令 | {command_text}；C++ simdjson 使用 `{env.get('cxxflags') or DEFAULT_CXXFLAGS}` |")
    sampling = f"benchtime `{results['benchtime']}`，`-count={results['count']}`；表中取中位数"
    if has_csharp:
        sampling += "；C# 为 BenchmarkDotNet 全部 launch 的实际迭代取中位数"
    lines.append(f"| 采样 | {sampling} |")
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
                 "（保留 map/slice 容量；字符串 arena 在 `Reset()` 时释放、下次解码重建），其它库使用零值结构体"
                 "（BaoHuLu 的复用是其 API 设计的一部分，因此 AllTypes decode 分配显著更低；这不是遗漏 reset）。")
    if env.get("cpu_binding_enabled"):
        lines.append(
            f"- CPU 绑定：本机 macOS Apple Silicon 有 P/E 两类核；macOS 没有公开的硬亲和 API，因此使用 "
            f"`taskpolicy -t 0 -l 0` 将任务提升到最高 latency/throughput QoS（调度器推荐 P 核），并设置 "
            f"`GOMAXPROCS={env.get('p_cores')}` 限制 Go runtime 到 P 核数量；"
            + "、".join(["C++ simdjson"] + (["Rust benchmark（单线程）"] if has_rust else [])
                       + (["C# BenchmarkDotNet（每次 launch 一个子进程）"] if has_csharp else []))
            + "同样通过 `taskpolicy -t 0 -l 0` 运行。"
        )
    lines.append("- map 迭代顺序不确定，但所有编码器的 protobuf/JSON 字节长度一致（除上面 24 字节转义差异"
                 + ("，以及下文 prost 省略默认 map key 的 122 字节差异" if has_rust else "")
                 + ("，以及下文 C# 库的输出差异" if has_csharp else "")
                 + "），语义一致性由各包测试验证。")
    lines.append(f"- {simdjson_go_note(results)}C++ simdjson v5.5.0 在同一台机器上运行。"
                 "全局榜单使用 DOM parse + 全量遍历作为主指标（最接近 decode 全部字段），on-demand 和 parse-only 放在附录；它不物化 Go struct。")
    if has_rust:
        lines.append("- **Rust 库**（标注 `(rust)`）：`rust/` 下的独立 crate，由 `rust/run.sh` 构建（release + LTO + "
                     "`-C target-cpu=native`）并运行，读取同一份 canonical 数据，运行前先做正确性校验。"
                     "编码输入与 Go 一样先在代码中构造结构体（`rust/src/benchdata.rs` 逐字段对应 `benchdata.NewAllTypes()`，并校验与 canonical "
                     "数据相等），再序列化该结构体；计时循环的输出经过 `black_box`，计时后再校验该输出。"
                     "计时为“ramp 预热 + 固定迭代次数 × 样本数”取中位数；B/op、allocs/op 由计数 `GlobalAlloc`（包装默认 `System` 分配器）"
                     "在计时之外单独统计。口径与 Go 第三方库一致：编码复用调用方 buffer（prost/quick-protobuf 的 size 计算计入计时），"
                     "解码每次构造新对象，字符串/bytes/map key 从输入复制；map 一律使用库默认生成的 `std::collections::HashMap`"
                     "（SipHash-1-3）。")
        lines.append("- Rust JSON 库（sonic-rs、simd-json）通过 serde 驱动同一份手写模型（`rust/src/json_model.rs`），输出与 canonical 等长；"
                     "simd-json 原地解析，主指标每次迭代把输入拷贝到复用 buffer（计入计时）并复用 `Buffers`。"
                     "prost 省略 map entry 中等于默认值的 key（如 key 0），AllTypes 输出 80,717 字节（少 122 字节，语义一致），"
                     "MB/s 仍按 canonical 大小计算。quick-protobuf 主指标使用 owned（`String`/`Vec<u8>`）生成代码，"
                     "零拷贝 `Cow` 与 hashbrown map 版本见 [quick_protobuf 报告](quick_protobuf.md) 附录。"
                     "Rust 解码计时包含上一次结果的 drop；Go 的 GC 由后台 worker 并发完成，两者回收成本的计入方式不同。")
    if has_csharp_libs:
        lines.append("- **C# 库**（标注 `(csharp)`）：`csharp/` 下同一个 BenchmarkDotNet 项目（.NET 10，Release），每个库一个 `*Benchmarks` 类"
                     "（与 `csharp/scripts/bench_report.py` 的 C# 生态报告是同一份代码）；每个类运行前先执行 `verify`，编码输出与 canonical 数据做语义比较、"
                     "解码结果重新编码后比较，失败则中止。B/op 为 `MemoryDiagnoser` 统计的托管堆分配；.NET 不提供分配次数，allocs/op 记为 N/A。"
                     "BaoHuLu (csharp) 与 golang 版同口径：编码复用调用方的 `RentedBuffer`，解码复用 `Readonly*` 并在每次解码后 `Reset()`。"
                     "其它 C# 库的编码使用各库的复用/池化 API，size 计算计入计时：System.Text.Json 复用 `Utf8JsonWriter` + `ArrayBufferWriter`、"
                     "SpanJson `SerializeToArrayPool`、Utf8Json `SerializeUnsafe`、Newtonsoft.Json 复用 `MemoryStream` + UTF-8 `StreamWriter`、"
                     "Google.Protobuf `CalculateSize()` + `WriteTo(Span)`、protobuf-net `Serialize(Stream)`、LightProto `Serialize(IBufferWriter)`；"
                     "分配版 API 在各库报告的附录。解码每次新建对象（与 Go 第三方库口径一致；Google.Protobuf 等没有 Clear/Reset API）。")
        lines.append("- C# 编码输入：BaoHuLu (csharp) 用 `BaoHuLuData` 逐字段复刻 Go 的 `benchdata.NewAllTypes()`；4 个 POCO JSON 库"
                     "（System.Text.Json 两种模式、Newtonsoft.Json、SpanJson、Utf8Json）共用 `csharp/Models/JsonModels.cs`，输入是参考解码器从 canonical JSON "
                     "解出的同一个对象图；protobuf 库的输入由各自的解码器解析 canonical protobuf 得到。Newtonsoft.Json 与 Google.Protobuf 的 JSON API "
                     "基于 UTF-16 `TextWriter`/`TextReader`，经 UTF-8 `StreamWriter`/`StreamReader` 处理同一份 UTF-8 字节（转码计入计时）。")
        lines.append("- C# 输出差异（语义均通过 `verify`，MB/s 统一按 canonical 大小计算）：BaoHuLu (csharp) 把 64 位整数写成带引号的字符串"
                     "（AllTypes 多 3,060 字节、ValueTypes 多 10 字节）；Google.Protobuf 的 JSON 是 proto3 JSON 映射（64 位整数加引号、`:`/`,` 后带空格、"
                     "`Child.child_id` 用 proto 字段名，AllTypes 约 149 KB），JSON 解码读的是它自己的输出；Google.Protobuf 与 protobuf-net 的二进制输出"
                     "省略 map entry 中值为 0 的 key（AllTypes 少 122 字节）。各库的实际输出字节数见各库报告。")
    elif has_csharp:
        lines.append("- **C# 库**（标注 `(csharp)`）：目前只有 BaoHuLu (csharp)，即 `csharp/` 下 BenchmarkDotNet 项目（.NET 10，Release）中的 "
                     "`BaoHuLuBenchmarks` 类；运行前先执行 `verify` 校验编码输出和解码结果。口径与 golang 版相同：编码复用调用方的 `RentedBuffer`，"
                     "解码复用 `Readonly*` 并在每次解码后 `Reset()`。B/op 为 `MemoryDiagnoser` 统计的托管堆分配；.NET 不提供分配次数，"
                     "allocs/op 记为 N/A。C# 版 JSON 把 64 位整数写成带引号的字符串（AllTypes 多 3,060 字节、ValueTypes 多 10 字节），"
                     "MB/s 仍按 canonical 大小计算。与 System.Text.Json、SpanJson、Google.Protobuf 等 C# 库的对比见 C# 报告"
                     "（`csharp/scripts/bench_report.py`）。")
    lines.append("")
    lines.extend(render_language_section(results))

    # Faster-than-BaoHuLu summary
    lines.append(f"## 超过 {BASELINE_NAME} 的库及原因")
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
                f"- **{metric.label}**：本库 {fmt_float(current['mb_per_sec'])} MB/s，{BASELINE_NAME} "
                f"{fmt_float(baseline['mb_per_sec'])} MB/s，快 **{ratio:.2f}×**。"
            )
            why = lib_text(lib, "why_faster", results, {}).get(metric.key)
            if why:
                lines.append(f"  - {why}")
        lines.append("")
    if not faster_found:
        lines.append(f"没有任何库在任一维度上超过 {BASELINE_NAME}。")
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
        lines.append(f"| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 {BASELINE_NAME} |")
        lines.append("|---:|---|---:|---:|---:|---:|---:|---:|")
        baseline = metric_result(results, "baohulu", metric)
        for rank, row in enumerate(rows, start=1):
            name = row["chart_name"]
            if row["id"] == "baohulu":
                name = f"**{name}（基线）**"
            elif row["id"] in BAOHULU_IDS:
                name = f"**{name}**"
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
    for lib in reported_libraries(results):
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
        tie = near_tie_text(rows)
        top_note = f"；{tie}" if tie else ""
        if baseline and base_rank:
            if top["id"] == "baohulu":
                summary = f"{BASELINE_NAME} 第 1（{fmt_float(baseline['mb_per_sec'])} MB/s{top_note}）"
            else:
                summary = (
                    f"第一名 {top['chart_name']}（{fmt_float(top['mb_per_sec'])} MB/s{top_note}），"
                    f"{BASELINE_NAME} 第 {base_rank}/{len(rows)}（{fmt_float(baseline['mb_per_sec'])} MB/s，"
                    f"为第一名的 {baseline['mb_per_sec'] / top['mb_per_sec']:.2f}×）"
                )
        else:
            summary = f"第一名 {top['chart_name']}（{fmt_float(top['mb_per_sec'])} MB/s{top_note}）"
        family_ranks = [
            f"{row['chart_name']} 第 {rank}"
            for rank, row in enumerate(rows, start=1)
            if row["id"] in BAOHULU_IDS[1:] and row["id"] != top["id"]
        ]
        if family_ranks:
            summary += "；" + "、".join(family_ranks)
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
                f"- **{title} 超过 {BASELINE_NAME} 的库**：{'、'.join(faster_names)}；"
                f"各维度具体倍数和原因见上文“超过 {BASELINE_NAME} 的库及原因”。"
            )
        else:
            lines.append(f"- **{title}**：没有库超过 {BASELINE_NAME}（差异 >1% 视为超过）。")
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
            f"- **AllTypes Protobuf decode 的分配优势**：{BASELINE_NAME} 为 {fmt_int(baseline_pb.get('allocs_per_op', 0))} allocs/op"
            + (f"，对比 {alloc_text}" if alloc_text else "")
            + "；这来自 `Readonly*` + `Reset()` 对 map/slice 容量的复用（字符串 arena 在 `Reset()` 后重建）。"
        )
    lines.append(
        "- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；"
        "simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。"
    )
    if has_rust:
        lines.append(fill_placeholders(RUST_CONCLUSION, results))
    if has_csharp_libs:
        lines.append(csharp_ranking_summary(results))
        lines.append(fill_placeholders(CSHARP_CONCLUSION, results))
    lines.append("")
    lines.append("完整原始结果见 [results.json](results.json)，原始 `go test` / native "
                 + ("/ Rust " if has_rust else "") + ("/ BenchmarkDotNet " if has_csharp else "") + "输出见 [`raw/`](raw/)。")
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
            baseline_label=BASELINE_NAME,
            family_ids=tuple(BAOHULU_IDS[1:]),
        )
        write_svg_chart(
            metric,
            rows,
            payloads[metric.key],
            CHARTS_DIR / f"{metric.chart_id}_ops.svg",
            results["benchtime"],
            results["count"],
            value_key="ops_per_sec",
            baseline_label=BASELINE_NAME,
            family_ids=tuple(BAOHULU_IDS[1:]),
        )
    write_language_chart(results, CHARTS_DIR / "baohulu_languages.svg")

    # Per-library reports.
    for lib in reported_libraries(results):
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
    parser.add_argument("--skip-rust", action="store_true",
                        help="Skip the Rust benchmarks (BaoHuLu rust, sonic-rs, simd-json, prost, quick-protobuf); "
                             "with --only, previously recorded Rust results are kept")
    parser.add_argument("--skip-csharp", action="store_true",
                        help="Skip the C# benchmarks (BaoHuLu csharp, System.Text.Json, Newtonsoft.Json, SpanJson, Utf8Json, "
                             "Google.Protobuf, protobuf-net, LightProto; BenchmarkDotNet in csharp/); "
                             "with --only, previously recorded C# results are kept")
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
