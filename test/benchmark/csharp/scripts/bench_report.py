#!/usr/bin/env python3
"""Run the C# BenchmarkDotNet suite and generate Markdown/SVG reports.

Mirrors ../../scripts/bench_report.py (the Go suite): same 8 dimensions, same
canonical payloads, same MB/s definition, same chart style. Output goes to
test/benchmark/csharp/reports/.

Usage (from test/benchmark/csharp):
    python3 scripts/bench_report.py                      # verify + run everything + report
    python3 scripts/bench_report.py --only baohulu --only google_protobuf
    python3 scripts/bench_report.py --report-only        # re-render from reports/results.json
    python3 scripts/bench_report.py --go-baseline        # also run Go BaoHuLu on this machine
"""

from __future__ import annotations

import argparse
import datetime as dt
import importlib.util
import json
import os
import platform
import re
import shutil
import statistics
import subprocess
import sys
from pathlib import Path
from typing import Any

CS_ROOT = Path(__file__).resolve().parents[1]
BENCH_ROOT = CS_ROOT.parent
REPORTS_DIR = CS_ROOT / "reports"
RAW_DIR = REPORTS_DIR / "raw"
CHARTS_DIR = REPORTS_DIR / "charts"
RESULTS_PATH = REPORTS_DIR / "results.json"


def set_reports_dir(path: Path) -> None:
    """Writes reports/raw/charts/results.json under `path` instead of csharp/reports (--reports-dir)."""
    global REPORTS_DIR, RAW_DIR, CHARTS_DIR, RESULTS_PATH
    REPORTS_DIR = path.resolve()
    RAW_DIR = REPORTS_DIR / "raw"
    CHARTS_DIR = REPORTS_DIR / "charts"
    RESULTS_PATH = REPORTS_DIR / "results.json"


def rel(target: Path) -> str:
    """Link from a report in REPORTS_DIR to `target`, so links work wherever the reports are written."""
    return Path(os.path.relpath(target, REPORTS_DIR)).as_posix()
DATA_DIR = BENCH_ROOT / "internal" / "benchdata" / "data"
DLL = CS_ROOT / "bin" / "Release" / "net10.0" / "BaoHuLu.CSharpBench.dll"

# Reuse the Go suite's metric definitions and SVG chart renderer so both reports look alike.
_spec = importlib.util.spec_from_file_location("go_bench_report", BENCH_ROOT / "scripts" / "bench_report.py")
go_report = importlib.util.module_from_spec(_spec)
assert _spec.loader is not None
sys.modules["go_bench_report"] = go_report
_spec.loader.exec_module(go_report)
Metric = go_report.Metric
METRICS = go_report.METRICS
METRIC_BY_KEY = go_report.METRIC_BY_KEY
write_svg_chart = go_report.write_svg_chart

JSON_CAPS = go_report.JSON_CAPS
PROTO_CAPS = go_report.PROTO_CAPS
BOTH_CAPS = go_report.BOTH_CAPS

from libraries import LIBRARIES  # noqa: E402  (scripts/libraries.py)

LIB_BY_ID = {lib["id"]: lib for lib in LIBRARIES}
LIB_ORDER = [lib["id"] for lib in LIBRARIES]


# ---------------------------------------------------------------------------
# Running
# ---------------------------------------------------------------------------


