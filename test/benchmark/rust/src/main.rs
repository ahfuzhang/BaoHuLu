//! Rust benchmarks for the BaoHuLu serialization suite.
//!
//! Libraries under test:
//! * JSON: sonic-rs, simd-json (both via serde, same model in `json_model.rs`)
//! * Protobuf: prost, quick-protobuf (code generated from `../proto/bench.proto`)
//!
//! Every library is checked for correctness against the canonical data before
//! any timing starts. Results are printed as one JSON line per sample:
//!
//! ```text
//! {"library":"sonic_rs","benchmark":"AllTypes_JSONEncode","sample":0,"bytes":128234,
//!  "iterations":12345,"ns_per_op":81234.5,"b_per_op":0,"allocs_per_op":0,"checksum":...}
//! ```
//!
//! Timing follows the Go/C++ runners: a ramp (doubling N, which doubles as
//! warm-up) estimates ns/op, then `--samples` timed batches of the iteration
//! count that fills `--duration-ms` are run. B/op and allocs/op come from a
//! separate, non-timed pass through a counting global allocator, so the
//! counters never slow down the timed loops.

mod benchdata;
mod json_model;

#[allow(
    clippy::all,
    dead_code,
    non_camel_case_types,
    non_snake_case,
    unused_imports,
    unused_parens,
    unused_variables
)]
mod pb {
    pub mod prost_gen {
        include!(concat!(env!("OUT_DIR"), "/prost/benchmark.rs"));
    }
    // pb-rs refers to enums by proto package path (`benchmark::Status`)
    // relative to `use super::*`, so each variant lives in a `benchmark` module.
    pub mod qpb_owned {
        pub mod benchmark {
            include!(concat!(env!("OUT_DIR"), "/qpb_owned/bench.rs"));
        }
        pub use self::benchmark::*;
    }
    pub mod qpb_cow {
        pub mod benchmark {
            include!(concat!(env!("OUT_DIR"), "/qpb_cow/bench.rs"));
        }
        pub use self::benchmark::*;
    }
    pub mod qpb_hashbrown {
        pub mod benchmark {
            include!(concat!(env!("OUT_DIR"), "/qpb_hashbrown/bench.rs"));
        }
        pub use self::benchmark::*;
    }
}

use std::alloc::{GlobalAlloc, Layout, System};
use std::hint::black_box;
use std::path::PathBuf;
use std::sync::atomic::{AtomicBool, AtomicU64, Ordering};
use std::time::{Duration, Instant};

use prost::Message as _;
use quick_protobuf::{BytesReader, BytesWriter, MessageRead, MessageWrite, Writer};

// ---------------------------------------------------------------------------
// Counting allocator (wraps the default System allocator)
// ---------------------------------------------------------------------------

struct CountingAlloc;

static COUNTING: AtomicBool = AtomicBool::new(false);
static ALLOCS: AtomicU64 = AtomicU64::new(0);
static ALLOC_BYTES: AtomicU64 = AtomicU64::new(0);

#[inline(always)]
fn record(size: usize) {
    if COUNTING.load(Ordering::Relaxed) {
        ALLOCS.fetch_add(1, Ordering::Relaxed);
        ALLOC_BYTES.fetch_add(size as u64, Ordering::Relaxed);
    }
}

unsafe impl GlobalAlloc for CountingAlloc {
    unsafe fn alloc(&self, layout: Layout) -> *mut u8 {
        record(layout.size());
        System.alloc(layout)
    }
    unsafe fn alloc_zeroed(&self, layout: Layout) -> *mut u8 {
        record(layout.size());
        System.alloc_zeroed(layout)
    }
    // A growth/shrink is counted as one allocation of `new_size` bytes, like a
    // Go `append` that has to allocate a bigger backing array.
    unsafe fn realloc(&self, ptr: *mut u8, layout: Layout, new_size: usize) -> *mut u8 {
        record(new_size);
        System.realloc(ptr, layout, new_size)
    }
    unsafe fn dealloc(&self, ptr: *mut u8, layout: Layout) {
        System.dealloc(ptr, layout)
    }
}

#[global_allocator]
static GLOBAL: CountingAlloc = CountingAlloc;

// ---------------------------------------------------------------------------
// Options
// ---------------------------------------------------------------------------

