//! Encode inputs built in code, mirroring `internal/benchdata/benchdata.go`
//! (`NewAllTypesBase` / `NewAllTypes` / `NewValueTypes`) field by field, so the
//! Rust encoders serialize a struct populated the same way as the Go ones
//! (not a struct obtained by decoding the canonical bytes).
//!
//! Maps are created with capacity 101 like Go's `make(map[K]V, 101)`. `main.rs`
//! checks that every builder produces exactly the canonical message before any
//! timing starts.
use std::collections::HashMap;

use crate::json_model::{self, B64};
use crate::pb;

pub const MAP_ENTRIES: usize = 101;
pub const SLICE_ENTRIES: usize = 101;
pub const STRING_PAYLOAD: &str = "benchmark payload with escape chars:\n newline \t tab \" double-quote \\ backslash; \
padding to ensure length exceeds one \u{8} hundred \u{c} bytes: \r 0123456789abcdef0123456789abcdef 中文";
pub const CHILD_NAME_PAYLOAD: &str = "benchmark payload with escape chars:\n newline \t tab \" double-quote \\ backslash; \
padding to ensure length exceeds one hundred bytes: 0123456789abcdef0123456789abcdef";
pub const BYTES_PAYLOAD: &str = "benchmark bytes payload with special chars: \n \t \\ \
padding to exceed one hundred bytes: 0123456789abcdef0123456789abcdef";
pub const TAG_PAYLOAD: &str = "element with escape chars:\nnewline\ttab\"quote\\backslash:0123456789abcdef";

/// `make(map[K]V, 101)` filled with `f(i)` for i in 0..101.
fn map_of<K, V, M: Extend<(K, V)>>(
    with_capacity: impl FnOnce(usize) -> M,
    f: impl Fn(usize) -> (K, V),
) -> M {
    let mut m = with_capacity(MAP_ENTRIES);
    m.extend((0..MAP_ENTRIES).map(f));
    m
}

// ---------------------------------------------------------------------------
// prost
// ---------------------------------------------------------------------------

pub fn prost_value_types() -> pb::prost_gen::ValueTypes {
    pb::prost_gen::ValueTypes {
        double_value: 1.5,
        float_value: 1.5,
        int32_value: 1,
        int64_value: 2,
        uint32_value: 3,
        uint64_value: 4,
        sint32_value: -1,
        sint64_value: -2,
        fixed32_value: 5,
        fixed64_value: 6,
        sfixed32_value: -3,
        sfixed64_value: -4,
        bool_value: true,
        status: 1,
    }
}

fn prost_all_types_base() -> pb::prost_gen::AllTypes {
    pb::prost_gen::AllTypes {
        scores: map_of(|n| HashMap::with_capacity(n), |i| (i.to_string(), 1)),
        m1: map_of(|n| HashMap::with_capacity(n), |i| (i as i32, 1)),
        m2: map_of(|n| HashMap::with_capacity(n), |i| (i as i64, 1)),
        m3: map_of(|n| HashMap::with_capacity(n), |i| (i as u32, 1)),
        m4: map_of(|n| HashMap::with_capacity(n), |i| (i as u64, 1)),
        m5: map_of(|n| HashMap::with_capacity(n), |i| (i as i32, 1)),
        m6: map_of(|n| HashMap::with_capacity(n), |i| (i as i64, 1)),
        m7: map_of(|n| HashMap::with_capacity(n), |i| (i as u32, 1)),
        m8: map_of(|n| HashMap::with_capacity(n), |i| (i as u64, 1)),
        m9: map_of(|n| HashMap::with_capacity(n), |i| (i as i32, 1)),
        m10: map_of(|n| HashMap::with_capacity(n), |i| (i as i64, 1)),
        values: map_of(|n| HashMap::with_capacity(n), |i| (i.to_string(), prost_value_types())),
        m13: map_of(|n| HashMap::with_capacity(n), |i| (i.to_string(), b"v".to_vec())),
        m14: map_of(|n| HashMap::with_capacity(n), |i| (i.to_string(), 1)),
        string_value: STRING_PAYLOAD.to_string(),
        bytes_value: BYTES_PAYLOAD.as_bytes().to_vec(),
        child: Some(pb::prost_gen::Child { child_id: 1, child_name: CHILD_NAME_PAYLOAD.to_string() }),
        numbers: (0..SLICE_ENTRIES as i32).collect(),
        tags: vec![TAG_PAYLOAD.to_string(); SLICE_ENTRIES],
        double_value: 1.5,
        int64_value: 2,
        uint64_value: 4,
        sint64_value: -2,
        fixed64_value: 6,
        sfixed64_value: -4,
        float_value: 1.5,
        int32_value: 1,
        uint32_value: 3,
        sint32_value: -1,
        fixed32_value: 5,
        sfixed32_value: -3,
        status: 1,
        big_tag: 1,
        bool_value: true,
        next: None,
        children: HashMap::new(),
    }
}

