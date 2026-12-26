use std::fmt;
use std::marker::PhantomData;
use std::ptr;

/// Append cursor over a caller-provided `Vec<u8>`, shared by the protobuf and JSON encoders.
///
/// The write position, base pointer and capacity live in the cursor (not in the `Vec`), and no
/// out-of-line function ever receives a reference to a cursor: slow paths (growing the buffer,
/// moving a back-patched body) take the cursor by value and return it. That lets the compiler keep
/// the cursor in registers for a whole encoding function. Helpers reserve the maximum size of what
/// they are about to write once and then store bytes without further capacity checks.
///
/// Invariant: every byte in `vec[original len .. pos]` has been written and `pos <= cap`. The
/// vector's length is updated when the buffer grows and in [`Writer::finish`]; if encoding is
/// abandoned (e.g. by a panic) the vector keeps a valid, shorter length.
///
/// [`Writer::scope`] runs an encoder on a detached local copy of the cursor. While detached, the
/// original is "poisoned" (null base pointer): it never points into a buffer that the copy may
/// have reallocated, and if it is used again (only possible after a caught panic) it re-syncs with
/// the vector's length instead of writing through a stale pointer.
pub struct Writer<'b> {
    vec: *mut Vec<u8>,
    ptr: *mut u8,
    pos: usize,
    cap: usize,
    _vec: PhantomData<&'b mut Vec<u8>>,
}

impl fmt::Debug for Writer<'_> {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.debug_struct("Writer").field("pos", &self.pos).field("cap", &self.cap).finish()
    }
}

impl<'b> Writer<'b> {
    /// Starts appending after the current contents of `vec`.
    #[inline]
    pub fn new(vec: &'b mut Vec<u8>) -> Self {
        let pos = vec.len();
        let cap = vec.capacity();
        let ptr = vec.as_mut_ptr();
        Writer { vec, ptr, pos, cap, _vec: PhantomData }
    }

    /// Like [`Writer::new`], but first makes sure `n` bytes can be written without reallocating.
    ///
    /// Top-level encoders start with this so that the base pointer is loaded after the capacity
    /// check, on its own. [`Writer::new`] lets the compiler load the pointer and the length with one
    /// paired load; right after the caller has written the length (the usual `buf.clear()` before
    /// reusing a buffer), that load cannot be forwarded from the pending store and stalls until the
    /// store reaches the cache (Apple M5, ValueTypes protobuf encode: 6.3 ns → 5.1 ns).
    #[inline]
    pub fn with_reserve(vec: &'b mut Vec<u8>, n: usize) -> Self {
        vec.reserve(n);
        Self::new(vec)
    }

    /// Sets the vector length to the bytes written.
    #[inline]
    pub fn finish(self) {
        if self.ptr.is_null() {
            return; // poisoned by a panic inside `scope`: keep the last synced length
        }
        // SAFETY: bytes below `pos` are initialised, pos <= capacity, and `vec` is borrowed for 'b.
        unsafe { (*self.vec).set_len(self.pos) };
    }

    /// Runs `f` on a local copy of the cursor and continues with its final state. Encoders wrap
    /// their body in this so that the cursor lives in registers instead of behind `&mut`.
    #[inline(always)]
    pub fn scope<R>(&mut self, f: impl FnOnce(&mut Writer<'b>) -> R) -> R {
        let mut local = self.fork();
        // Poison the original until the copy comes back (see the type documentation).
        self.ptr = std::ptr::null_mut();
        self.pos = 0;
        self.cap = 0;
        let r = f(&mut local);
        self.join(local);
        r
    }

    /// Copy of the cursor for a nested encoder; the caller must continue with the copy's final
    /// state (see [`Writer::join`]) and not use `self` in between.
    #[inline(always)]
    pub(crate) fn fork(&self) -> Writer<'b> {
        Writer { vec: self.vec, ptr: self.ptr, pos: self.pos, cap: self.cap, _vec: PhantomData }
    }

    /// Continues with the state of a forked cursor.
    #[inline(always)]
    pub(crate) fn join(&mut self, w: Writer<'b>) {
        self.ptr = w.ptr;
        self.pos = w.pos;
        self.cap = w.cap;
    }

    /// Number of bytes in the buffer (including what was there before this writer started).
    #[inline(always)]
    pub fn pos(&self) -> usize {
        self.pos
    }

    /// Bytes written so far, starting at `from`.
    #[inline]
    pub fn written(&self, from: usize) -> &[u8] {
        assert!(from <= self.pos);
        // SAFETY: bytes below `pos` are initialised.
        unsafe { std::slice::from_raw_parts(self.ptr.add(from), self.pos - from) }
    }

    /// Makes sure at least `n` more bytes can be written without reallocating.
    #[inline(always)]
    pub fn reserve(&mut self, n: usize) {
        if self.cap - self.pos < n {
            let w = self.fork().grow(n);
            self.join(w);
        }
    }