struct Options {
    samples: usize,
    duration_ms: u64,
    data_dir: PathBuf,
    libs: Option<Vec<String>>,
    filter: Option<String>,
    verify_only: bool,
}

fn usage() -> ! {
    eprintln!(
        "usage: baohulu-rust-bench --data-dir DIR [--samples N] [--duration-ms MS] \
         [--libs sonic_rs,simd_json,prost,quick_protobuf] [--filter SUBSTR] [--verify-only]"
    );
    std::process::exit(2);
}

fn parse_options() -> Options {
    let mut options = Options {
        samples: 3,
        duration_ms: 1000,
        data_dir: PathBuf::new(),
        libs: None,
        filter: None,
        verify_only: false,
    };
    let mut args = std::env::args().skip(1);
    while let Some(arg) = args.next() {
        let mut value = |name: &str| args.next().unwrap_or_else(|| {
            eprintln!("missing value for {name}");
            usage()
        });
        match arg.as_str() {
            "--samples" => options.samples = value("--samples").parse().unwrap_or_else(|_| usage()),
            "--duration-ms" => {
                options.duration_ms = value("--duration-ms").parse().unwrap_or_else(|_| usage())
            }
            "--data-dir" => options.data_dir = PathBuf::from(value("--data-dir")),
            "--libs" => {
                options.libs = Some(value("--libs").split(',').map(|s| s.trim().to_string()).collect())
            }
            "--filter" => options.filter = Some(value("--filter")),
            "--verify-only" => options.verify_only = true,
            "-h" | "--help" => usage(),
            other => {
                eprintln!("unknown argument {other}");
                usage()
            }
        }
    }
    if options.samples == 0 || options.duration_ms == 0 || options.data_dir.as_os_str().is_empty() {
        usage();
    }
    options
}

// ---------------------------------------------------------------------------
// Measurement
// ---------------------------------------------------------------------------

struct Measured {
    iterations: u64,
    samples_ns: Vec<f64>,
    b_per_op: u64,
    allocs_per_op: u64,
    checksum: u64,
}

fn measure<F: FnMut() -> u64>(mut f: F, samples: usize, duration_ms: u64) -> Measured {
    let mut checksum = 0u64;
    for _ in 0..10 {
        checksum = checksum.wrapping_add(f());
    }

    // Ramp N until one batch takes >= 1/10 of the target duration (min 20 ms).
    let target = Duration::from_millis(duration_ms);
    let ramp_target = (target / 10).max(Duration::from_millis(20));
    let mut n: u64 = 1;
    let ns_per_op_estimate = loop {
        let start = Instant::now();
        for _ in 0..n {
            checksum = checksum.wrapping_add(f());
        }
        let elapsed = start.elapsed();
        if elapsed >= ramp_target || n >= 1 << 40 {
            break elapsed.as_nanos() as f64 / n as f64;
        }
        let elapsed_ns = elapsed.as_nanos().max(1) as f64;
        let predicted = (n as f64 * ramp_target.as_nanos() as f64 / elapsed_ns * 1.2) as u64;
        n = predicted.clamp(n * 2, n * 100);
    };
    let iterations = ((target.as_nanos() as f64 / ns_per_op_estimate) as u64).max(1);

    let mut samples_ns = Vec::with_capacity(samples);
    for _ in 0..samples {
        let start = Instant::now();
        for _ in 0..iterations {
            checksum = checksum.wrapping_add(f());
        }
        let elapsed = start.elapsed();
        samples_ns.push(elapsed.as_nanos() as f64 / iterations as f64);
    }

    // Allocation pass (not timed).
    let alloc_iterations = iterations.clamp(1, 1000);
    ALLOCS.store(0, Ordering::Relaxed);
    ALLOC_BYTES.store(0, Ordering::Relaxed);
    COUNTING.store(true, Ordering::SeqCst);
    for _ in 0..alloc_iterations {
        checksum = checksum.wrapping_add(f());
    }
    COUNTING.store(false, Ordering::SeqCst);
    // Same truncating division as Go's testing.BenchmarkResult.
    let allocs_per_op = ALLOCS.load(Ordering::Relaxed) / alloc_iterations;
    let b_per_op = ALLOC_BYTES.load(Ordering::Relaxed) / alloc_iterations;

    Measured { iterations, samples_ns, b_per_op, allocs_per_op, checksum }
}