pub fn prost_all_types() -> pb::prost_gen::AllTypes {
    let mut w = prost_all_types_base();
    w.next = Some(Box::new(prost_all_types_base()));
    w.children = HashMap::from([(0u64, prost_all_types_base())]);
    w
}

// ---------------------------------------------------------------------------
// quick-protobuf (owned and hashbrown variants share field names; only the
// map type differs, so one macro covers both)
// ---------------------------------------------------------------------------

macro_rules! qpb_builders {
    ($modname:ident, $src:path, $map:path) => {
        pub mod $modname {
            use super::*;
            use $map as Map;
            use $src as m;

            pub fn value_types() -> m::ValueTypes {
                m::ValueTypes {
                    DoubleValue: 1.5,
                    FloatValue: 1.5,
                    Int32Value: 1,
                    Int64Value: 2,
                    Uint32Value: 3,
                    Uint64Value: 4,
                    Sint32Value: -1,
                    Sint64Value: -2,
                    Fixed32Value: 5,
                    Fixed64Value: 6,
                    Sfixed32Value: -3,
                    Sfixed64Value: -4,
                    BoolValue: true,
                    Status: m::Status::STATUS_ACTIVE,
                }
            }

            fn all_types_base() -> m::AllTypes {
                m::AllTypes {
                    Scores: map_of(|n| Map::with_capacity(n), |i| (i.to_string(), 1)),
                    m1: map_of(|n| Map::with_capacity(n), |i| (i as i32, 1)),
                    m2: map_of(|n| Map::with_capacity(n), |i| (i as i64, 1)),
                    m3: map_of(|n| Map::with_capacity(n), |i| (i as u32, 1)),
                    m4: map_of(|n| Map::with_capacity(n), |i| (i as u64, 1)),
                    m5: map_of(|n| Map::with_capacity(n), |i| (i as i32, 1)),
                    m6: map_of(|n| Map::with_capacity(n), |i| (i as i64, 1)),
                    m7: map_of(|n| Map::with_capacity(n), |i| (i as u32, 1)),
                    m8: map_of(|n| Map::with_capacity(n), |i| (i as u64, 1)),
                    m9: map_of(|n| Map::with_capacity(n), |i| (i as i32, 1)),
                    m10: map_of(|n| Map::with_capacity(n), |i| (i as i64, 1)),
                    values: map_of(|n| Map::with_capacity(n), |i| (i.to_string(), value_types())),
                    m13: map_of(|n| Map::with_capacity(n), |i| (i.to_string(), b"v".to_vec())),
                    m14: map_of(|n| Map::with_capacity(n), |i| (i.to_string(), m::Status::STATUS_ACTIVE)),
                    StringValue: STRING_PAYLOAD.to_string(),
                    BytesValue: BYTES_PAYLOAD.as_bytes().to_vec(),
                    Child: Some(m::Child { child_id: 1, ChildName: CHILD_NAME_PAYLOAD.to_string() }),
                    Numbers: (0..SLICE_ENTRIES as i32).collect(),
                    Tags: vec![TAG_PAYLOAD.to_string(); SLICE_ENTRIES],
                    DoubleValue: 1.5,
                    Int64Value: 2,
                    Uint64Value: 4,
                    Sint64Value: -2,
                    Fixed64Value: 6,
                    Sfixed64Value: -4,
                    FloatValue: 1.5,
                    Int32Value: 1,
                    Uint32Value: 3,
                    Sint32Value: -1,
                    Fixed32Value: 5,
                    Sfixed32Value: -3,
                    Status: m::Status::STATUS_ACTIVE,
                    big_tag: 1,
                    BoolValue: true,
                    next: None,
                    children: Default::default(),
                }
            }

            pub fn all_types() -> m::AllTypes {
                let mut w = all_types_base();
                w.next = Some(Box::new(all_types_base()));
                w.children.insert(0u64, all_types_base());
                w
            }
        }
    };
}

