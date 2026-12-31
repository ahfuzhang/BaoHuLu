#!/usr/bin/env python3
"""Turn Go pprof profiles into one self-contained, interactive HTML flame graph.

Usage (from test/benchmark):

    python3 scripts/pprof_flamegraph.py \
        --bin  profiles/<dir>/baohulu.test \
        --cpu  profiles/<dir>/cpu.pprof \
        --mem  profiles/<dir>/mem.pprof \
        --bench-txt profiles/<dir>/bench.txt \
        --title "BaoHuLu (golang) AllTypes JSON decode" \
        --out  profiles/<dir>/flamegraph.html

The profiles are read with `go tool pprof -raw` (exact sample values, inlined
frames, file:line), so only the Go toolchain and the Python standard library are
needed. The HTML has no external dependencies: click a frame to zoom, search with
a regular expression, switch between flame (root at the bottom) and icicle
(root at the top), and read the flat/cum tables, the self time by category, the
hottest source lines of the project code and `go tool pprof -list` output for the
hottest project functions.
"""

from __future__ import annotations

import argparse
import datetime as dt
import html
import json
import os
import re
import subprocess
import sys
from collections import defaultdict

LOC_RE = re.compile(r"^\s*(\d+): 0x[0-9a-f]+(?: M=\d+)? (\S+) (\S+?):(\d+)(?::\d+)? s=\d+\s*$")
LOC_CONT_RE = re.compile(r"^\s+(\S+) (\S+?):(\d+)(?::\d+)? s=\d+\s*$")
LOC_NOSYM_RE = re.compile(r"^\s*(\d+): (0x[0-9a-f]+)")
SAMPLE_RE = re.compile(r"^\s*((?:\d+\s+)+)\d+:\s*([\d ]*)$")

PROJECT_MARK = "/BaoHuLu/"


def run(cmd: list[str]) -> str:
    return subprocess.run(cmd, check=True, capture_output=True, text=True).stdout


def parse_raw(text: str, sample_index: str):
    """Parse `go tool pprof -raw` output.

    Returns (samples, meta) where samples is a list of (value, frames) and frames is
    a list of (function, file, line) ordered from the root to the leaf.
    """
    lines = text.splitlines()
    meta = {}
    i = 0
    header = None
    while i < len(lines):
        ln = lines[i]
        if ln.startswith("Samples:"):
            header = lines[i + 1].split()
            i += 2
            break
        if ":" in ln:
            k, v = ln.split(":", 1)
            meta[k.strip()] = v.strip()
        i += 1
    if header is None:
        raise SystemExit("unexpected pprof -raw output: no Samples section")
    cols = [h.split("[")[0] for h in header]
    col = [c.split("/")[0] for c in cols].index(sample_index)
    unit = cols[col].split("/")[1]

    raw_samples = []
    while i < len(lines) and not lines[i].startswith("Locations"):
        ln = lines[i]
        i += 1
        if ":" not in ln:
            continue
        left, right = ln.split(":", 1)
        nums = left.split()
        if not nums or not all(n.isdigit() for n in nums):
            continue  # label lines such as "bytes:[32768]"
        v = int(nums[col])
        if v == 0:
            continue
        raw_samples.append((v, [int(x) for x in right.split()]))

    i += 1
    locs: dict[int, list[tuple[str, str, int]]] = {}
    cur = None
    while i < len(lines) and not lines[i].startswith("Mappings"):
        ln = lines[i]
        i += 1
        m = LOC_RE.match(ln)
        if m:
            cur = int(m.group(1))
            locs[cur] = [(m.group(2), m.group(3), int(m.group(4)))]
            continue
        m = LOC_CONT_RE.match(ln)
        if m and cur is not None:
            locs[cur].append((m.group(1), m.group(2), int(m.group(3))))
            continue
        m = LOC_NOSYM_RE.match(ln)
        if m:
            cur = int(m.group(1))
            locs[cur] = [(m.group(2), "?", 0)]

    samples = []
    for v, ids in raw_samples:
        frames = []
        for lid in ids:  # leaf first; within a location the innermost inlined frame first
            frames.extend(locs.get(lid, [("?", "?", 0)]))
        frames.reverse()
        samples.append((v, frames))
    return samples, meta, unit