struct Runner<'a> {
    options: &'a Options,
}

impl Runner<'_> {
    fn lib_enabled(&self, lib: &str) -> bool {
        self.options.libs.as_ref().map_or(true, |libs| libs.iter().any(|l| l == lib))
    }

    /// Runs one benchmark; returns false if it was filtered out. Encode
    /// benchmarks use the return value to validate the bytes left in the
    /// buffer by the timed loop itself.
    fn run<F: FnMut() -> u64>(&self, lib: &str, benchmark: &str, bytes: usize, f: F) -> bool {
        if !self.lib_enabled(lib) {
            return false;
        }
        if let Some(filter) = &self.options.filter {
            if !benchmark.contains(filter.as_str()) {
                return false;
            }
        }
        let m = measure(f, self.options.samples, self.options.duration_ms);
        for (index, ns_per_op) in m.samples_ns.iter().enumerate() {
            println!(
                "{{\"library\":\"{lib}\",\"benchmark\":\"{benchmark}\",\"sample\":{index},\"bytes\":{bytes},\
                 \"iterations\":{},\"ns_per_op\":{ns_per_op:.3},\"mb_per_sec\":{:.3},\"b_per_op\":{},\
                 \"allocs_per_op\":{},\"checksum\":{}}}",
                m.iterations,
                bytes as f64 * 1e9 / ns_per_op / 1e6,
                m.b_per_op,
                m.allocs_per_op,
                m.checksum,
            );
        }
        true
    }
}

// ---------------------------------------------------------------------------
// Checksums (keep results observable so nothing is optimized away)
// ---------------------------------------------------------------------------

fn json_all_checksum(m: &json_model::AllTypes) -> u64 {
    m.Int32Value as u64 + m.m1.len() as u64 + m.Tags.len() as u64 + m.StringValue.len() as u64
}
fn json_value_checksum(m: &json_model::ValueTypes) -> u64 {
    m.Int32Value as u64 + m.Uint64Value
}
fn prost_all_checksum(m: &pb::prost_gen::AllTypes) -> u64 {
    m.int32_value as u64 + m.m1.len() as u64 + m.tags.len() as u64 + m.string_value.len() as u64
}
fn prost_value_checksum(m: &pb::prost_gen::ValueTypes) -> u64 {
    m.int32_value as u64 + m.uint64_value
}
fn qpb_all_checksum(m: &pb::qpb_owned::AllTypes) -> u64 {
    m.Int32Value as u64 + m.m1.len() as u64 + m.Tags.len() as u64 + m.StringValue.len() as u64
}
fn qpb_value_checksum(m: &pb::qpb_owned::ValueTypes) -> u64 {
    m.Int32Value as u64 + m.Uint64Value
}
fn qpb_cow_all_checksum(m: &pb::qpb_cow::AllTypes<'_>) -> u64 {
    m.Int32Value as u64 + m.m1.len() as u64 + m.Tags.len() as u64 + m.StringValue.len() as u64
}
fn qpb_hashbrown_all_checksum(m: &pb::qpb_hashbrown::AllTypes) -> u64 {
    m.Int32Value as u64 + m.m1.len() as u64 + m.Tags.len() as u64 + m.StringValue.len() as u64
}

// ---------------------------------------------------------------------------
// Encode/decode helpers (exactly what the timed loops call)
// ---------------------------------------------------------------------------

fn qpb_encode<M: MessageWrite>(msg: &M, buf: &mut Vec<u8>) -> usize {
    // Reusable-buffer API: compute the size (counted in the timing, like
    // fastpb.Size + FastWrite in the Go suite) and write into a byte slice.
    let size = msg.get_size();
    if buf.len() < size {
        buf.resize(size, 0);
    }
    let mut writer = Writer::new(BytesWriter::new(&mut buf[..size]));
    msg.write_message(&mut writer).expect("quick-protobuf encode");
    size
}

fn qpb_decode<'a, M: MessageRead<'a>>(data: &'a [u8]) -> M {
    let mut reader = BytesReader::from_bytes(data);
    M::from_reader(&mut reader, data).expect("quick-protobuf decode")
}

