//! Generate Rust protobuf code from the shared `../proto/bench.proto`.
//!
//! * prost: `prost-build` (needs `protoc` in PATH or `$PROTOC`), output
//!   `$OUT_DIR/prost/benchmark.rs`.
//! * quick-protobuf: `pb-rs`, generated twice:
//!   - `$OUT_DIR/qpb_owned/` with `dont_use_cow`: `String`/`Vec<u8>` fields that
//!     copy from the input, which is the primary metric (same "copy strings out
//!     of the input" rule as the Go decoders).
//!   - `$OUT_DIR/qpb_cow/` with the pb-rs default `Cow<'a, str>` / `Cow<'a, [u8]>`
//!     borrowing from the input (zero-copy), reported as an appendix benchmark.
//!   - `$OUT_DIR/qpb_hashbrown/`: like `qpb_owned` but with pb-rs's `hashbrown`
//!     option (`hashbrown::HashMap`, foldhash instead of std's SipHash-1-3),
//!     an appendix benchmark that isolates the cost of the map hasher.
use std::env;
use std::fs;
use std::path::PathBuf;

use pb_rs::types::FileDescriptor;
use pb_rs::ConfigBuilder;

fn main() {
    let manifest_dir = PathBuf::from(env::var("CARGO_MANIFEST_DIR").unwrap());
    let proto_dir = manifest_dir.join("..").join("proto").canonicalize().unwrap();
    let proto = proto_dir.join("bench.proto");
    println!("cargo:rerun-if-changed={}", proto.display());
    println!("cargo:rerun-if-changed=build.rs");

    let out_dir = PathBuf::from(env::var("OUT_DIR").unwrap());

    // prost
    let prost_out = out_dir.join("prost");
    fs::create_dir_all(&prost_out).unwrap();
    prost_build::Config::new()
        .out_dir(&prost_out)
        .compile_protos(&[&proto], &[&proto_dir])
        .expect("prost-build failed (is protoc installed?)");

    // quick-protobuf (pb-rs)
    for (dir, dont_use_cow, hashbrown) in [
        ("qpb_owned", true, false),
        ("qpb_cow", false, false),
        ("qpb_hashbrown", true, true),
    ] {
        let qpb_out = out_dir.join(dir);
        if qpb_out.exists() {
            fs::remove_dir_all(&qpb_out).unwrap();
        }
        fs::create_dir_all(&qpb_out).unwrap();
        let config = ConfigBuilder::new(&[proto.clone()], None, Some(&qpb_out), &[proto_dir.clone()])
            .unwrap()
            .single_module(true)
            .headers(false)
            .dont_use_cow(dont_use_cow)
            .hashbrown(hashbrown)
            .build();
        FileDescriptor::run(&config).expect("pb-rs codegen failed");
    }
}