// quick-protobuf owned codegen (std HashMap) and the hashbrown variant share
// field names; only the map type differs.
qpb_builders!(qpb, crate::pb::qpb_owned, std::collections::HashMap);
qpb_builders!(qpb_hb, crate::pb::qpb_hashbrown, hashbrown::HashMap);

// ---------------------------------------------------------------------------
// BaoHuLu (Rust): writer types generated by `hulu -template.dir=builtin:rust`
// ---------------------------------------------------------------------------

pub mod bhl {
    use super::*;
    use crate::bhl as m;
    use baohulu::Map;

    pub fn value_types() -> m::ValueTypes {
        m::ValueTypes {
            double_value: 1.5,
            float_value: 1.5,
            int32_value: 1,
            int64_value: 2,
            uint32_value: 3,
            uint64_value: 4,
            sint32_value: -1,
            sint64_value: -2,
            fixed32_value: 5,
            fixed64_value: 6,
            sfixed32_value: -3,
            sfixed64_value: -4,
            bool_value: true,
            status: m::Status::STATUS_ACTIVE,
        }
    }

    fn all_types_base() -> m::AllTypes {
        m::AllTypes {
            scores: map_of(|n| Map::with_capacity_and_hasher(n, Default::default()), |i| (i.to_string(), 1)),
            m1: map_of(|n| Map::with_capacity_and_hasher(n, Default::default()), |i| (i as i32, 1)),
            m2: map_of(|n| Map::with_capacity_and_hasher(n, Default::default()), |i| (i as i64, 1)),
            m3: map_of(|n| Map::with_capacity_and_hasher(n, Default::default()), |i| (i as u32, 1)),
            m4: map_of(|n| Map::with_capacity_and_hasher(n, Default::default()), |i| (i as u64, 1)),
            m5: map_of(|n| Map::with_capacity_and_hasher(n, Default::default()), |i| (i as i32, 1)),
            m6: map_of(|n| Map::with_capacity_and_hasher(n, Default::default()), |i| (i as i64, 1)),
            m7: map_of(|n| Map::with_capacity_and_hasher(n, Default::default()), |i| (i as u32, 1)),
            m8: map_of(|n| Map::with_capacity_and_hasher(n, Default::default()), |i| (i as u64, 1)),
            m9: map_of(|n| Map::with_capacity_and_hasher(n, Default::default()), |i| (i as i32, 1)),
            m10: map_of(|n| Map::with_capacity_and_hasher(n, Default::default()), |i| (i as i64, 1)),
            values: map_of(|n| Map::with_capacity_and_hasher(n, Default::default()), |i| (i.to_string(), value_types())),
            m13: map_of(|n| Map::with_capacity_and_hasher(n, Default::default()), |i| (i.to_string(), b"v".to_vec())),
            m14: map_of(|n| Map::with_capacity_and_hasher(n, Default::default()), |i| {
                (i.to_string(), m::Status::STATUS_ACTIVE)
            }),
            string_value: STRING_PAYLOAD.to_string(),
            bytes_value: BYTES_PAYLOAD.as_bytes().to_vec(),
            child: m::Child { child_id: 1, child_name: CHILD_NAME_PAYLOAD.to_string() },
            numbers: (0..SLICE_ENTRIES as i32).collect(),
            tags: vec![TAG_PAYLOAD.to_string(); SLICE_ENTRIES],
            double_value: 1.5,
            int64_value: 2,
            uint64_value: 4,
            sint64_value: -2,
            fixed64_value: 6,
            sfixed64_value: -4,
            float_value: 1.5,
            int32_value: 1,
            uint32_value: 3,
            sint32_value: -1,
            fixed32_value: 5,
            sfixed32_value: -3,
            status: m::Status::STATUS_ACTIVE,
            big_tag: 1,
            bool_value: true,
            next: None,
            children: Map::default(),
        }
    }

