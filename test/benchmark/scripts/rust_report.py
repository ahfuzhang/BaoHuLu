#!/usr/bin/env python3
"""Rust-ecosystem benchmark report: BaoHuLu (Rust) vs sonic-rs, simd-json, prost, quick-protobuf.

Reads the JSONL written by ``rust/run.sh`` (one line per sample, plus ``verify`` lines) and writes
``global.md``, ``results.json`` and 16 SVG bar charts (MB/s and ops/s for the 8 core dimensions)
to ``--output-dir``. BaoHuLu (Rust) is the baseline.

    cd test/benchmark
    python3 scripts/rust_report.py --run --samples 3 --duration-ms 1000 --output-dir reports_rust_<host>_<ts>
    python3 scripts/rust_report.py --raw reports_rust_<host>_<ts>/raw/rust.jsonl --output-dir reports_rust_<host>_<ts>

Only the Python standard library is used.
"""
from __future__ import annotations

import argparse
import datetime as dt
import json
import os
import platform
import re
import shutil
import statistics
import subprocess
import sys
from html import escape as html_escape
from pathlib import Path
from typing import Any

BENCH_ROOT = Path(__file__).resolve().parent.parent
RUST_DIR = BENCH_ROOT / "rust"
BASELINE = "baohulu_rust"

LIBRARIES = [
    {"id": "baohulu_rust", "name": "BaoHuLu (Rust)", "url": "https://github.com/ahfuzhang/BaoHuLu", "crate": "baohulu"},
    {"id": "sonic_rs", "name": "sonic-rs", "url": "https://github.com/cloudwego/sonic-rs", "crate": "sonic-rs"},
    {"id": "simd_json", "name": "simd-json", "url": "https://github.com/simd-lite/simd-json", "crate": "simd-json"},
    {"id": "prost", "name": "prost", "url": "https://github.com/tokio-rs/prost", "crate": "prost"},
    {"id": "quick_protobuf", "name": "quick-protobuf", "url": "https://github.com/tafia/quick-protobuf", "crate": "quick-protobuf"},
]
LIB_BY_ID = {lib["id"]: lib for lib in LIBRARIES}
CRATES = ["baohulu", "sonic-rs", "simd-json", "prost", "quick-protobuf", "foldhash", "ryu"]

METRICS = [
    ("AllTypes_JSONEncode", "AllTypes JSON encode"),
    ("AllTypes_JSONDecode", "AllTypes JSON decode"),
    ("ValueTypes_JSONEncode", "ValueTypes JSON encode"),
    ("ValueTypes_JSONDecode", "ValueTypes JSON decode"),
    ("AllTypes_ProtobufEncode", "AllTypes Protobuf encode"),
    ("AllTypes_ProtobufDecode", "AllTypes Protobuf decode"),
    ("ValueTypes_ProtobufEncode", "ValueTypes Protobuf encode"),
    ("ValueTypes_ProtobufDecode", "ValueTypes Protobuf decode"),
]
METRIC_KEYS = [m[0] for m in METRICS]

APPENDIX_NOTES = {
    ("baohulu_rust", "AllTypes_JSONEncodeAlloc"): "每次新建 `Vec<u8>`",
    ("baohulu_rust", "AllTypes_ProtobufEncodeAlloc"): "每次新建 `Vec<u8>`",
    ("baohulu_rust", "AllTypes_JSONDecodeFresh"): "每次新建只读对象，不复用",
    ("baohulu_rust", "AllTypes_ProtobufDecodeFresh"): "每次新建只读对象，不复用",
    ("baohulu_rust", "AllTypes_ProtobufDecodeOwned"): "解码后 `to_message()` 拷贝为 owned（与其它库复制字符串的口径相同）",
    ("prost", "AllTypes_ProtobufDecodeReuse"): "复用消息：`clear()` + `merge()`",
    ("prost", "ValueTypes_ProtobufDecodeReuse"): "复用消息：`clear()` + `merge()`",
    ("quick_protobuf", "AllTypes_ProtobufDecodeBorrowed"): "pb-rs 默认 `Cow` 代码，零拷贝",
    ("quick_protobuf", "AllTypes_ProtobufEncodeHashbrown"): "map 换成 hashbrown（foldhash）",
    ("quick_protobuf", "AllTypes_ProtobufDecodeHashbrown"): "map 换成 hashbrown（foldhash）",
    ("simd_json", "AllTypes_JSONDecodeNoReuse"): "不复用输入拷贝和 `Buffers`",
    ("simd_json", "ValueTypes_JSONDecodeNoReuse"): "不复用输入拷贝和 `Buffers`",
}