    #[cold]
    #[inline(never)]
    fn grow(self, n: usize) -> Writer<'b> {
        // SAFETY: bytes below `pos` are initialised and pos <= capacity; `vec` is borrowed for 'b
        // and only accessed through this cursor.
        unsafe {
            let vec = &mut *self.vec;
            // A poisoned cursor (null base) continues after the vector's current contents.
            let pos = if self.ptr.is_null() { vec.len() } else { self.pos };
            vec.set_len(pos);
            vec.reserve(n);
            Writer { vec: self.vec, ptr: vec.as_mut_ptr(), pos, cap: vec.capacity(), _vec: PhantomData }
        }
    }

    #[inline(always)]
    pub fn put_u8(&mut self, b: u8) {
        self.reserve(1);
        // SAFETY: one byte reserved.
        unsafe { self.put_u8_unchecked(b) }
    }

    #[inline(always)]
    pub fn put_slice(&mut self, s: &[u8]) {
        self.reserve(s.len());
        // SAFETY: s.len() bytes reserved.
        unsafe { self.put_slice_unchecked(s) }
    }

    /// # Safety
    /// One byte must have been reserved.
    #[inline(always)]
    pub unsafe fn put_u8_unchecked(&mut self, b: u8) {
        debug_assert!(self.pos < self.cap);
        // SAFETY: caller reserved the byte.
        unsafe { *self.ptr.add(self.pos) = b };
        self.pos += 1;
    }

    /// # Safety
    /// `s.len()` bytes must have been reserved.
    #[inline(always)]
    pub unsafe fn put_slice_unchecked(&mut self, s: &[u8]) {
        debug_assert!(self.cap - self.pos >= s.len());
        // SAFETY: caller reserved the bytes; `s` cannot overlap the spare capacity of the vector.
        unsafe { ptr::copy_nonoverlapping(s.as_ptr(), self.ptr.add(self.pos), s.len()) };
        self.pos += s.len();
    }

    /// Stores 8 bytes at the write position and advances by `len` (<= 8). Lets constant byte
    /// sequences (tags) of up to 8 bytes be written with a single store.
    ///
    /// # Safety
    /// 8 bytes must have been reserved.
    #[inline(always)]
    pub unsafe fn put_u64_le_unchecked(&mut self, v: u64, len: usize) {
        debug_assert!(self.cap - self.pos >= 8 && len <= 8);
        // SAFETY: caller reserved 8 bytes.
        unsafe { ptr::write_unaligned(self.ptr.add(self.pos) as *mut u64, v.to_le()) };
        self.pos += len;
    }

    /// # Safety
    /// 2 bytes must have been reserved.
    #[inline(always)]
    pub unsafe fn put_u16_le_unchecked(&mut self, v: u16) {
        debug_assert!(self.cap - self.pos >= 2);
        // SAFETY: caller reserved 2 bytes.
        unsafe { ptr::write_unaligned(self.ptr.add(self.pos) as *mut u16, v.to_le()) };
        self.pos += 2;
    }

    /// # Safety
    /// 4 bytes must have been reserved.
    #[inline(always)]
    pub unsafe fn put_u32_le_unchecked(&mut self, v: u32) {
        debug_assert!(self.cap - self.pos >= 4);
        // SAFETY: caller reserved 4 bytes.
        unsafe { ptr::write_unaligned(self.ptr.add(self.pos) as *mut u32, v.to_le()) };
        self.pos += 4;
    }

    /// Raw pointer to the write position, for helpers that format numbers in place.
    ///
    /// # Safety
    /// The caller must only write within reserved capacity and then call [`Writer::advance`].
    #[inline(always)]
    pub unsafe fn cursor(&mut self) -> *mut u8 {
        // SAFETY: pos <= cap, so the pointer is within (or one past) the allocation.
        unsafe { self.ptr.add(self.pos) }
    }

    /// # Safety
    /// The `n` bytes after the write position must have been written.
    #[inline(always)]
    pub unsafe fn advance(&mut self, n: usize) {
        debug_assert!(self.cap - self.pos >= n);
        self.pos += n;
    }

    /// Overwrites an already written byte.
    #[inline(always)]
    pub fn set_byte(&mut self, at: usize, b: u8) {
        assert!(at < self.pos);
        // SAFETY: `at` is below pos.
        unsafe { *self.ptr.add(at) = b };
    }

    /// Overwrites an already written byte without a bounds check.
    ///
    /// # Safety
    /// `at` must be below the write position.
    #[inline(always)]
    pub unsafe fn set_byte_unchecked(&mut self, at: usize, b: u8) {
        debug_assert!(at < self.pos);
        // SAFETY: caller guarantees at < pos.
        unsafe { *self.ptr.add(at) = b };
    }

    /// Drops the bytes written after `at` (used to roll back an empty nested message).
    #[inline(always)]
    pub fn truncate(&mut self, at: usize) {
        assert!(at <= self.pos);
        self.pos = at;
    }

    /// Moves the bytes written since `from` right by `by` bytes (reserving the room first). The
    /// `by` bytes at `from` keep their old contents and must be overwritten by the caller. Used to
    /// back-patch a length prefix that turned out to need more bytes than reserved.
    #[inline(always)]
    pub fn shift_right(&mut self, from: usize, by: usize) {
        let w = self.fork().shift_right_owned(from, by);
        self.join(w);
    }

    #[inline(never)]
    fn shift_right_owned(mut self, from: usize, by: usize) -> Writer<'b> {
        assert!(from <= self.pos);
        self.reserve(by);
        // SAFETY: source and destination are within capacity; `copy` handles the overlap.
        unsafe { ptr::copy(self.ptr.add(from), self.ptr.add(from + by), self.pos - from) };
        self.pos += by;
        self
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn appends_and_grows() {
        let mut v = b"ab".to_vec();
        let mut w = Writer::new(&mut v);
        for i in 0..1000u32 {
            w.put_u8((i % 251) as u8);
            w.put_slice(b"xyz");
        }
        let n = w.pos();
        w.finish();
        assert_eq!(n, 2 + 4000);
        assert_eq!(&v[..2], b"ab");
        assert_eq!(&v[2..6], &[0, b'x', b'y', b'z']);
    }

    #[test]
    fn shift_right_moves_tail() {
        let mut v = Vec::new();
        let mut w = Writer::new(&mut v);
        w.put_slice(b"012345");
        w.shift_right(2, 3);
        w.set_byte(2, b'a');
        w.set_byte(3, b'b');
        w.set_byte(4, b'c');
        w.finish();
        assert_eq!(v, b"01abc2345");
    }
}