GC_ROOTS = ("runtime.gcBgMarkWorker", "runtime.gcDrain", "runtime.bgsweep", "runtime.bgscavenge",
            "runtime.gcAssistAlloc", "runtime.markroot", "runtime.gcStart", "runtime.forEachP")

CATEGORIES = [
    "jsonscan",
    "生成代码 gen/baohulu",
    "Go map（runtime）",
    "内存分配（mallocgc/memclr）",
    "GC（标记/清扫/辅助）",
    "strconv",
    "encoding/base64",
    "其它 runtime",
    "其它",
]


def categorize(frames) -> int:
    names = [f[0] for f in frames]
    if any(n.startswith(GC_ROOTS) for n in names):
        return 4
    leaf = names[-1]
    if "/jsonscan." in leaf:
        return 0
    if "/gen/baohulu." in leaf:
        return 1
    if leaf.startswith(("internal/runtime/maps.", "runtime.map")) or "memhash" in leaf.lower():
        return 2
    if leaf.startswith(("runtime.mallocgc", "runtime.memclr", "runtime.nextFreeFast", "runtime.(*mcache)",
                        "runtime.(*mcentral)", "runtime.(*mheap)", "runtime.growslice", "runtime.makeslice",
                        "runtime.newobject", "runtime.rawstring", "runtime.slicebytetostring",
                        "runtime.heapSetType", "runtime.(*mspan)", "runtime.makemap", "runtime.memmove")):
        return 3
    if leaf.startswith(("runtime.scan", "runtime.greyobject", "runtime.findObject", "runtime.typePointers",
                        "runtime.(*gcWork)", "runtime.gc", "runtime.wbBuf", "runtime.bulkBarrier",
                        "runtime.tryDeferToSpanScan", "runtime.spanOf")):
        return 4
    if leaf.startswith(("strconv.", "internal/strconv.")):
        return 5
    if leaf.startswith("encoding/base64."):
        return 6
    if leaf.startswith(("runtime.", "internal/runtime/")):
        return 7
    return 8


def color_cat(name: str) -> int:
    """Colour group of a single frame (for the flame graph)."""
    if "/jsonscan." in name:
        return 0
    if "/gen/baohulu." in name:
        return 1
    if name.startswith(("internal/runtime/maps.", "runtime.map")) or "memhash" in name.lower():
        return 2
    if name.startswith(("runtime.mallocgc", "runtime.memclr", "runtime.nextFreeFast", "runtime.growslice",
                        "runtime.makeslice", "runtime.newobject", "runtime.(*mcache)", "runtime.(*mcentral)",
                        "runtime.(*mheap)", "runtime.heapSetType", "runtime.makemap", "runtime.memmove")):
        return 3
    if name.startswith(("runtime.gc", "runtime.scan", "runtime.greyobject", "runtime.findObject",
                        "runtime.typePointers", "runtime.(*gcWork)", "runtime.markroot", "runtime.bgsweep",
                        "runtime.tryDeferToSpanScan", "runtime.wbBuf", "runtime.bulkBarrier")):
        return 4
    if name.startswith(("strconv.", "internal/strconv.")):
        return 5
    if name.startswith("encoding/base64."):
        return 6
    if name.startswith(("runtime.", "internal/runtime/")):
        return 7
    return 8


SHAPE_RE = re.compile(r"go\.shape\.([0-9a-f]{16,})")


def short_name(name: str) -> str:
    n = name
    for p in ("github.com/ahfuzhang/BaoHuLu/dependencies/golang/", "github.com/ahfuzhang/BaoHuLu/test/benchmark/",
              "github.com/ahfuzhang/BaoHuLu/"):
        n = n.replace(p, "")
    return SHAPE_RE.sub(lambda m: "go.shape." + m.group(1)[:6], n)