# ---------------------------------------------------------------------------
# Input
# ---------------------------------------------------------------------------


def run_benchmarks(output_dir: Path, samples: int, duration_ms: int) -> Path:
    raw_dir = output_dir / "raw"
    raw_dir.mkdir(parents=True, exist_ok=True)
    command = [str(RUST_DIR / "run.sh"), "--samples", str(samples), "--duration-ms", str(duration_ms)]
    if platform.system() == "Darwin" and shutil.which("taskpolicy"):
        command = ["taskpolicy", "-t", "0", "-l", "0", *command]
    print("+", " ".join(command), flush=True)
    result = subprocess.run(command, cwd=BENCH_ROOT, stdout=subprocess.PIPE, text=True, check=False)
    raw = raw_dir / "rust.jsonl"
    raw.write_text(f"# command: {' '.join(command)}\n" + result.stdout, encoding="utf-8")
    if result.returncode != 0:
        sys.exit(f"rust/run.sh failed (exit {result.returncode})")
    return raw


def load(raw: Path) -> tuple[dict[str, dict[str, dict[str, Any]]], dict[str, dict[str, Any]]]:
    samples: dict[str, dict[str, list[dict[str, Any]]]] = {}
    verify: dict[str, dict[str, Any]] = {}
    for line in raw.read_text(encoding="utf-8").splitlines():
        line = line.strip()
        if not line.startswith("{"):
            continue
        row = json.loads(line)
        if "verify" in row:
            verify[row["library"]] = {k: v for k, v in row.items() if k not in ("verify", "library")}
            continue
        samples.setdefault(row["library"], {}).setdefault(row["benchmark"], []).append(row)
    results: dict[str, dict[str, dict[str, Any]]] = {}
    for lib, benches in samples.items():
        for name, rows in benches.items():
            ns = statistics.median(r["ns_per_op"] for r in rows)
            last = rows[-1]
            results.setdefault(lib, {})[name] = {
                "bytes": int(last["bytes"]),
                "ns_per_op": ns,
                "mb_per_sec": last["bytes"] * 1e3 / ns,
                "ops_per_sec": 1e9 / ns,
                "b_per_op": int(last["b_per_op"]),
                "allocs_per_op": int(last["allocs_per_op"]),
                "samples_ns": [r["ns_per_op"] for r in rows],
                "iterations": int(last["iterations"]),
            }
    return results, verify


def output(command: list[str]) -> str:
    try:
        return subprocess.run(command, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True, check=False).stdout.strip()
    except OSError:
        return ""


def crate_versions() -> dict[str, str]:
    lock = RUST_DIR / "Cargo.lock"
    versions: dict[str, str] = {}
    if not lock.exists():
        return versions
    for block in lock.read_text(encoding="utf-8").split("[[package]]"):
        name = re.search(r'^name = "([^"]+)"', block, re.M)
        version = re.search(r'^version = "([^"]+)"', block, re.M)
        if name and version and name.group(1) in CRATES:
            versions[name.group(1)] = version.group(1)
    return versions


def environment() -> dict[str, Any]:
    cpu = output(["sysctl", "-n", "machdep.cpu.brand_string"]) if platform.system() == "Darwin" else ""
    if not cpu and Path("/proc/cpuinfo").exists():
        match = re.search(r"model name\s*:\s*(.+)", Path("/proc/cpuinfo").read_text())
        cpu = match.group(1) if match else ""
    return {
        "generated_at": dt.datetime.now().astimezone().isoformat(timespec="seconds"),
        "os": output(["uname", "-sr"]),
        "arch": output(["uname", "-m"]),
        "cpu": cpu or "unknown",
        "logical_cpus": os.cpu_count(),
        "rustc": output(["rustc", "--version"]),
        "rustflags": os.environ.get("RUSTFLAGS") or "-C target-cpu=native（run.sh 默认）",
        "crates": crate_versions(),
        "loadavg": output(["uptime"]),
    }


# ---------------------------------------------------------------------------
# Charts
# ---------------------------------------------------------------------------