    pub fn all_types() -> m::AllTypes {
        let mut w = all_types_base();
        w.next = Some(Box::new(all_types_base()));
        w.children.insert(0u64, all_types_base());
        w
    }
}

// ---------------------------------------------------------------------------
// serde JSON model (sonic-rs, simd-json)
// ---------------------------------------------------------------------------

pub fn json_value_types() -> json_model::ValueTypes {
    json_model::ValueTypes {
        DoubleValue: 1.5,
        FloatValue: 1.5,
        Int32Value: 1,
        Int64Value: 2,
        Uint32Value: 3,
        Uint64Value: 4,
        Sint32Value: -1,
        Sint64Value: -2,
        Fixed32Value: 5,
        Fixed64Value: 6,
        Sfixed32Value: -3,
        Sfixed64Value: -4,
        BoolValue: true,
        Status: 1,
    }
}

fn json_all_types_base() -> json_model::AllTypes {
    json_model::AllTypes {
        Scores: map_of(|n| HashMap::with_capacity(n), |i| (i.to_string(), 1)),
        m1: map_of(|n| HashMap::with_capacity(n), |i| (i as i32, 1)),
        m2: map_of(|n| HashMap::with_capacity(n), |i| (i as i64, 1)),
        m3: map_of(|n| HashMap::with_capacity(n), |i| (i as u32, 1)),
        m4: map_of(|n| HashMap::with_capacity(n), |i| (i as u64, 1)),
        m5: map_of(|n| HashMap::with_capacity(n), |i| (i as i32, 1)),
        m6: map_of(|n| HashMap::with_capacity(n), |i| (i as i64, 1)),
        m7: map_of(|n| HashMap::with_capacity(n), |i| (i as u32, 1)),
        m8: map_of(|n| HashMap::with_capacity(n), |i| (i as u64, 1)),
        m9: map_of(|n| HashMap::with_capacity(n), |i| (i as i32, 1)),
        m10: map_of(|n| HashMap::with_capacity(n), |i| (i as i64, 1)),
        values: map_of(|n| HashMap::with_capacity(n), |i| (i.to_string(), json_value_types())),
        m13: map_of(|n| HashMap::with_capacity(n), |i| (i.to_string(), B64(b"v".to_vec()))),
        m14: map_of(|n| HashMap::with_capacity(n), |i| (i.to_string(), 1)),
        StringValue: STRING_PAYLOAD.to_string(),
        BytesValue: B64(BYTES_PAYLOAD.as_bytes().to_vec()),
        Child: Some(json_model::Child { child_id: 1, ChildName: CHILD_NAME_PAYLOAD.to_string() }),
        Numbers: (0..SLICE_ENTRIES as i32).collect(),
        Tags: vec![TAG_PAYLOAD.to_string(); SLICE_ENTRIES],
        DoubleValue: 1.5,
        Int64Value: 2,
        Uint64Value: 4,
        Sint64Value: -2,
        Fixed64Value: 6,
        Sfixed64Value: -4,
        FloatValue: 1.5,
        Int32Value: 1,
        Uint32Value: 3,
        Sint32Value: -1,
        Fixed32Value: 5,
        Sfixed32Value: -3,
        Status: 1,
        big_tag: 1,
        BoolValue: true,
        next: None,
        children: HashMap::new(),
    }
}

pub fn json_all_types() -> json_model::AllTypes {
    let mut w = json_all_types_base();
    w.next = Some(Box::new(json_all_types_base()));
    w.children = HashMap::from([(0u64, json_all_types_base())]);
    w
}
