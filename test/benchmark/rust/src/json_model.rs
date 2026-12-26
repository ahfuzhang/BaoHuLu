//! serde model for the canonical JSON in `internal/benchdata/data/*.json`.
//!
//! The model mirrors the Go `AllTypes` / `ValueTypes` structs used by the Go
//! JSON libraries (`gen/baohulu`): field names are the proto field names
//! (`Child.child_id` is `childid`), enums are JSON numbers, 64-bit integers are
//! JSON numbers, `bytes` are standard base64 strings, map keys are JSON strings,
//! and zero/empty fields are omitted on output (Go `omitempty`).
//!
//! The same model is driven by both sonic-rs and simd-json through serde, so
//! the two libraries do exactly the same work. Maps use `std::collections::HashMap`
//! with the default hasher (also what prost and quick-protobuf generate).
#![allow(non_snake_case)]

use std::cell::RefCell;
use std::collections::HashMap;
use std::fmt;

use base64::engine::general_purpose::STANDARD;
use base64::Engine as _;
use serde::de::{self, Visitor};
use serde::{Deserialize, Deserializer, Serialize, Serializer};

fn is_default<T: Default + PartialEq>(v: &T) -> bool {
    *v == T::default()
}

/// `bytes` field: standard base64 in JSON, raw bytes in memory.
#[derive(Default, Debug, Clone, PartialEq)]
pub struct B64(pub Vec<u8>);

impl B64 {
    fn is_empty(&self) -> bool {
        self.0.is_empty()
    }
}

thread_local! {
    // Reused scratch buffer so encoding a bytes field does not allocate per call
    // (Go's encoding writes base64 straight into the output buffer).
    static B64_SCRATCH: RefCell<String> = RefCell::new(String::with_capacity(256));
}

impl Serialize for B64 {
    fn serialize<S: Serializer>(&self, serializer: S) -> Result<S::Ok, S::Error> {
        B64_SCRATCH.with(|scratch| {
            let mut scratch = scratch.borrow_mut();
            scratch.clear();
            STANDARD.encode_string(&self.0, &mut scratch);
            serializer.serialize_str(&scratch)
        })
    }
}

impl<'de> Deserialize<'de> for B64 {
    fn deserialize<D: Deserializer<'de>>(deserializer: D) -> Result<Self, D::Error> {
        struct B64Visitor;
        impl<'de> Visitor<'de> for B64Visitor {
            type Value = B64;
            fn expecting(&self, f: &mut fmt::Formatter) -> fmt::Result {
                f.write_str("a base64 string")
            }
            fn visit_str<E: de::Error>(self, v: &str) -> Result<B64, E> {
                STANDARD.decode(v).map(B64).map_err(E::custom)
            }
        }
        deserializer.deserialize_str(B64Visitor)
    }
}

#[derive(Serialize, Deserialize, Default, Debug, Clone, PartialEq)]
#[serde(default)]
pub struct Child {
    #[serde(rename = "childid", skip_serializing_if = "is_default")]
    pub child_id: i32,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub ChildName: String,
}

#[derive(Serialize, Deserialize, Default, Debug, Clone, PartialEq)]
#[serde(default)]
pub struct ValueTypes {
    #[serde(skip_serializing_if = "is_default")]
    pub DoubleValue: f64,
    #[serde(skip_serializing_if = "is_default")]
    pub FloatValue: f32,
    #[serde(skip_serializing_if = "is_default")]
    pub Int32Value: i32,
    #[serde(skip_serializing_if = "is_default")]
    pub Int64Value: i64,
    #[serde(skip_serializing_if = "is_default")]
    pub Uint32Value: u32,
    #[serde(skip_serializing_if = "is_default")]
    pub Uint64Value: u64,
    #[serde(skip_serializing_if = "is_default")]
    pub Sint32Value: i32,
    #[serde(skip_serializing_if = "is_default")]
    pub Sint64Value: i64,
    #[serde(skip_serializing_if = "is_default")]
    pub Fixed32Value: u32,
    #[serde(skip_serializing_if = "is_default")]
    pub Fixed64Value: u64,
    #[serde(skip_serializing_if = "is_default")]
    pub Sfixed32Value: i32,
    #[serde(skip_serializing_if = "is_default")]
    pub Sfixed64Value: i64,
    #[serde(skip_serializing_if = "is_default")]
    pub BoolValue: bool,
    #[serde(skip_serializing_if = "is_default")]
    pub Status: i32,
}