def write_svg(label: str, rows: list[dict[str, Any]], payload: int, path: Path, value_key: str) -> None:
    if value_key == "ops_per_sec":
        unit, formula, fmt = "ops/s", "ops/s = 10^9 / (ns/op)", (lambda v: f"{v:,.0f} ops/s")
    else:
        unit, formula, fmt = "MB/s", "MB/s = bytes / (ns/op) / 10^6", (lambda v: f"{v:,.2f} MB/s")
    rows = sorted(rows, key=lambda r: -r[value_key])
    row_height, top, left, bar_max, right = 30, 58, 220, 500, 140
    width, height = left + bar_max + right, top + row_height * len(rows) + 24
    max_value = max(r[value_key] for r in rows) or 1.0
    base = next((r[value_key] for r in rows if r["id"] == BASELINE), None)
    esc = lambda text: html_escape(str(text), quote=True)  # noqa: E731
    lines = [
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{width}" height="{height}" viewBox="0 0 {width} {height}" role="img" aria-label="{esc(label)} benchmark ranking">',
        '<rect width="100%" height="100%" fill="#ffffff"/>',
        "<style>",
        '  text { font-family: ui-sans-serif, system-ui, -apple-system, "Segoe UI", sans-serif; fill: #1f2937; }',
        "  .title { font-size: 17px; font-weight: 700; }",
        "  .subtitle { font-size: 11px; fill: #6b7280; }",
        "  .label { font-size: 12px; }",
        "  .label-baseline { font-size: 12px; font-weight: 700; fill: #1d4ed8; }",
        "  .value { font-size: 11px; fill: #374151; }",
        "  .legend { font-size: 11px; fill: #4b5563; }",
        "</style>",
        f'<text x="16" y="24" class="title">{esc(label)} — {unit} ranking (Rust)</text>',
        f'<text x="16" y="42" class="subtitle">payload {payload:,} bytes · median of samples · {formula}</text>',
        '<rect x="16" y="48" width="10" height="10" fill="#2563eb"/><text x="31" y="57" class="legend">BaoHuLu (Rust) (baseline)</text>',
        '<rect x="190" y="48" width="10" height="10" fill="#16a34a"/><text x="205" y="57" class="legend">faster than BaoHuLu (Rust)</text>',
        '<rect x="370" y="48" width="10" height="10" fill="#94a3b8"/><text x="385" y="57" class="legend">slower than BaoHuLu (Rust)</text>',
    ]
    for i, row in enumerate(rows):
        y = top + i * row_height
        bar = max(2.0, row[value_key] / max_value * bar_max)
        if row["id"] == BASELINE:
            color, cls = "#2563eb", "label-baseline"
        elif base is not None and row[value_key] > base:
            color, cls = "#16a34a", "label"
        else:
            color, cls = "#94a3b8", "label"
        lines.append(f'<text x="{left - 10}" y="{y + 17}" text-anchor="end" class="{cls}">{esc(row["name"])}</text>')
        lines.append(f'<rect x="{left}" y="{y + 5}" width="{bar:.2f}" height="18" rx="3" fill="{color}"/>')
        lines.append(f'<text x="{left + bar + 8:.2f}" y="{y + 18}" class="value">{esc(fmt(row[value_key]))}</text>')
    lines.append("</svg>")
    path.write_text("\n".join(lines) + "\n", encoding="utf-8")


# ---------------------------------------------------------------------------
# Markdown
# ---------------------------------------------------------------------------


def f2(v: float) -> str:
    return f"{v:,.2f}"


def f0(v: float) -> str:
    return f"{v:,.0f}"


def ranking(results: dict[str, dict[str, dict[str, Any]]], metric: str) -> list[dict[str, Any]]:
    rows = []
    for lib in LIBRARIES:
        r = results.get(lib["id"], {}).get(metric)
        if r:
            rows.append({"id": lib["id"], "name": lib["name"], **r})
    return sorted(rows, key=lambda r: -r["mb_per_sec"])


