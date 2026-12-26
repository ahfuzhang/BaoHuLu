//! Reuse of nested message objects across `reset()` calls.
//!
//! A read-only message keeps, next to each map / repeated field of messages that themselves own
//! containers (and next to each boxed recursive field), a private pool. `reset()` moves the nested
//! objects into the pool after resetting them, so the next decode refills them without
//! re-allocating their maps and vectors.
use std::borrow::Cow;
use std::cell::RefCell;
use std::collections::HashMap;

use crate::Reset;

// ---------------------------------------------------------------------------
// Per-thread recycling of the buffers behind owned `Cow` values
// ---------------------------------------------------------------------------
//
// Decoded strings that contain JSON escapes and decoded base64 `bytes` are the only values a
// read-only message owns. `reset()` gives their buffers back to a small per-thread pool and the
// JSON decoder takes buffers from it, so a reused object decodes such values without malloc/free.

const POOL_MAX_BUFFERS: usize = 4096;
const POOL_MAX_CAPACITY: usize = 64 * 1024;

thread_local! {
    static BUFFERS: RefCell<Vec<Vec<u8>>> = const { RefCell::new(Vec::new()) };
}

/// An empty buffer with at least `capacity` bytes, recycled when possible.
#[inline]
pub(crate) fn take_buffer(capacity: usize) -> Vec<u8> {
    let recycled = BUFFERS.try_with(|b| b.borrow_mut().pop()).ok().flatten();
    match recycled {
        Some(mut v) => {
            v.reserve(capacity);
            v
        }
        None => Vec::with_capacity(capacity),
    }
}

#[inline]
fn give_back(mut v: Vec<u8>) {
    if v.capacity() == 0 || v.capacity() > POOL_MAX_CAPACITY {
        return;
    }
    v.clear();
    let _ = BUFFERS.try_with(|b| {
        let mut b = b.borrow_mut();
        if b.len() < POOL_MAX_BUFFERS {
            b.push(v);
        }
    });
}

/// Values of read-only messages whose owned buffers can be recycled by `reset()`.
pub trait Recycle {
    /// Resets the value to its default, recycling owned buffers.
    fn recycle(&mut self);
}

impl Recycle for Cow<'_, str> {
    #[inline]
    fn recycle(&mut self) {
        if let Cow::Owned(s) = std::mem::take(self) {
            give_back(s.into_bytes());
        }
    }
}

impl Recycle for Cow<'_, [u8]> {
    #[inline]
    fn recycle(&mut self) {
        if let Cow::Owned(v) = std::mem::take(self) {
            give_back(v);
        }
    }
}

/// `reset()` for a repeated `string` / `bytes` field.
#[inline]
pub fn recycle_vec<T: Recycle>(vec: &mut Vec<T>) {
    for v in vec.iter_mut() {
        v.recycle();
    }
    vec.clear();
}

/// `reset()` for a map whose key and/or value is a `string` / `bytes`; other parts are scalars or
/// messages and are simply dropped. The map keeps its capacity.
#[inline]
pub fn recycle_map<K: MaybeRecycle, V: MaybeRecycle, S>(map: &mut HashMap<K, V, S>) {
    if map.is_empty() {
        return;
    }
    for (mut k, mut v) in map.drain() {
        k.maybe_recycle();
        v.maybe_recycle();
    }
}

/// Like [`Recycle`] but a no-op for values without recyclable buffers (map keys / values).
pub trait MaybeRecycle {
    #[inline(always)]
    fn maybe_recycle(&mut self) {}
}

impl MaybeRecycle for Cow<'_, str> {
    #[inline(always)]
    fn maybe_recycle(&mut self) {
        self.recycle()
    }
}

impl MaybeRecycle for Cow<'_, [u8]> {
    #[inline(always)]
    fn maybe_recycle(&mut self) {
        self.recycle()
    }
}

macro_rules! no_recycle {
    ($($t:ty),*) => {$( impl MaybeRecycle for $t {} )*};
}
no_recycle!(i32, i64, u32, u64, f32, f64, bool);

/// Implemented by generated read-only messages and enums used as map values (no-op).
impl<T: crate::ProtoEnum> MaybeRecycle for T {}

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
