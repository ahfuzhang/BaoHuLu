//! Reuse of nested message objects across `reset()` calls.
//!
//! A read-only message keeps, next to each map / repeated field of messages that themselves own
//! containers (and next to each boxed recursive field), a private pool. `reset()` moves the nested
//! objects into the pool after resetting them, so the next decode refills them without
//! re-allocating their maps and vectors.
use std::collections::HashMap;

use crate::Reset;

/// `reset()` for a boxed (recursive) message field: the box is kept in `pool`.
#[inline]
pub fn reset_boxed<T: Reset>(slot: &mut Option<Box<T>>, pool: &mut Option<Box<T>>) {
    if let Some(mut b) = slot.take() {
        b.reset();
        *pool = Some(b);
    }
}

/// Returns the message in `slot`, creating it from the pooled box (or a new one) if absent.
#[inline]
pub fn take_boxed<'s, T: Default>(slot: &'s mut Option<Box<T>>, pool: &mut Option<Box<T>>) -> &'s mut T {
    slot.get_or_insert_with(|| pool.take().unwrap_or_default())
}

/// `reset()` for a map whose values are messages: values are reset and moved into `pool`; the map
/// keeps its capacity.
#[inline]
pub fn reset_map_pooled<K, V: Reset, S>(map: &mut HashMap<K, V, S>, pool: &mut Vec<V>) {
    if map.is_empty() {
        return;
    }
    pool.reserve(map.len());
    for (_, mut v) in map.drain() {
        v.reset();
        pool.push(v);
    }
}

/// `reset()` for a repeated message field: elements are reset and moved into `pool`.
#[inline]
pub fn reset_vec_pooled<V: Reset>(vec: &mut Vec<V>, pool: &mut Vec<V>) {
    if vec.is_empty() {
        return;
    }
    pool.reserve(vec.len());
    for mut v in vec.drain(..) {
        v.reset();
        pool.push(v);
    }
}