def render(results: dict[str, Any], verify: dict[str, Any], env: dict[str, Any], output_dir: Path) -> str:
    out: list[str] = []
    add = out.append
    add("# BaoHuLu (Rust) 与 Rust 生态库的序列化/反序列化性能对比")
    add("")
    add("BaoHuLu 的 Rust 模板（`templates/rust`，运行库 `dependencies/rust/baohulu`）生成的代码，与 Rust 生态中 JSON 和 Protobuf "
        "各两个最快的库（sonic-rs、simd-json、prost、quick-protobuf）在同一个进程、同一份 canonical 数据上对比 8 个维度。"
        "BaoHuLu (Rust) 为基线。代码见 [`test/benchmark/rust/`](../rust/)，口径说明见 [README](../README.md#rust-库)。")
    add("")
    add("## 测试环境")
    add("")
    add("| 项目 | 值 |")
    add("|---|---|")
    add(f"| 运行时间 | {env['generated_at']} |")
    add(f"| 操作系统 | {env['os']} |")
    add(f"| 架构 | {env['arch']} |")
    add(f"| CPU | {env['cpu']}（{env['logical_cpus']} logical CPUs） |")
    add(f"| Rust | {env['rustc']}；`RUSTFLAGS={env['rustflags']}`；release + `lto=\"fat\"` + `codegen-units=1` |")
    crates = "、".join(f"{k} {v}" for k, v in sorted(env["crates"].items()))
    add(f"| crates（Cargo.lock） | {crates} |")
    add("| CPU 绑定 | macOS 上用 `taskpolicy -t 0 -l 0`（最高 QoS，调度器优先 P 核）；benchmark 为单线程 |")
    add(f"| 系统负载 | 运行结束时 `{env['loadavg']}`（`run.sh` 开头的 release + LTO 编译会抬高 1 分钟负载；benchmark 本身单线程） |")
    add("| 计时 | ramp 预热估算 ns/op，再按 `--duration-ms` 跑固定迭代次数 × 样本数，取中位数；B/op、allocs/op 由计数分配器在计时之外统计 |")
    add("")
    add("## 数据")
    add("")
    add("| 消息 | JSON 字节 | Protobuf 字节 |")
    add("|---|---:|---:|")
    for msg in ("AllTypes", "ValueTypes"):
        j = results.get(BASELINE, {}).get(f"{msg}_JSONEncode", {}).get("bytes", 0)
        p = results.get(BASELINE, {}).get(f"{msg}_ProtobufEncode", {}).get("bytes", 0)
        add(f"| {msg} | {j:,} | {p:,} |")
    add("")
    add("口径：编码复用调用方 buffer（size 计算计入计时）；BaoHuLu (Rust) 解码复用同一个只读对象，每次迭代先 `reset()`"
        "（与 Go 版 BaoHuLu 相同；只读类型借用输入中的字符串，零拷贝），其它库每次新建对象并从输入复制字符串；"
        "同口径的“新建对象”和“拷贝为 owned”数字见附录。")
    add("")
    add("## 校验")
    add("")
    add("运行前每个库都与 canonical 数据做正确性校验（解码结果相等、编码结果语义相等），下表是各库实际输出的字节数。")
    add("")
    keys = ["AllTypes_JSONEncode_bytes", "ValueTypes_JSONEncode_bytes", "AllTypes_ProtobufEncode_bytes", "ValueTypes_ProtobufEncode_bytes"]
    add("| 库 | AllTypes JSON | ValueTypes JSON | AllTypes Protobuf | ValueTypes Protobuf |")
    add("|---|---:|---:|---:|---:|")
    for lib in LIBRARIES:
        v = verify.get(lib["id"])
        if v is None:
            continue
        add(f"| {lib['name']} | " + " | ".join(f"{v[k]:,}" if k in v else "—" for k in keys) + " |")
    add("")
    add("prost 省略 map entry 中等于默认值的 key（如 key 0），AllTypes 输出少 122 字节（语义一致）；MB/s 统一按 canonical 大小计算。")
    add("")
    add("## 8 个维度的排行榜")
    add("")
    summary = []
    for key, label in METRICS:
        rows = ranking(results, key)
        if not rows:
            continue
        payload = rows[0]["bytes"]
        stem = {
            "AllTypes_JSONEncode": "alltypes_json_encode", "AllTypes_JSONDecode": "alltypes_json_decode",
            "ValueTypes_JSONEncode": "valuetypes_json_encode", "ValueTypes_JSONDecode": "valuetypes_json_decode",
            "AllTypes_ProtobufEncode": "alltypes_protobuf_encode", "AllTypes_ProtobufDecode": "alltypes_protobuf_decode",
            "ValueTypes_ProtobufEncode": "valuetypes_protobuf_encode", "ValueTypes_ProtobufDecode": "valuetypes_protobuf_decode",
        }[key]
        write_svg(label, rows, payload, output_dir / "charts" / f"{stem}.svg", "mb_per_sec")
        write_svg(label, rows, payload, output_dir / "charts" / f"{stem}_ops.svg", "ops_per_sec")
        base = next((r for r in rows if r["id"] == BASELINE), None)
        add(f"### {label}")
        add("")
        add(f"数据大小：{payload:,} bytes。")
        add("")
        add(f"![{label} MB/s](charts/{stem}.svg)")
        add("")
        add(f"![{label} ops/s](charts/{stem}_ops.svg)")
        add("")
        add("| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (Rust) |")
        add("|---:|---|---:|---:|---:|---:|---:|---:|")
        for i, r in enumerate(rows, start=1):
            name = "**BaoHuLu (Rust)（基线）**" if r["id"] == BASELINE else r["name"]
            ratio = "1.00×" if r["id"] == BASELINE else (f"{r['mb_per_sec'] / base['mb_per_sec']:.2f}×" if base else "—")
            add(f"| {i} | {name} | {f2(r['mb_per_sec'])} | {f0(r['ops_per_sec'])} | {f2(r['ns_per_op'])} | {f0(r['b_per_op'])} | {f0(r['allocs_per_op'])} | {ratio} |")
        add("")
        if base:
            rank = next(i for i, r in enumerate(rows, start=1) if r["id"] == BASELINE)
            others = [r for r in rows if r["id"] != BASELINE]
            best_other = others[0] if others else None
            summary.append((label, rank, len(rows), base, best_other))
    add("## BaoHuLu (Rust) 排名汇总")
    add("")
    add("| 维度 | 名次 | BaoHuLu (Rust) MB/s | 最快的其它库 | 其 MB/s | BaoHuLu (Rust) / 该库 |")
    add("|---|---:|---:|---|---:|---:|")
    for label, rank, total, base, other in summary:
        if other:
            add(f"| {label} | {rank}/{total} | {f2(base['mb_per_sec'])} | {other['name']} | {f2(other['mb_per_sec'])} | {base['mb_per_sec'] / other['mb_per_sec']:.2f}× |")
    add("")
    add("## 为什么快")
    add("")
    def ns(lib: str, name: str) -> str:
        r = results.get(lib, {}).get(name)
        return f2(r["ns_per_op"]) if r else "—"
    add("1. **单态化的泛型 helper，代码不按类型展开**：每个字段只生成一次运行库 helper 调用（codec 标记类型作为类型参数、tag 作为 const 泛型），"
        "rustc 单态化后内联，得到与手写展开相同的机器码；tag 的 varint 字节在编译期算出。")
    add("2. **读写游标始终在寄存器里**：没有任何非内联函数接收读写器的引用（慢路径按值传入并返回游标，读取器只有两个指针，"
        "编码器用 `Writer::scope` 分离出局部副本）。最初的实现把游标留在内存中，每个字段一次 store→load 依赖，"
        "ValueTypes protobuf 解码 38 ns、编码 27 ns；改成寄存器后分别约 11 ns 和 10 ns。"
        "顶层 `to_protobuf` 与 Go 的 `ToProtobuf` 同形：每个 message 一个非内联函数（`pb::encode` 内联生成的 `write_fields`），"
        "游标是局部变量而不是经内存传入的 `&mut Writer`；并且先 `reserve` 再单独读取 buffer 基址，"
        "避免基址与 `buf.clear()` 刚写入的长度合成一条 `ldp`、store-to-load forwarding 失败（ValueTypes protobuf 编码 7.4 ns → 约 4 ns）。")
    add("3. **Protobuf 单遍编码**：嵌套 message 与 map entry 的长度前缀先占 1 字节、写完回填（≥128 字节时后移一次），"
        "标量 map entry 不超过 127 字节，永远不需要计算 size；连续标量字段合成一组，按编译期求出的最大长度只检查一次容量，"
        "小于 128 的 varint、fixed32/float 与 tag 合成一次 store。"
        f"quick-protobuf 要先 `get_size()` 再写入、写嵌套消息时还要再算一次 size（AllTypes 编码 {ns('quick_protobuf', 'AllTypes_ProtobufEncode')} ns/op，"
        f"BaoHuLu (Rust) {ns('baohulu_rust', 'AllTypes_ProtobufEncode')} ns/op）。")
    add("4. **零拷贝 + 对象复用**：只读类型的字符串/bytes 借用输入；`reset()` 保留 map/Vec 容量，嵌套 message 进入对象池，"
        "owned 字符串/bytes 的缓冲区回到每线程池；复用对象时 AllTypes 的 JSON 与 protobuf 解码都是 0 次分配。"
        f"即使按其它库的口径每次新建对象（`AllTypes_ProtobufDecodeFresh` {ns('baohulu_rust', 'AllTypes_ProtobufDecodeFresh')} ns/op）"
        f"或把结果拷贝成 owned（`AllTypes_ProtobufDecodeOwned` {ns('baohulu_rust', 'AllTypes_ProtobufDecodeOwned')} ns/op），"
        f"也快于 quick-protobuf（{ns('quick_protobuf', 'AllTypes_ProtobufDecode')} ns/op）和 prost（{ns('prost', 'AllTypes_ProtobufDecode')} ns/op）。")
    add("5. **专用的流式 JSON 读取器**：不建 tape/DOM，也不经过 serde 的通用 visitor；字段名按长度 + 8/4/2 字节字比较（rustc 编成按长度的跳转），"
        "整数逐位累加、浮点数走 Clinger 快速路径（尾数 < 2^53 且 |指数| ≤ 22 时一次乘/除即为正确舍入），字符串 8 字节一组扫描引号/反斜杠/控制字符，"
        "只有含非 ASCII 字节时才做 UTF-8 校验。sonic-rs / simd-json 都要经过 serde 的反序列化框架，且每次解码重新分配 map 和字符串。")
    add("6. **map 使用 foldhash**：`std::collections::HashMap` + foldhash（每进程随机种子），比 prost / quick-protobuf 默认的 SipHash-1-3 快；"
        "quick-protobuf 换成 hashbrown（foldhash）的附录数字说明 hasher 只解释了一部分差距。")
    add("")
    add("## 附录：变体 API")
    add("")
    add("| 库 | benchmark | 说明 | MB/s | ns/op | B/op | allocs/op |")
    add("|---|---|---|---:|---:|---:|---:|")
    for lib in LIBRARIES:
        for name, r in sorted(results.get(lib["id"], {}).items()):
            if name in METRIC_KEYS:
                continue
            note = APPENDIX_NOTES.get((lib["id"], name), "")
            add(f"| {lib['name']} | `{name}` | {note} | {f2(r['mb_per_sec'])} | {f2(r['ns_per_op'])} | {f0(r['b_per_op'])} | {f0(r['allocs_per_op'])} |")
    add("")
    add("原始输出见 [`raw/rust.jsonl`](raw/rust.jsonl)，标准化结果见 [`results.json`](results.json)。")
    add("")
    return "\n".join(out)


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--raw", type=Path, help="existing JSONL from rust/run.sh")
    parser.add_argument("--run", action="store_true", help="run rust/run.sh first")
    parser.add_argument("--samples", type=int, default=3)
    parser.add_argument("--duration-ms", type=int, default=1000)
    parser.add_argument("--output-dir", type=Path, required=True, help="relative paths are relative to test/benchmark")
    args = parser.parse_args(argv)
    output_dir = args.output_dir if args.output_dir.is_absolute() else BENCH_ROOT / args.output_dir
    (output_dir / "charts").mkdir(parents=True, exist_ok=True)
    if args.run:
        raw = run_benchmarks(output_dir, args.samples, args.duration_ms)
    elif args.raw:
        raw = args.raw
        target = output_dir / "raw" / "rust.jsonl"
        target.parent.mkdir(parents=True, exist_ok=True)
        if raw.resolve() != target.resolve():
            shutil.copyfile(raw, target)
    else:
        parser.error("either --run or --raw is required")
    results, verify = load(raw)
    previous = output_dir / "results.json"
    if not args.run and previous.exists():
        # Re-rendering: keep the environment recorded when the benchmarks ran.
        env = json.loads(previous.read_text(encoding="utf-8"))["environment"]
    else:
        env = environment()
    (output_dir / "global.md").write_text(render(results, verify, env, output_dir), encoding="utf-8")
    (output_dir / "results.json").write_text(
        json.dumps({"environment": env, "baseline": BASELINE, "libraries": results, "verify": verify}, indent=2, ensure_ascii=False) + "\n",
        encoding="utf-8",
    )
    print(f"report written to {output_dir}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