fn simd_decode<T: serde::de::DeserializeOwned>(
    data: &[u8],
    input: &mut Vec<u8>,
    buffers: &mut simd_json::Buffers,
) -> T {
    // simd-json parses in place (it unescapes strings into the input buffer),
    // so the API needs a mutable copy of the input; the copy is part of the
    // measured work. Parser buffers are reused across iterations.
    input.clear();
    input.extend_from_slice(data);
    simd_json::serde::from_slice_with_buffers(input, buffers).expect("simd-json decode")
}

// ---------------------------------------------------------------------------
// Correctness checks
// ---------------------------------------------------------------------------

struct Data {
    all_json: Vec<u8>,
    value_json: Vec<u8>,
    all_pb: Vec<u8>,
    value_pb: Vec<u8>,
}

fn load_data(dir: &PathBuf) -> Data {
    let read = |name: &str| {
        std::fs::read(dir.join(name)).unwrap_or_else(|e| panic!("read {}: {e}", dir.join(name).display()))
    };
    Data {
        all_json: read("AllTypes.json"),
        value_json: read("ValueTypes.json"),
        all_pb: read("AllTypes.pb"),
        value_pb: read("ValueTypes.pb"),
    }
}

fn check(ok: bool, what: &str) {
    if !ok {
        eprintln!("verification failed: {what}");
        std::process::exit(1);
    }
}

fn same_json(encoded: &[u8], canonical: &[u8]) -> bool {
    // serde_json is only the neutral oracle here: object member order and
    // whitespace are ignored, numbers compare by value.
    let a: serde_json::Value = serde_json::from_slice(encoded).expect("encoded JSON parses");
    let b: serde_json::Value = serde_json::from_slice(canonical).expect("canonical JSON parses");
    a == b
}