def build(samples):
    names: list[str] = []
    name_idx: dict[str, int] = {}

    def nid(n: str) -> int:
        if n not in name_idx:
            name_idx[n] = len(names)
            names.append(n)
        return name_idx[n]

    root = {"n": nid("all"), "v": 0, "c": {}}
    flat = defaultdict(int)
    cum = defaultdict(int)
    cats = [0] * len(CATEGORIES)
    line_flat = defaultdict(int)
    line_cum = defaultdict(int)
    total = 0
    for v, frames in samples:
        total += v
        node = root
        node["v"] += v
        for fn, _, _ in frames:
            k = nid(fn)
            ch = node["c"].get(k)
            if ch is None:
                ch = node["c"][k] = {"n": k, "v": 0, "c": {}}
            ch["v"] += v
            node = ch
        if frames:
            flat[frames[-1][0]] += v
            fl = frames[-1]
            line_flat[(fl[0], fl[1], fl[2])] += v
        for fn in {f[0] for f in frames}:
            cum[fn] += v
        for key in {(f[0], f[1], f[2]) for f in frames}:
            line_cum[key] += v
        cats[categorize(frames)] += v

    def enc(node, min_v):
        kids = sorted(node["c"].values(), key=lambda c: -c["v"])
        out_kids = [enc(c, min_v) for c in kids if c["v"] >= min_v]
        return [node["n"], node["v"], out_kids] if out_kids else [node["n"], node["v"]]

    tree = enc(root, max(1, total // 200000))
    return {"names": names, "tree": tree, "total": total, "flat": flat, "cum": cum, "cats": cats,
            "line_flat": line_flat, "line_cum": line_cum}


def fmt_value(v: float, unit: str) -> str:
    if unit == "nanoseconds":
        for div, u in ((1e9, "s"), (1e6, "ms"), (1e3, "µs")):
            if v >= div:
                return f"{v / div:,.2f} {u}"
        return f"{v:,.0f} ns"
    if unit == "bytes":
        for div, u in ((1 << 30, "GiB"), (1 << 20, "MiB"), (1 << 10, "KiB")):
            if v >= div:
                return f"{v / div:,.2f} {u}"
        return f"{v:,.0f} B"
    return f"{v:,.0f}"


_src_cache: dict[str, list[str]] = {}


def src_line(path: str, line: int) -> str:
    if path not in _src_cache:
        try:
            with open(path, encoding="utf-8", errors="replace") as f:
                _src_cache[path] = f.read().splitlines()
        except OSError:
            _src_cache[path] = []
    src = _src_cache[path]
    return src[line - 1].strip() if 0 < line <= len(src) else ""


def rel_path(path: str) -> str:
    i = path.find(PROJECT_MARK)
    return path[i + len(PROJECT_MARK):] if i >= 0 else path


def tables_html(b, unit: str, top: int = 40) -> str:
    total = b["total"] or 1
    pct = lambda v: f"{100.0 * v / total:.2f}%"
    out = []

    out.append("<h3>按类别汇总的 self 时间</h3><p class=note>按每个样本的叶子帧分类；调用栈中含 "
               "<code>gcBgMarkWorker</code>/<code>gcDrain</code>/<code>gcAssistAlloc</code> 等的样本都算 GC。"
               "</p><table><tr><th>类别</th><th>值</th><th>占比</th><th></th></tr>")
    for i in sorted(range(len(CATEGORIES)), key=lambda i: -b["cats"][i]):
        v = b["cats"][i]
        if not v:
            continue
        out.append(f"<tr><td><span class='sw c{i}'></span>{html.escape(CATEGORIES[i])}</td>"
                   f"<td class=r>{fmt_value(v, unit)}</td><td class=r>{pct(v)}</td>"
                   f"<td><div class=bar style='width:{300 * v / total:.1f}px'></div></td></tr>")
    out.append("</table>")

    def fn_table(title, d, other, other_label):
        rows = sorted(d.items(), key=lambda kv: -kv[1])[:top]
        s = [f"<div class=half><h3>{title}</h3><table><tr><th>#</th><th>函数</th><th>{title.split()[0]}</th>"
             f"<th>%</th><th>{other_label}</th></tr>"]
        for k, (fn, v) in enumerate(rows, 1):
            s.append(f"<tr><td class=r>{k}</td><td class=fn data-fn='{html.escape(fn, quote=True)}' "
                     f"title='{html.escape(fn, quote=True)}'><span class='sw c{color_cat(fn)}'></span>"
                     f"{html.escape(short_name(fn))}</td>"
                     f"<td class=r>{fmt_value(v, unit)}</td><td class=r>{pct(v)}</td>"
                     f"<td class=r>{pct(other.get(fn, 0))}</td></tr>")
        s.append("</table></div>")
        return "".join(s)

    out.append("<div class=two>")
    out.append(fn_table("flat（self）Top", b["flat"], b["cum"], "cum%"))
    out.append(fn_table("cum（含子调用）Top", b["cum"], b["flat"], "flat%"))
    out.append("</div>")

    lf = {k: v for k, v in b["line_flat"].items() if PROJECT_MARK in k[1] and "/pkg/mod/" not in k[1]}
    rows = sorted(lf.items(), key=lambda kv: -kv[1])[:top]
    if rows:
        out.append("<h3>项目代码热点行（按 flat）</h3><p class=note>只统计 BaoHuLu 仓库内的源码行（叶子帧，"
                   "内联展开后的行号）。点击函数名可在火焰图里搜索。</p>"
                   "<table><tr><th>#</th><th>位置</th><th>flat</th><th>flat%</th><th>cum%</th><th>函数</th>"
                   "<th>源码</th></tr>")
        for k, ((fn, path, line), v) in enumerate(rows, 1):
            c = b["line_cum"].get((fn, path, line), 0)
            out.append(f"<tr><td class=r>{k}</td><td class=mono>{html.escape(rel_path(path))}:{line}</td>"
                       f"<td class=r>{fmt_value(v, unit)}</td><td class=r>{pct(v)}</td><td class=r>{pct(c)}</td>"
                       f"<td class=fn data-fn='{html.escape(fn, quote=True)}'>{html.escape(short_name(fn))}</td>"
                       f"<td class=src>{html.escape(src_line(path, line))}</td></tr>")
        out.append("</table>")
    return "".join(out)


def pprof_list(go: str, binary: str, profile: str, fns: list[str], sample_index: str | None) -> str:
    parts = []
    for fn in fns:
        cmd = [go, "tool", "pprof", "-list", "^" + re.escape(fn) + "$"]
        if sample_index:
            cmd.append(f"-sample_index={sample_index}")
        cmd += [binary, profile]
        try:
            txt = run(cmd)
        except subprocess.CalledProcessError as e:
            txt = e.stdout + e.stderr
        body = "\n".join(l for l in txt.splitlines()
                         if not l.startswith(("Total:", "File:", "Build ID:", "Type:", "Time:", "Duration:")))
        parts.append(f"<details><summary>{html.escape(short_name(fn))}</summary><pre>{html.escape(body)}</pre>"
                     f"</details>")
    return "".join(parts)


def main() -> None:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--bin", required=True, help="test binary that produced the profiles (for symbols)")
    ap.add_argument("--cpu", help="CPU profile")
    ap.add_argument("--mem", help="memory profile (alloc_space / alloc_objects views)")
    ap.add_argument("--bench-txt", help="benchmark output to show in the header")
    ap.add_argument("--title", default="pprof flame graph")
    ap.add_argument("--note", action="append", default=[], help="extra header line (repeatable)")
    ap.add_argument("--list-top", type=int, default=12, help="pprof -list for this many hottest project functions")
    ap.add_argument("--out", required=True)
    args = ap.parse_args()
    go = os.environ.get("GO", "go")

    views = []
    if args.cpu:
        views.append(("CPU", args.cpu, "cpu", None))
    if args.mem:
        views.append(("分配字节 alloc_space", args.mem, "alloc_space", "alloc_space"))
        views.append(("分配次数 alloc_objects", args.mem, "alloc_objects", "alloc_objects"))
    if not views:
        raise SystemExit("need --cpu and/or --mem")

    profiles = []
    sections = []
    meta_cpu = {}
    for vi, (label, path, idx, si) in enumerate(views):
        raw = run([go, "tool", "pprof", "-raw"] + ([f"-sample_index={si}"] if si else []) + [args.bin, path])
        samples, meta, unit = parse_raw(raw, idx)
        if idx == "cpu":
            meta_cpu = meta
        b = build(samples)
        names = b["names"]
        profiles.append({
            "label": label, "unit": unit, "total": b["total"], "tree": b["tree"],
            "names": names, "short": [short_name(n) for n in names], "cat": [color_cat(n) for n in names],
        })
        sec = tables_html(b, unit)
        proj = [fn for fn, _ in sorted(b["flat"].items(), key=lambda kv: -kv[1])
                if "/jsonscan." in fn or "/gen/baohulu." in fn][: args.list_top]
        if proj and idx in ("cpu", "alloc_space"):
            sec += (f"<h3>热点项目函数的逐行剖析（<code>go tool pprof -list</code>，前 {len(proj)} 个，按 flat）</h3>"
                    + pprof_list(go, args.bin, path, proj, si))
        sections.append(f"<section class=tabsec id=sec{vi}>{sec}</section>")

    head = []
    if args.bench_txt and os.path.exists(args.bench_txt):
        with open(args.bench_txt) as f:
            head.append(f"<pre class=bench>{html.escape(f.read().strip())}</pre>")
    try:
        commit = run(["git", "rev-parse", "--short", "HEAD"]).strip()
        dirty = run(["git", "status", "--porcelain", "--untracked-files=no"]).strip()
        commit += "（工作区有改动）" if dirty else ""
    except Exception:
        commit = "?"
    goversion = run([go, "version"]).strip()
    info = [("commit", commit), ("Go", goversion), ("生成时间", dt.datetime.now().astimezone().isoformat(timespec="seconds"))]
    if meta_cpu:
        info.append(("CPU profile", f"采样周期 {int(meta_cpu.get('Period', 0)) / 1e6:g} ms，持续 {meta_cpu.get('Duration', '?')} s"))
    info += [(f"说明 {i + 1}", n) for i, n in enumerate(args.note)]
    head.append("<table class=info>" + "".join(f"<tr><th>{html.escape(k)}</th><td>{html.escape(v)}</td></tr>"
                                                for k, v in info) + "</table>")

    tabs = "".join(f"<button class=tab data-i={i}>{html.escape(p['label'])}</button>" for i, p in enumerate(profiles))
    legend = "".join(f"<span><span class='sw c{i}'></span>{html.escape(c)}</span>" for i, c in enumerate(CATEGORIES))
    page = (TEMPLATE.replace("%%TITLE%%", html.escape(args.title))
            .replace("%%HEAD%%", "".join(head))
            .replace("%%TABS%%", tabs)
            .replace("%%LEGEND%%", legend)
            .replace("%%SECTIONS%%", "".join(sections))
            .replace("%%DATA%%", json.dumps({"profiles": profiles}, ensure_ascii=False, separators=(",", ":"))
                     .replace("</", "<\\/")))
    os.makedirs(os.path.dirname(os.path.abspath(args.out)), exist_ok=True)
    with open(args.out, "w", encoding="utf-8") as f:
        f.write(page)
    print(f"wrote {args.out} ({len(page) / 1024:.0f} KiB)", file=sys.stderr)


TEMPLATE = r"""<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>%%TITLE%%</title>
<style>
:root{--bg:#fff;--fg:#1d1d1f;--muted:#6b6b70;--line:#e4e4e8;--hl:#e040fb}
*{box-sizing:border-box}
body{margin:0;font:13px/1.45 -apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Noto Sans CJK SC",sans-serif;color:var(--fg);background:var(--bg)}
header,main{padding:12px 20px}
h1{font-size:18px;margin:0 0 8px}
h3{font-size:14px;margin:22px 0 6px}
code,.mono,pre{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:12px}
pre{background:#f6f6f8;border:1px solid var(--line);padding:8px;overflow:auto;margin:6px 0}
pre.bench{white-space:pre}
table{border-collapse:collapse}
td,th{border-bottom:1px solid var(--line);padding:3px 8px;text-align:left;vertical-align:top}
th{font-weight:600;background:#fafafb}
td.r{text-align:right;font-variant-numeric:tabular-nums;white-space:nowrap}
td.fn{cursor:pointer;font-family:ui-monospace,Menlo,Consolas,monospace;font-size:12px;word-break:break-all}
td.fn:hover{text-decoration:underline}
td.src{font-family:ui-monospace,Menlo,Consolas,monospace;font-size:12px;color:#333;white-space:pre;max-width:640px;overflow:hidden;text-overflow:ellipsis}
table.info th{width:110px}
.note{color:var(--muted);margin:2px 0 6px}
.two{display:flex;gap:24px;flex-wrap:wrap}.half{flex:1 1 560px;min-width:0}.half table{width:100%}
.bar{height:10px;background:#d9822b;border-radius:2px}
.toolbar{position:sticky;top:0;z-index:5;background:var(--bg);padding:8px 20px;border-bottom:1px solid var(--line);display:flex;gap:8px;align-items:center;flex-wrap:wrap}
button{font:inherit;padding:3px 10px;border:1px solid #c9c9cf;background:#fff;border-radius:5px;cursor:pointer}
button.on{background:#1d1d1f;color:#fff;border-color:#1d1d1f}
input[type=search]{font:inherit;padding:3px 8px;width:320px;border:1px solid #c9c9cf;border-radius:5px}
#status{color:var(--muted)}
#crumbs{padding:0 20px;min-height:20px;color:var(--muted)}
#crumbs a{color:#2463d1;cursor:pointer}
#legend{padding:4px 20px;display:flex;gap:14px;flex-wrap:wrap;color:var(--muted)}
.sw{display:inline-block;width:10px;height:10px;border-radius:2px;margin-right:5px;vertical-align:-1px}
#fg{position:relative;margin:6px 20px 0;overflow:hidden;border:1px solid var(--line);border-radius:4px}
.f{position:absolute;height:17px;font:11px/17px ui-monospace,Menlo,Consolas,monospace;padding:0 3px;overflow:hidden;white-space:nowrap;text-overflow:ellipsis;color:#1d1d1f;border-right:1px solid rgba(255,255,255,.7);cursor:pointer}
.f:hover{filter:brightness(.88)}
.f.anc{opacity:.45}
.f.m{background:var(--hl)!important;color:#fff}
.c0{background:#f0a04b}.c1{background:#f2d35b}.c2{background:#6fa8dc}.c3{background:#e06666}
.c4{background:#b4a7d6}.c5{background:#93c47d}.c6{background:#76c5c0}.c7{background:#cfcfd4}.c8{background:#e6e6e9}
#tip{position:fixed;pointer-events:none;z-index:10;background:#1d1d1f;color:#fff;padding:6px 9px;border-radius:5px;font-size:12px;max-width:720px;display:none;word-break:break-all}
#tip b{color:#ffd479}
details{margin:4px 0}summary{cursor:pointer;font-family:ui-monospace,Menlo,Consolas,monospace;font-size:12px}
details pre{max-height:640px}
</style></head><body>
<header><h1>%%TITLE%%</h1>%%HEAD%%</header>
<div class=toolbar>%%TABS%%
<span style="width:12px"></span>
<input id=q type=search placeholder="搜索函数（正则），例如 jsonscan|mapassign">
<button id=reset>重置缩放</button>
<button id=dir>方向：火焰（根在下）</button>
<button id=names class=on>短名称</button>
<span id=status></span></div>
<div id=legend>%%LEGEND%%</div>
<div id=crumbs></div>
<div id=fg></div>
<main>%%SECTIONS%%</main>
<div id=tip></div>
<script>
const DATA=%%DATA%%;
const ROWH=18;
let P,root,zoom,flame=true,shortNames=true,re=null,cur=0;
const fg=document.getElementById('fg'),tip=document.getElementById('tip');
function fmt(v,u){
  if(u==='nanoseconds'){for(const[d,s]of[[1e9,'s'],[1e6,'ms'],[1e3,'µs']])if(v>=d)return(v/d).toFixed(2)+' '+s;return v+' ns'}
  if(u==='bytes'){for(const[d,s]of[[2**30,'GiB'],[2**20,'MiB'],[2**10,'KiB']])if(v>=d)return(v/d).toFixed(2)+' '+s;return v+' B'}
  return v.toLocaleString()}
function load(i){
  cur=i;P=DATA.profiles[i];
  const nodes=[];
  function mk(a,parent,depth){const n={n:a[0],v:a[1],p:parent,d:depth,c:[],i:nodes.length};nodes.push(n);
    if(a[2])for(const k of a[2])n.c.push(mk(k,n,depth+1));n.s=n.v-n.c.reduce((x,k)=>x+k.v,0);return n}
  root=mk(P.tree,null,0);P.nodes=nodes;zoom=root;
  document.querySelectorAll('.tab').forEach(b=>b.classList.toggle('on',+b.dataset.i===i));
  document.querySelectorAll('.tabsec').forEach(s=>s.style.display=s.id==='sec'+i?'':'none');
  render()}
function nm(n){return shortNames?P.short[n.n]:P.names[n.n]}
function maxDepth(n){let m=n.d;for(const c of n.c)m=Math.max(m,maxDepth(c));return m}
function render(){
  const W=fg.clientWidth,md=maxDepth(zoom),H=(md+1)*ROWH;
  fg.style.height=H+'px';
  const out=[],y=d=>flame?H-(d+1)*ROWH:d*ROWH;
  for(let a=zoom.p;a;a=a.p)out.push(box(a,0,W,y(a.d),' anc'));
  const sc=W/zoom.v;
  (function walk(n,x){const w=n.v*sc;if(w<0.6)return;out.push(box(n,x,w,y(n.d),''));
    let cx=x;for(const c of n.c){walk(c,cx);cx+=c.v*sc}})(zoom,0);
  fg.innerHTML=out.join('');
  crumbs();search(false)}
function box(n,x,w,y,cls){
  const lab=w>28?esc(nm(n)):'';
  return `<div class="f c${P.cat[n.n]}${cls}" data-i="${n.i}" style="left:${x.toFixed(2)}px;width:${Math.max(w,1).toFixed(2)}px;top:${y}px">${lab}</div>`}
function esc(s){return s.replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]))}
function crumbs(){
  const el=document.getElementById('crumbs');const ch=[];for(let a=zoom;a;a=a.p)ch.unshift(a);
  el.innerHTML=ch.length<2?'点击任意帧放大；在祖先帧上点击可返回。':ch.map(a=>`<a data-i="${a.i}">${esc(P.short[a.n])}</a>`).join(' › ')}
document.getElementById('crumbs').addEventListener('click',e=>{const i=e.target.dataset.i;if(i!==undefined){zoom=P.nodes[+i];render()}});
fg.addEventListener('click',e=>{const t=e.target.closest('.f');if(!t)return;zoom=P.nodes[+t.dataset.i];render()});
fg.addEventListener('mousemove',e=>{const t=e.target.closest('.f');if(!t){tip.style.display='none';return}
  const n=P.nodes[+t.dataset.i];
  tip.innerHTML=`<b>${esc(P.names[n.n])}</b><br>总计 ${fmt(n.v,P.unit)}（占全部 ${(100*n.v/root.v).toFixed(2)}%，占当前缩放 ${(100*n.v/zoom.v).toFixed(2)}%）<br>self ${fmt(n.s,P.unit)}（${(100*n.s/root.v).toFixed(2)}%）`;
  tip.style.display='block';
  const x=Math.min(e.clientX+14,innerWidth-tip.offsetWidth-8),y=e.clientY+16+tip.offsetHeight>innerHeight?e.clientY-tip.offsetHeight-10:e.clientY+16;
  tip.style.left=x+'px';tip.style.top=y+'px'});
fg.addEventListener('mouseleave',()=>tip.style.display='none');
function search(fromInput){
  const q=document.getElementById('q').value.trim();
  try{re=q?new RegExp(q):null}catch(_){re=null}
  const st=document.getElementById('status');
  if(!re){st.textContent=`总计 ${fmt(root.v,P.unit)}；当前缩放 ${fmt(zoom.v,P.unit)}（${(100*zoom.v/root.v).toFixed(2)}%）`;return}
  let tot=0;(function walk(n,inm){const m=re.test(P.names[n.n]);if(m&&!inm)tot+=n.v;for(const c of n.c)walk(c,inm||m)})(zoom,false);
  fg.querySelectorAll('.f').forEach(d=>d.classList.toggle('m',re.test(P.names[P.nodes[+d.dataset.i].n])));
  st.textContent=`匹配 ${fmt(tot,P.unit)}：占当前缩放 ${(100*tot/zoom.v).toFixed(2)}%，占全部 ${(100*tot/root.v).toFixed(2)}%（递归只计最外层）`}
document.getElementById('q').addEventListener('input',()=>search(true));
document.getElementById('reset').onclick=()=>{zoom=root;render()};
document.getElementById('dir').onclick=e=>{flame=!flame;e.target.textContent=flame?'方向：火焰（根在下）':'方向：冰柱（根在上）';render()};
document.getElementById('names').onclick=e=>{shortNames=!shortNames;e.target.classList.toggle('on',shortNames);render()};
document.querySelectorAll('.tab').forEach(b=>b.onclick=()=>load(+b.dataset.i));
document.querySelectorAll('td.fn').forEach(td=>td.onclick=()=>{const q=document.getElementById('q');
  q.value='^'+td.dataset.fn.replace(/[.*+?^${}()|[\]\\]/g,'\\$&')+'$';search(true);window.scrollTo({top:0,behavior:'smooth'})});
let rt;addEventListener('resize',()=>{clearTimeout(rt);rt=setTimeout(render,100)});
load(0);
</script></body></html>
"""

if __name__ == "__main__":
    main()