def run(cmd: list[str], cwd: Path | None = None, log: Path | None = None) -> str:
    print("+", " ".join(cmd), flush=True)
    proc = subprocess.run(cmd, cwd=cwd, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    if log is not None:
        log.write_text(proc.stdout, encoding="utf-8")
    if proc.returncode != 0:
        sys.stdout.write(proc.stdout[-4000:])
        raise SystemExit(f"command failed ({proc.returncode}): {' '.join(cmd)}")
    return proc.stdout


def payload_sizes() -> dict[str, int]:
    sizes: dict[str, int] = {}
    for message in ("AllTypes", "ValueTypes"):
        sizes[f"{message}_json"] = (DATA_DIR / f"{message}.json").stat().st_size
        sizes[f"{message}_protobuf"] = (DATA_DIR / f"{message}.pb").stat().st_size
    return sizes


def payload_for(method: str, sizes: dict[str, int]) -> int | None:
    m = re.match(r"(AllTypes|ValueTypes)_(JSON|Protobuf)", method)
    if not m:
        return None
    return sizes[f"{m.group(1)}_{'json' if m.group(2) == 'JSON' else 'protobuf'}"]


def parse_bdn_report(path: Path, sizes: dict[str, int]) -> dict[str, Any]:
    data = json.loads(path.read_text(encoding="utf-8"))
    out: dict[str, Any] = {}
    for b in data["Benchmarks"]:
        method = b["Method"]
        stats = b["Statistics"]
        mem = b.get("Memory") or {}
        total_ops = mem.get("TotalOperations") or 1
        per_launch: dict[int, list[float]] = {}
        for m in b.get("Measurements", []):
            if m["IterationMode"] == "Workload" and m["IterationStage"] == "Actual":
                per_launch.setdefault(m["LaunchIndex"], []).append(m["Nanoseconds"] / m["Operations"])
        launch_medians = [statistics.median(v) for _, v in sorted(per_launch.items())]
        ns = stats["Median"]
        payload = payload_for(method, sizes)
        out[method] = {
            "ns_per_op": ns,
            "mean_ns": stats["Mean"],
            "stddev_ns": stats["StandardDeviation"],
            "ci99_margin_ns": (stats.get("ConfidenceInterval") or {}).get("Margin"),
            "iterations": stats["N"],
            "launch_medians_ns": launch_medians,
            "bytes_per_op": mem.get("BytesAllocatedPerOperation"),
            "gen0_per_1k": mem.get("Gen0Collections", 0) * 1000.0 / total_ops,
            "gen1_per_1k": mem.get("Gen1Collections", 0) * 1000.0 / total_ops,
            "gen2_per_1k": mem.get("Gen2Collections", 0) * 1000.0 / total_ops,
            "ops_per_sec": 1e9 / ns,
            "payload_bytes": payload,
            "mb_per_sec": (payload * 1e9 / ns / 1e6) if payload else None,
        }
    return {"host": data["HostEnvironmentInfo"], "benchmarks": out}


def run_go_baseline(sizes: dict[str, int], benchtime: str, count: int) -> dict[str, Any]:
    """Run the Go BaoHuLu package on this machine so Go vs C# is a same-hardware comparison."""
    go = shutil.which("go")
    if not go:
        return {"status": "skipped", "reason": "go not found in PATH"}
    output = run(
        [go, "test", "./baohulu", "-run", "^$", "-bench", ".", "-benchmem", f"-benchtime={benchtime}", f"-count={count}"],
        cwd=BENCH_ROOT,
        log=RAW_DIR / "go_baohulu.txt",
    )
    parsed = go_report.parse_go_bench_output(output)
    results = {}
    for name, samples in parsed.items():
        payload = payload_for(name, sizes)
        if payload is None:
            continue
        results[name] = go_report.build_benchmark_result(samples, payload)
    version = subprocess.run([go, "version"], text=True, capture_output=True).stdout.strip()
    return {"status": "ok", "go_version": version, "benchtime": benchtime, "count": count, "benchmarks": results}


def collect_environment(host: dict[str, Any] | None, args: argparse.Namespace) -> dict[str, Any]:
    env: dict[str, Any] = {
        "timestamp": dt.datetime.now().astimezone().isoformat(timespec="seconds"),
        "os": f"{platform.system()} {platform.release()}",
        "arch": platform.machine(),
        "job": {
            "launch_count": args.launch_count,
            "warmup_count": args.warmup_count,
            "iteration_count": args.iteration_count,
            "iteration_time_ms": args.iteration_time,
        },
    }
    if host:
        env.update(
            {
                "bdn_version": host.get("BenchmarkDotNetVersion"),
                "os_version": host.get("OsVersion"),
                "cpu": host.get("ProcessorName"),
                "cores": host.get("LogicalCoreCount"),
                "runtime": host.get("RuntimeVersion"),
                "jit": "RyuJIT" if host.get("HasRyuJit") else "?",
                "architecture": host.get("Architecture"),
                "sdk": host.get("DotNetCliVersion"),
            }
        )
    try:
        env["load_average"] = os.getloadavg()
    except OSError:
        pass
    return env


def run_all(args: argparse.Namespace) -> dict[str, Any]:
    RAW_DIR.mkdir(parents=True, exist_ok=True)
    sizes = payload_sizes()
    run(["dotnet", "build", "-c", "Release", "--nologo"], cwd=CS_ROOT, log=RAW_DIR / "build.log")
    run(["dotnet", str(DLL), "verify", "--sizes-out", str(RAW_DIR / "encoded_sizes.json")], cwd=CS_ROOT,
        log=RAW_DIR / "verify.txt")

    previous: dict[str, Any] = {}
    if args.only and RESULTS_PATH.exists():
        previous = json.loads(RESULTS_PATH.read_text(encoding="utf-8"))

    selected = args.only or LIB_ORDER
    libraries: dict[str, Any] = dict(previous.get("libraries", {}))
    host = None
    artifacts = CS_ROOT / "BenchmarkDotNet.Artifacts"
    for lib_id in selected:
        lib = LIB_BY_ID[lib_id]
        cls = lib["class"]
        shutil.rmtree(artifacts, ignore_errors=True)
        cmd = [
            "dotnet", str(DLL),
            "--filter", f"*.{cls}.*",
            "--launchCount", str(args.launch_count),
            "--warmupCount", str(args.warmup_count),
            "--iterationCount", str(args.iteration_count),
            "--iterationTime", str(args.iteration_time),
            "--artifacts", str(artifacts),
        ]
        run(cmd, cwd=CS_ROOT, log=RAW_DIR / f"{lib_id}.log")
        report = next((artifacts / "results").glob(f"*.{cls}-report-full.json"))
        shutil.copy(report, RAW_DIR / f"{lib_id}.json")
        md = next((artifacts / "results").glob(f"*.{cls}-report-github.md"), None)
        if md:
            shutil.copy(md, RAW_DIR / f"{lib_id}.md")
        parsed = parse_bdn_report(report, sizes)
        host = parsed["host"]
        libraries[lib_id] = {"status": "ok", "benchmarks": parsed["benchmarks"]}
    shutil.rmtree(artifacts, ignore_errors=True)

    results = {
        "environment": collect_environment(host, args) if host else previous.get("environment", {}),
        "payloads": sizes,
        "encoded_sizes": json.loads((RAW_DIR / "encoded_sizes.json").read_text(encoding="utf-8")),
        "libraries": libraries,
        "go_baseline": previous.get("go_baseline"),
    }
    if args.go_baseline:
        results["go_baseline"] = run_go_baseline(sizes, args.go_benchtime, args.go_count)
    RESULTS_PATH.write_text(json.dumps(results, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    return results


# ---------------------------------------------------------------------------
# Rendering helpers
# ---------------------------------------------------------------------------


def fmt(value: float | None, digits: int = 2) -> str:
    if value is None:
        return "—"
    return f"{value:,.{digits}f}"


def fmt_int(value: float | int | None) -> str:
    if value is None:
        return "—"
    return f"{int(round(value)):,}"


def fmt_ns(ns: float) -> str:
    return f"{ns:,.1f}" if ns < 1000 else f"{ns:,.0f}"


def metric_result(results: dict[str, Any], lib_id: str, method: str) -> dict[str, Any] | None:
    lib = results["libraries"].get(lib_id)
    if not lib or lib.get("status") != "ok":
        return None
    return lib["benchmarks"].get(method)


def baseline_mb(results: dict[str, Any], method: str) -> float | None:
    r = metric_result(results, "baohulu", method)
    return r["mb_per_sec"] if r else None


def ratio_text(results: dict[str, Any], lib_id: str, method: str) -> str:
    r = metric_result(results, lib_id, method)
    base = baseline_mb(results, method)
    if not r or not base or r.get("mb_per_sec") is None:
        return "—"
    return f"{r['mb_per_sec'] / base:.2f}×"


def result_cells(r: dict[str, Any] | None) -> list[str]:
    if r is None:
        return ["—"] * 6
    return [
        fmt(r["mb_per_sec"]),
        fmt_int(r["ops_per_sec"]),
        fmt_ns(r["ns_per_op"]),
        fmt_int(r["bytes_per_op"]),
        fmt(r["gen0_per_1k"], 3),
        fmt(r["gen1_per_1k"], 3),
    ]


RESULT_HEADER = "| MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op |"
RESULT_ALIGN = "|---:|---:|---:|---:|---:|---:|"


def ranking_rows(results: dict[str, Any], metric: Metric) -> list[dict[str, Any]]:
    rows = []
    for lib_id in LIB_ORDER:
        lib = LIB_BY_ID[lib_id]
        if not lib["capabilities"].get(metric.capability):
            continue
        r = metric_result(results, lib_id, metric.key)
        if r is None:
            continue
        rows.append({"id": lib_id, "chart_name": lib["chart_name"], "name": lib["name"], **r})
    rows.sort(key=lambda row: row["mb_per_sec"], reverse=True)
    return rows


def job_text(env: dict[str, Any]) -> str:
    job = env.get("job", {})
    return (
        f"launchCount={job.get('launch_count')}, warmupCount={job.get('warmup_count')}, "
        f"iterationCount={job.get('iteration_count')}, iterationTime={job.get('iteration_time_ms')}ms"
    )


def faster_entries(results: dict[str, Any]) -> list[tuple[dict[str, Any], Metric, float, dict, dict]]:
    entries = []
    for lib_id in LIB_ORDER:
        if lib_id == "baohulu":
            continue
        lib = LIB_BY_ID[lib_id]
        for metric in METRICS:
            if not lib["capabilities"].get(metric.capability):
                continue
            r = metric_result(results, lib_id, metric.key)
            base = metric_result(results, "baohulu", metric.key)
            if r and base and r["mb_per_sec"] > base["mb_per_sec"]:
                entries.append((lib, metric, r["mb_per_sec"] / base["mb_per_sec"], r, base))
    return entries


def appendix_methods(results: dict[str, Any], lib_id: str) -> list[str]:
    lib = results["libraries"].get(lib_id)
    if not lib or lib.get("status") != "ok":
        return []
    return [m for m in lib["benchmarks"] if m not in METRIC_BY_KEY]


# ---------------------------------------------------------------------------
# Per-library report
# ---------------------------------------------------------------------------


def render_library_report(lib: dict[str, Any], results: dict[str, Any]) -> str:
    env = results.get("environment", {})
    sizes = results["payloads"]
    encoded = results.get("encoded_sizes", {}).get(lib["class"].replace("Benchmarks", ""), {})
    lines = [
        f"# {lib['name']} — C# 性能报告",
        "",
        f"[返回全局报告](global.md)",
        "",
        "## 库信息",
        "",
        "| 项目 | 值 |",
        "|---|---|",
        f"| 库 | [{lib['name']}]({lib['url']}) |",
        f"| 版本 | {lib['version']} |",
        f"| 代码 | [`Libraries/{lib['dir']}/`]({rel(CS_ROOT / 'Libraries' / lib['dir'])}/) |",
        f"| 覆盖维度 | {lib['coverage']} |",
        f"| 测试 API | {lib['api']} |",
        f"| 运行时 | {env.get('runtime', '—')}，{env.get('cpu', '—')} |",
        f"| BenchmarkDotNet | {env.get('bdn_version', '—')}，{job_text(env)} |",
        "",
        "## 实现方式",
        "",
        lib["implementation"],
        "",
        "## 结果（8 个核心维度）",
        "",
        "MB/s 按 canonical payload 计算；ns/op 为 BenchmarkDotNet 中位数；B/op 为每次操作的托管堆分配字节数。",
        "",
        "| 维度 | payload | " + RESULT_HEADER[2:] + " 相对 BaoHuLu |",
        "|---|---:|" + RESULT_ALIGN[1:] + "---:|",
    ]
    for metric in METRICS:
        payload = sizes[f"{metric.message}_{metric.format}"]
        if not lib["capabilities"].get(metric.capability):
            lines.append(f"| {metric.label} | {payload:,} | " + " | ".join(["—"] * 6) + " | 不支持 |")
            continue
        r = metric_result(results, lib["id"], metric.key)
        lines.append(f"| {metric.label} | {payload:,} | " + " | ".join(result_cells(r)) + f" | {ratio_text(results, lib['id'], metric.key)} |")

    if encoded:
        lines += [
            "",
            "## 编码输出大小",
            "",
            "由 `verify` 命令记录（语义均与 canonical 一致）。",
            "",
            "| 维度 | 本库输出字节 | canonical 字节 | 差异 |",
            "|---|---:|---:|---:|",
        ]
        for metric in METRICS:
            if metric.key in encoded:
                payload = sizes[f"{metric.message}_{metric.format}"]
                diff = encoded[metric.key] - payload
                lines.append(f"| {metric.label} | {encoded[metric.key]:,} | {payload:,} | {diff:+,} |")

    extra = appendix_methods(results, lib["id"])
    if extra:
        lines += ["", "## 附录变体", "", "| 方法 | " + RESULT_HEADER[2:], "|---|" + RESULT_ALIGN[1:]]
        for method in extra:
            r = metric_result(results, lib["id"], method)
            lines.append(f"| `{method}` | " + " | ".join(result_cells(r)) + " |")
        if lib.get("appendix_notes"):
            lines += ["", lib["appendix_notes"]]

    lines += ["", "## 性能分析", "", lib["performance_notes"]]

    if lib["id"] != "baohulu":
        faster = [e for e in faster_entries(results) if e[0]["id"] == lib["id"]]
        lines += ["", "## 与 BaoHuLu 的比较", ""]
        if faster:
            for _, metric, ratio, r, base in faster:
                lines.append(
                    f"- **{metric.label}**：本库 {fmt(r['mb_per_sec'])} MB/s，BaoHuLu {fmt(base['mb_per_sec'])} MB/s，快 **{ratio:.2f}×**。"
                )
                why = lib.get("why_faster", {}).get(metric.key)
                if why:
                    lines.append(f"  - {why}")
        else:
            lines.append("在本库支持的所有维度上，BaoHuLu 都更快。")

    lines += ["", f"原始数据：[`raw/{lib['id']}.json`](raw/{lib['id']}.json)、[`raw/{lib['id']}.md`](raw/{lib['id']}.md)", ""]
    return "\n".join(lines)


# ---------------------------------------------------------------------------
# Global report
# ---------------------------------------------------------------------------


def render_global_report(results: dict[str, Any]) -> str:
    from libraries import GLOBAL_TEXT  # hand-written analysis paragraphs

    env = results.get("environment", {})
    sizes = results["payloads"]
    load = env.get("load_average") or []
    load_text = " / ".join(f"{x:.2f}" for x in load[:3]) if load else "—"
    method_notes = (
        GLOBAL_TEXT["method_notes"]
        .replace("](../README.md", f"]({rel(CS_ROOT / 'README.md')})")
        .replace("{{load_average}}", load_text)
        .replace("{{cores}}", str(env.get("cores", "—")))
    )
    lines = [
        "# BaoHuLu C# 序列化/反序列化性能对比报告",
        "",
        f"本报告比较 BaoHuLu C# 生成代码与 C#/.NET 生态中 {len(LIBRARIES) - 2} 个 JSON/protobuf 库（{len(LIBRARIES) - 1} 个对比项，System.Text.Json 分反射和源生成两种模式）"
        "在 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode 性能，共 8 个核心维度。"
        f"方法与 Go 版报告（[`test/benchmark/reports/global.md`]({rel(BENCH_ROOT / 'reports' / 'global.md')})）一致：同一份 canonical 输入、同一 MB/s 口径。"
        f"代码位于 [`test/benchmark/csharp/`]({rel(CS_ROOT)})。",
        "",
        "## 测试环境",
        "",
        "| 项目 | 值 |",
        "|---|---|",
        f"| 运行时间 | {env.get('timestamp', '—')} |",
        f"| 操作系统 | {env.get('os_version', env.get('os', '—'))} |",
        f"| CPU | {env.get('cpu', '—')}（{env.get('cores', '—')} logical cores） |",
        f"| .NET | {env.get('runtime', '—')}，{env.get('architecture', '—')} {env.get('jit', '')}，SDK {env.get('sdk', '—')} |",
        f"| BenchmarkDotNet | {env.get('bdn_version', '—')}，`[MemoryDiagnoser]` |",
        f"| Job | {job_text(env)}；表中 ns/op 取所有实际迭代的中位数 |",
        f"| GC | Workstation，非并发（`ServerGarbageCollector=false`、`ConcurrentGarbageCollection=false`），TieredPGO 开启 |",
        "",
        "## 数据与口径",
        "",
        "| 消息 | JSON 字节 | Protobuf 字节 |",
        "|---|---:|---:|",
        f"| AllTypes | {sizes['AllTypes_json']:,} | {sizes['AllTypes_protobuf']:,} |",
        f"| ValueTypes | {sizes['ValueTypes_json']:,} | {sizes['ValueTypes_protobuf']:,} |",
        "",
        method_notes,
        "",
        "### 各库实际输出大小",
        "",
        "所有库的编码输出都经过 `verify` 语义校验；下表是实际写出的字节数（MB/s 仍统一按 canonical 大小计算）。",
        "",
        "| 库 | AllTypes JSON | ValueTypes JSON | AllTypes Protobuf | ValueTypes Protobuf |",
        "|---|---:|---:|---:|---:|",
    ]
    encoded = results.get("encoded_sizes", {})
    for lib_id in LIB_ORDER:
        lib = LIB_BY_ID[lib_id]
        e = encoded.get(lib["class"].replace("Benchmarks", ""), {})
        cells = []
        for key in ("AllTypes_JSONEncode", "ValueTypes_JSONEncode", "AllTypes_ProtobufEncode", "ValueTypes_ProtobufEncode"):
            cells.append(fmt_int(e.get(key)) if key in e else "—")
        lines.append(f"| {lib['name']} | " + " | ".join(cells) + " |")
    lines.append(f"| *canonical* | {sizes['AllTypes_json']:,} | {sizes['ValueTypes_json']:,} | {sizes['AllTypes_protobuf']:,} | {sizes['ValueTypes_protobuf']:,} |")

    # Who beats BaoHuLu
    lines += ["", "## 超过 BaoHuLu 的库及原因", ""]
    entries = faster_entries(results)
    if not entries:
        lines.append("没有任何库在任何维度上超过 BaoHuLu。")
    current = None
    for lib, metric, ratio, r, base in entries:
        if lib["id"] != current:
            current = lib["id"]
            lines += [f"### {lib['name']}", ""]
        lines.append(f"- **{metric.label}**：本库 {fmt(r['mb_per_sec'])} MB/s，BaoHuLu {fmt(base['mb_per_sec'])} MB/s，快 **{ratio:.2f}×**。")
        why = lib.get("why_faster", {}).get(metric.key)
        if why:
            lines.append(f"  - {why}")
        lines.append("")

    # Rankings
    lines += ["## 8 个维度的排行榜与柱图", ""]
    CHARTS_DIR.mkdir(parents=True, exist_ok=True)
    for metric in METRICS:
        rows = ranking_rows(results, metric)
        payload = sizes[f"{metric.message}_{metric.format}"]
        chart = CHARTS_DIR / f"{metric.chart_id}.svg"
        job = env.get("job", {})
        write_svg_chart(metric, rows, payload, chart,
                        f"BenchmarkDotNet {job.get('iteration_count')}×{job.get('iteration_time_ms')}ms per launch",
                        job.get("launch_count", 1))
        lines += [
            f"### {metric.label}",
            "",
            f"![{metric.label}](charts/{metric.chart_id}.svg)",
            "",
            "| 排名 | 库 | " + RESULT_HEADER[2:] + " 相对 BaoHuLu |",
            "|---:|---|" + RESULT_ALIGN[1:] + "---:|",
        ]
        for i, row in enumerate(rows, 1):
            name = f"**{row['name']}**" if row["id"] == "baohulu" else f"[{row['name']}]({row['id']}.md)"
            lines.append(f"| {i} | {name} | " + " | ".join(result_cells(row)) + f" | {ratio_text(results, row['id'], metric.key)} |")
        lines.append("")

    # Go vs C# BaoHuLu (same machine)
    go = results.get("go_baseline") or {}
    if go.get("status") == "ok":
        lines += [
            "## BaoHuLu：Go 与 C# 对比（同一台机器）",
            "",
            f"Go 数据由 `go test ./baohulu -bench . -benchmem -benchtime={go['benchtime']} -count={go['count']}` 在同一台机器上运行"
            f"（{go['go_version']}），原始输出见 [`raw/go_baohulu.txt`](raw/go_baohulu.txt)。"
            "两边的 benchmark 写法一致（复用 buffer 编码、复用 `Readonly*` + `Reset()` 解码）。",
            "",
            "| 维度 | Go MB/s | C# MB/s | C# / Go | Go B/op | C# B/op | Go allocs/op |",
            "|---|---:|---:|---:|---:|---:|---:|",
        ]
        for metric in METRICS:
            g = go["benchmarks"].get(metric.key)
            c = metric_result(results, "baohulu", metric.key)
            if not g or not c:
                continue
            lines.append(
                f"| {metric.label} | {fmt(g['mb_per_sec'])} | {fmt(c['mb_per_sec'])} | {c['mb_per_sec'] / g['mb_per_sec']:.2f}× | "
                f"{fmt_int(g['b_per_op'])} | {fmt_int(c['bytes_per_op'])} | {fmt_int(g['allocs_per_op'])} |"
            )
        lines += ["", GLOBAL_TEXT.get("go_vs_csharp", ""), ""]

    # Appendix
    lines += ["## 附录：变体 API", "", GLOBAL_TEXT["appendix_intro"], "", "| 库 | 方法 | " + RESULT_HEADER[2:], "|---|---|" + RESULT_ALIGN[1:]]
    for lib_id in LIB_ORDER:
        for method in appendix_methods(results, lib_id):
            r = metric_result(results, lib_id, method)
            lines.append(f"| {LIB_BY_ID[lib_id]['name']} | `{method}` | " + " | ".join(result_cells(r)) + " |")

    lines += ["", "## 未纳入的库", "", GLOBAL_TEXT["excluded"], "", "## 结论", "", GLOBAL_TEXT["conclusion"], ""]
    return "\n".join(lines)


def generate_reports(results: dict[str, Any]) -> None:
    REPORTS_DIR.mkdir(parents=True, exist_ok=True)
    (REPORTS_DIR / "global.md").write_text(render_global_report(results), encoding="utf-8")
    for lib in LIBRARIES:
        (REPORTS_DIR / f"{lib['id']}.md").write_text(render_library_report(lib, results), encoding="utf-8")
    print(f"reports written to {REPORTS_DIR}")


def parse_args(argv: list[str]) -> argparse.Namespace:
    p = argparse.ArgumentParser(description="Run the BaoHuLu C# benchmark suite and generate Markdown/SVG reports.")
    p.add_argument("--only", action="append", choices=LIB_ORDER, help="Only run selected library id(s); may be repeated")
    p.add_argument("--report-only", action="store_true", help="Re-render reports from reports/results.json")
    p.add_argument("--launch-count", type=int, default=3, help="BenchmarkDotNet launchCount (default 3, like go -count=3)")
    p.add_argument("--warmup-count", type=int, default=5)
    p.add_argument("--iteration-count", type=int, default=10)
    p.add_argument("--iteration-time", type=int, default=250, help="Target iteration time in ms (default 250)")
    p.add_argument("--go-baseline", action="store_true", help="Also run the Go BaoHuLu benchmarks on this machine")
    p.add_argument("--go-benchtime", default="1s")
    p.add_argument("--go-count", type=int, default=3)
    p.add_argument("--reports-dir", type=Path, default=None,
                   help="Write reports (and raw/, charts/, results.json) here instead of csharp/reports")
    return p.parse_args(argv)


def main(argv: list[str]) -> int:
    args = parse_args(argv)
    if args.reports_dir is not None:
        set_reports_dir(args.reports_dir)
    if args.report_only:
        results = json.loads(RESULTS_PATH.read_text(encoding="utf-8"))
    else:
        results = run_all(args)
    generate_reports(results)
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