fn verify(runner: &Runner, data: &Data) {
    let ref_all: json_model::AllTypes = serde_json::from_slice(&data.all_json).unwrap();
    let ref_value: json_model::ValueTypes = serde_json::from_slice(&data.value_json).unwrap();
    check(ref_all.next.is_some() && ref_all.children.len() == 1 && ref_all.m13.len() == 101, "reference JSON model shape");
    // Encode inputs are built in code like Go's benchdata.NewAllTypes(); they
    // must equal what the canonical data decodes to.
    check(benchdata::json_all_types() == ref_all, "benchdata::json_all_types() == canonical AllTypes.json");
    check(benchdata::json_value_types() == ref_value, "benchdata::json_value_types() == canonical ValueTypes.json");

    if runner.lib_enabled("sonic_rs") {
        let all: json_model::AllTypes = sonic_rs::from_slice(&data.all_json).unwrap();
        check(all == ref_all, "sonic-rs AllTypes decode");
        let value: json_model::ValueTypes = sonic_rs::from_slice(&data.value_json).unwrap();
        check(value == ref_value, "sonic-rs ValueTypes decode");
        let all_out = sonic_rs::to_vec(&ref_all).unwrap();
        check(same_json(&all_out, &data.all_json), "sonic-rs AllTypes encode");
        let value_out = sonic_rs::to_vec(&ref_value).unwrap();
        check(same_json(&value_out, &data.value_json), "sonic-rs ValueTypes encode");
        println!(
            "{{\"verify\":\"ok\",\"library\":\"sonic_rs\",\"AllTypes_JSONEncode_bytes\":{},\"ValueTypes_JSONEncode_bytes\":{}}}",
            all_out.len(),
            value_out.len()
        );
    }
    if runner.lib_enabled("simd_json") {
        let mut input = Vec::new();
        let mut buffers = simd_json::Buffers::new(data.all_json.len());
        let all: json_model::AllTypes = simd_decode(&data.all_json, &mut input, &mut buffers);
        check(all == ref_all, "simd-json AllTypes decode");
        let value: json_model::ValueTypes = simd_decode(&data.value_json, &mut input, &mut buffers);
        check(value == ref_value, "simd-json ValueTypes decode");
        let all_out = simd_json::serde::to_vec(&ref_all).unwrap();
        check(same_json(&all_out, &data.all_json), "simd-json AllTypes encode");
        let value_out = simd_json::serde::to_vec(&ref_value).unwrap();
        check(same_json(&value_out, &data.value_json), "simd-json ValueTypes encode");
        println!(
            "{{\"verify\":\"ok\",\"library\":\"simd_json\",\"AllTypes_JSONEncode_bytes\":{},\"ValueTypes_JSONEncode_bytes\":{}}}",
            all_out.len(),
            value_out.len()
        );
    }

    // Protobuf: prost and quick-protobuf decode the canonical bytes
    // independently; every encoder's output must decode (with prost) back to
    // the same message. Byte length may legitimately differ from the canonical
    // Go output: map order is random, and prost omits default-valued map-entry
    // keys/values (e.g. key 0), which is valid protobuf. Sizes are reported.
    let ref_pb_all = pb::prost_gen::AllTypes::decode(&data.all_pb[..]).unwrap();
    let ref_pb_value = pb::prost_gen::ValueTypes::decode(&data.value_pb[..]).unwrap();
    check(
        ref_pb_all.next.is_some() && ref_pb_all.children.len() == 1 && ref_pb_all.numbers.len() == 101,
        "reference protobuf message shape",
    );
    // Cross-format sanity: the protobuf and JSON canonical inputs carry the same data.
    check(
        ref_pb_all.string_value == ref_all.StringValue
            && ref_pb_all.bytes_value == ref_all.BytesValue.0
            && ref_pb_all.numbers == ref_all.Numbers
            && ref_pb_all.tags == ref_all.Tags
            && ref_pb_all.m13.len() == ref_all.m13.len()
            && ref_pb_all.int64_value == ref_all.Int64Value
            && ref_pb_value.sfixed64_value == ref_value.Sfixed64Value,
        "protobuf and JSON canonical data agree",
    );
    check(benchdata::prost_all_types() == ref_pb_all, "benchdata::prost_all_types() == canonical AllTypes.pb");
    check(benchdata::prost_value_types() == ref_pb_value, "benchdata::prost_value_types() == canonical ValueTypes.pb");
    check(
        benchdata::qpb::all_types() == qpb_decode::<pb::qpb_owned::AllTypes>(&data.all_pb),
        "benchdata::qpb::all_types() == canonical AllTypes.pb (quick-protobuf decode)",
    );
    check(
        benchdata::qpb::value_types() == qpb_decode::<pb::qpb_owned::ValueTypes>(&data.value_pb),
        "benchdata::qpb::value_types() == canonical ValueTypes.pb (quick-protobuf decode)",
    );
    check(
        benchdata::qpb_hb::all_types() == qpb_decode::<pb::qpb_hashbrown::AllTypes>(&data.all_pb),
        "benchdata::qpb_hb::all_types() == canonical AllTypes.pb (quick-protobuf hashbrown decode)",
    );
    if runner.lib_enabled("prost") {
        let all_out = ref_pb_all.encode_to_vec();
        check(pb::prost_gen::AllTypes::decode(&all_out[..]).unwrap() == ref_pb_all, "prost AllTypes roundtrip");
        let value_out = ref_pb_value.encode_to_vec();
        check(value_out == data.value_pb, "prost ValueTypes bytes");
        println!(
            "{{\"verify\":\"ok\",\"library\":\"prost\",\"AllTypes_ProtobufEncode_bytes\":{},\"ValueTypes_ProtobufEncode_bytes\":{}}}",
            all_out.len(),
            value_out.len()
        );
    }
    if runner.lib_enabled("quick_protobuf") {
        let mut buf = Vec::new();
        let all: pb::qpb_owned::AllTypes = qpb_decode(&data.all_pb);
        let all_n = qpb_encode(&all, &mut buf);
        check(
            pb::prost_gen::AllTypes::decode(&buf[..all_n]).unwrap() == ref_pb_all,
            "quick-protobuf AllTypes decode+encode",
        );
        let value: pb::qpb_owned::ValueTypes = qpb_decode(&data.value_pb);
        let value_n = qpb_encode(&value, &mut buf);
        check(buf[..value_n] == data.value_pb[..], "quick-protobuf ValueTypes bytes");

        let all_cow: pb::qpb_cow::AllTypes = qpb_decode(&data.all_pb);
        let n = qpb_encode(&all_cow, &mut buf);
        check(
            pb::prost_gen::AllTypes::decode(&buf[..n]).unwrap() == ref_pb_all,
            "quick-protobuf (Cow) AllTypes decode+encode",
        );
        let all_hb: pb::qpb_hashbrown::AllTypes = qpb_decode(&data.all_pb);
        let n = qpb_encode(&all_hb, &mut buf);
        check(
            pb::prost_gen::AllTypes::decode(&buf[..n]).unwrap() == ref_pb_all,
            "quick-protobuf (hashbrown) AllTypes decode+encode",
        );
        println!(
            "{{\"verify\":\"ok\",\"library\":\"quick_protobuf\",\"AllTypes_ProtobufEncode_bytes\":{},\"ValueTypes_ProtobufEncode_bytes\":{}}}",
            all_n, value_n
        );
    }
}