#[derive(Serialize, Deserialize, Default, Debug, Clone, PartialEq)]
#[serde(default)]
pub struct AllTypes {
    #[serde(skip_serializing_if = "is_default")]
    pub DoubleValue: f64,
    #[serde(skip_serializing_if = "is_default")]
    pub FloatValue: f32,
    #[serde(skip_serializing_if = "is_default")]
    pub Int32Value: i32,
    #[serde(skip_serializing_if = "is_default")]
    pub Int64Value: i64,
    #[serde(skip_serializing_if = "is_default")]
    pub Uint32Value: u32,
    #[serde(skip_serializing_if = "is_default")]
    pub Uint64Value: u64,
    #[serde(skip_serializing_if = "is_default")]
    pub Sint32Value: i32,
    #[serde(skip_serializing_if = "is_default")]
    pub Sint64Value: i64,
    #[serde(skip_serializing_if = "is_default")]
    pub Fixed32Value: u32,
    #[serde(skip_serializing_if = "is_default")]
    pub Fixed64Value: u64,
    #[serde(skip_serializing_if = "is_default")]
    pub Sfixed32Value: i32,
    #[serde(skip_serializing_if = "is_default")]
    pub Sfixed64Value: i64,
    #[serde(skip_serializing_if = "is_default")]
    pub BoolValue: bool,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub StringValue: String,
    #[serde(skip_serializing_if = "B64::is_empty")]
    pub BytesValue: B64,
    #[serde(skip_serializing_if = "is_default")]
    pub Status: i32,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub Child: Option<Child>,
    #[serde(skip_serializing_if = "Vec::is_empty")]
    pub Numbers: Vec<i32>,
    #[serde(skip_serializing_if = "Vec::is_empty")]
    pub Tags: Vec<String>,
    #[serde(skip_serializing_if = "HashMap::is_empty")]
    pub Scores: HashMap<String, i32>,
    #[serde(skip_serializing_if = "HashMap::is_empty")]
    pub m1: HashMap<i32, i32>,
    #[serde(skip_serializing_if = "HashMap::is_empty")]
    pub m2: HashMap<i64, i32>,
    #[serde(skip_serializing_if = "HashMap::is_empty")]
    pub m3: HashMap<u32, i32>,
    #[serde(skip_serializing_if = "HashMap::is_empty")]
    pub m4: HashMap<u64, i32>,
    #[serde(skip_serializing_if = "HashMap::is_empty")]
    pub m5: HashMap<i32, i32>,
    #[serde(skip_serializing_if = "HashMap::is_empty")]
    pub m6: HashMap<i64, i32>,
    #[serde(skip_serializing_if = "HashMap::is_empty")]
    pub m7: HashMap<u32, i32>,
    #[serde(skip_serializing_if = "HashMap::is_empty")]
    pub m8: HashMap<u64, i32>,
    #[serde(skip_serializing_if = "HashMap::is_empty")]
    pub m9: HashMap<i32, i32>,
    #[serde(skip_serializing_if = "HashMap::is_empty")]
    pub m10: HashMap<i64, i32>,
    #[serde(skip_serializing_if = "HashMap::is_empty")]
    pub values: HashMap<String, ValueTypes>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub next: Option<Box<AllTypes>>,
    #[serde(skip_serializing_if = "HashMap::is_empty")]
    pub children: HashMap<u64, AllTypes>,
    #[serde(skip_serializing_if = "HashMap::is_empty")]
    pub m13: HashMap<String, B64>,
    #[serde(skip_serializing_if = "HashMap::is_empty")]
    pub m14: HashMap<String, i32>,
    #[serde(skip_serializing_if = "is_default")]
    pub big_tag: i32,
}