// ---------------------------------------------------------------------------
// Benchmarks
// ---------------------------------------------------------------------------

/// Canonical references used to validate what the timed encode loops wrote.
struct Refs {
    pb_all: pb::prost_gen::AllTypes,
    pb_value: pb::prost_gen::ValueTypes,
}

/// The JSON a timed loop left in its buffer must equal the canonical document.
fn check_json_output(out: &[u8], canonical: &[u8], what: &str) {
    check(same_json(out, canonical), &format!("{what}: timed-loop output differs from canonical JSON"));
}

/// The protobuf a timed loop left in its buffer must decode (prost) to the reference.
fn check_pb_all_output(out: &[u8], refs: &Refs, what: &str) {
    let ok = pb::prost_gen::AllTypes::decode(out).map_or(false, |m| m == refs.pb_all);
    check(ok, &format!("{what}: timed-loop output does not decode to the canonical AllTypes"));
}
fn check_pb_value_output(out: &[u8], refs: &Refs, what: &str) {
    let ok = pb::prost_gen::ValueTypes::decode(out).map_or(false, |m| m == refs.pb_value);
    check(ok, &format!("{what}: timed-loop output does not decode to the canonical ValueTypes"));
}

// Encode benchmarks serialize a struct built in code (src/benchdata.rs, same
// contents as Go's benchdata.NewAllTypes/NewValueTypes) and pass the written
// bytes through black_box so the optimizer cannot drop any store. After timing,
// the bytes left in the buffer by the timed loop are checked against the
// canonical data.

fn bench_sonic_rs(r: &Runner, d: &Data) {
    let all = benchdata::json_all_types();
    let value = benchdata::json_value_types();
    let (all_n, value_n) = (d.all_json.len(), d.value_json.len());

    let mut buf = Vec::with_capacity(all_n * 2);
    if r.run("sonic_rs", "AllTypes_JSONEncode", all_n, || {
        buf.clear();
        sonic_rs::to_writer(&mut buf, black_box(&all)).unwrap();
        black_box(&buf[..]).len() as u64
    }) {
        check_json_output(&buf, &d.all_json, "sonic-rs AllTypes_JSONEncode");
    }
    if r.run("sonic_rs", "ValueTypes_JSONEncode", value_n, || {
        buf.clear();
        sonic_rs::to_writer(&mut buf, black_box(&value)).unwrap();
        black_box(&buf[..]).len() as u64
    }) {
        check_json_output(&buf, &d.value_json, "sonic-rs ValueTypes_JSONEncode");
    }
    r.run("sonic_rs", "AllTypes_JSONDecode", all_n, || {
        let m: json_model::AllTypes = sonic_rs::from_slice(black_box(&d.all_json)).unwrap();
        json_all_checksum(black_box(&m))
    });
    r.run("sonic_rs", "ValueTypes_JSONDecode", value_n, || {
        let m: json_model::ValueTypes = sonic_rs::from_slice(black_box(&d.value_json)).unwrap();
        json_value_checksum(black_box(&m))
    });
    // Appendix: allocating encode.
    r.run("sonic_rs", "AllTypes_JSONEncodeAlloc", all_n, || {
        let out = sonic_rs::to_vec(black_box(&all)).unwrap();
        black_box(out).len() as u64
    });
    r.run("sonic_rs", "ValueTypes_JSONEncodeAlloc", value_n, || {
        let out = sonic_rs::to_vec(black_box(&value)).unwrap();
        black_box(out).len() as u64
    });
}

fn bench_simd_json(r: &Runner, d: &Data) {
    let all = benchdata::json_all_types();
    let value = benchdata::json_value_types();
    let (all_n, value_n) = (d.all_json.len(), d.value_json.len());

    let mut buf = Vec::with_capacity(all_n * 2);
    if r.run("simd_json", "AllTypes_JSONEncode", all_n, || {
        buf.clear();
        simd_json::serde::to_writer(&mut buf, black_box(&all)).unwrap();
        black_box(&buf[..]).len() as u64
    }) {
        check_json_output(&buf, &d.all_json, "simd-json AllTypes_JSONEncode");
    }
    if r.run("simd_json", "ValueTypes_JSONEncode", value_n, || {
        buf.clear();
        simd_json::serde::to_writer(&mut buf, black_box(&value)).unwrap();
        black_box(&buf[..]).len() as u64
    }) {
        check_json_output(&buf, &d.value_json, "simd-json ValueTypes_JSONEncode");
    }
    let mut input = Vec::with_capacity(all_n);
    let mut buffers = simd_json::Buffers::new(all_n);
    r.run("simd_json", "AllTypes_JSONDecode", all_n, || {
        let m: json_model::AllTypes = simd_decode(black_box(&d.all_json), &mut input, &mut buffers);
        json_all_checksum(black_box(&m))
    });
    let mut buffers = simd_json::Buffers::new(value_n);
    r.run("simd_json", "ValueTypes_JSONDecode", value_n, || {
        let m: json_model::ValueTypes = simd_decode(black_box(&d.value_json), &mut input, &mut buffers);
        json_value_checksum(black_box(&m))
    });
    // Appendix: allocating encode; decode without reusing input copy / parser buffers.
    r.run("simd_json", "AllTypes_JSONEncodeAlloc", all_n, || {
        let out = simd_json::serde::to_vec(black_box(&all)).unwrap();
        black_box(out).len() as u64
    });
    r.run("simd_json", "ValueTypes_JSONEncodeAlloc", value_n, || {
        let out = simd_json::serde::to_vec(black_box(&value)).unwrap();
        black_box(out).len() as u64
    });
    r.run("simd_json", "AllTypes_JSONDecodeNoReuse", all_n, || {
        let mut copy = black_box(&d.all_json).clone();
        let m: json_model::AllTypes = simd_json::serde::from_slice(&mut copy).unwrap();
        json_all_checksum(black_box(&m))
    });
    r.run("simd_json", "ValueTypes_JSONDecodeNoReuse", value_n, || {
        let mut copy = black_box(&d.value_json).clone();
        let m: json_model::ValueTypes = simd_json::serde::from_slice(&mut copy).unwrap();
        json_value_checksum(black_box(&m))
    });
}

fn bench_prost(r: &Runner, d: &Data, refs: &Refs) {
    let all = benchdata::prost_all_types();
    let value = benchdata::prost_value_types();
    let (all_n, value_n) = (d.all_pb.len(), d.value_pb.len());

    let mut buf = Vec::with_capacity(all_n * 2);
    // `Message::encode` computes encoded_len() (capacity check) and then writes;
    // the buffer is reused across iterations.
    if r.run("prost", "AllTypes_ProtobufEncode", all_n, || {
        buf.clear();
        black_box(&all).encode(&mut buf).unwrap();
        black_box(&buf[..]).len() as u64
    }) {
        check_pb_all_output(&buf, refs, "prost AllTypes_ProtobufEncode");
    }
    if r.run("prost", "ValueTypes_ProtobufEncode", value_n, || {
        buf.clear();
        black_box(&value).encode(&mut buf).unwrap();
        black_box(&buf[..]).len() as u64
    }) {
        check_pb_value_output(&buf, refs, "prost ValueTypes_ProtobufEncode");
    }
    r.run("prost", "AllTypes_ProtobufDecode", all_n, || {
        let m = pb::prost_gen::AllTypes::decode(black_box(&d.all_pb[..])).unwrap();
        prost_all_checksum(black_box(&m))
    });
    r.run("prost", "ValueTypes_ProtobufDecode", value_n, || {
        let m = pb::prost_gen::ValueTypes::decode(black_box(&d.value_pb[..])).unwrap();
        prost_value_checksum(black_box(&m))
    });
    // Appendix: allocating encode; decode into a reused message (clear + merge),
    // which keeps top-level map/Vec/String capacity like BaoHuLu's Reset().
    r.run("prost", "AllTypes_ProtobufEncodeAlloc", all_n, || {
        black_box(black_box(&all).encode_to_vec()).len() as u64
    });
    r.run("prost", "ValueTypes_ProtobufEncodeAlloc", value_n, || {
        black_box(black_box(&value).encode_to_vec()).len() as u64
    });
    let mut reused = pb::prost_gen::AllTypes::default();
    r.run("prost", "AllTypes_ProtobufDecodeReuse", all_n, || {
        reused.clear();
        reused.merge(black_box(&d.all_pb[..])).unwrap();
        prost_all_checksum(black_box(&reused))
    });
    let mut reused = pb::prost_gen::ValueTypes::default();
    r.run("prost", "ValueTypes_ProtobufDecodeReuse", value_n, || {
        reused.clear();
        reused.merge(black_box(&d.value_pb[..])).unwrap();
        prost_value_checksum(black_box(&reused))
    });
}

fn bench_quick_protobuf(r: &Runner, d: &Data, refs: &Refs) {
    let all = benchdata::qpb::all_types();
    let value = benchdata::qpb::value_types();
    let (all_n, value_n) = (d.all_pb.len(), d.value_pb.len());

    let mut buf = vec![0u8; all_n];
    let mut written = 0usize;
    if r.run("quick_protobuf", "AllTypes_ProtobufEncode", all_n, || {
        written = qpb_encode(black_box(&all), &mut buf);
        black_box(&buf[..written]).len() as u64
    }) {
        check_pb_all_output(&buf[..written], refs, "quick-protobuf AllTypes_ProtobufEncode");
    }
    if r.run("quick_protobuf", "ValueTypes_ProtobufEncode", value_n, || {
        written = qpb_encode(black_box(&value), &mut buf);
        black_box(&buf[..written]).len() as u64
    }) {
        check_pb_value_output(&buf[..written], refs, "quick-protobuf ValueTypes_ProtobufEncode");
    }
    r.run("quick_protobuf", "AllTypes_ProtobufDecode", all_n, || {
        let m: pb::qpb_owned::AllTypes = qpb_decode(black_box(&d.all_pb));
        qpb_all_checksum(black_box(&m))
    });
    r.run("quick_protobuf", "ValueTypes_ProtobufDecode", value_n, || {
        let m: pb::qpb_owned::ValueTypes = qpb_decode(black_box(&d.value_pb));
        qpb_value_checksum(black_box(&m))
    });
    // Appendix: pb-rs default codegen with Cow<'a, str>/Cow<'a, [u8]> that
    // borrow strings/bytes from the input instead of copying them.
    r.run("quick_protobuf", "AllTypes_ProtobufDecodeBorrowed", all_n, || {
        let m: pb::qpb_cow::AllTypes = qpb_decode(black_box(&d.all_pb));
        qpb_cow_all_checksum(black_box(&m))
    });
    // Appendix: same owned codegen, but maps are hashbrown::HashMap (foldhash)
    // instead of std::collections::HashMap (SipHash-1-3).
    let all_hb = benchdata::qpb_hb::all_types();
    if r.run("quick_protobuf", "AllTypes_ProtobufEncodeHashbrown", all_n, || {
        written = qpb_encode(black_box(&all_hb), &mut buf);
        black_box(&buf[..written]).len() as u64
    }) {
        check_pb_all_output(&buf[..written], refs, "quick-protobuf AllTypes_ProtobufEncodeHashbrown");
    }
    r.run("quick_protobuf", "AllTypes_ProtobufDecodeHashbrown", all_n, || {
        let m: pb::qpb_hashbrown::AllTypes = qpb_decode(black_box(&d.all_pb));
        qpb_hashbrown_all_checksum(black_box(&m))
    });
}

fn main() {
    let options = parse_options();
    let data = load_data(&options.data_dir);
    let runner = Runner { options: &options };
    verify(&runner, &data);
    if options.verify_only {
        return;
    }
    let refs = Refs {
        pb_all: pb::prost_gen::AllTypes::decode(&data.all_pb[..]).unwrap(),
        pb_value: pb::prost_gen::ValueTypes::decode(&data.value_pb[..]).unwrap(),
    };
    bench_sonic_rs(&runner, &data);
    bench_simd_json(&runner, &data);
    bench_prost(&runner, &data, &refs);
    bench_quick_protobuf(&runner, &data, &refs);
}
