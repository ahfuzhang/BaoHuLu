package jsonscan

import (
	"fmt"
	"math/bits"
	"unicode/utf8"
	"unsafe"
)

// Keys is the field-name table of one message type: data built once per type, not code.
// The generated FromJSON lists the names in ToJSON order, so the i-th name is `case i` of
// its switch, and input written by ToJSON always matches the next name in the table.
//
// Next finds the name of a member in three steps, cheapest first:
//
//  1. Prediction: the name after the previous match is compared with the input (matchAt).
//     Input written by ToJSON always stops here.
//  2. Hash lookup (lookup), described below.
//  3. Full scan: the key is checked as a JSON string (scanString) and skipped with its value.
//     A key written with escapes is never a field name: names never need escaping (hulu
//     rejects a JSON name that an encoder could escape), so it is not decoded.
//
// The hash table is not a perfect hash. A perfect hash needs the whole name, and where a key
// ends is only known after scanning it, which steps 1 and 2 exist to avoid. Hashing only the
// first 8 bytes lets the lookup start before the end of the key is known; the price is
// collisions, resolved by open addressing with linear probing:
//
//   - The hashed word is the first 8 bytes of the name, zero-padded when the name is shorter
//     (firstWord). For the input, lookup loads the 8 bytes after the opening quote and clears
//     every byte from the first '"' on. For a key that is exactly a name this gives the same
//     word: a name has no '"', so the first '"' is the closing one.
//   - The slot is the top log2(size) bits of word * 0x9E3779B97F4A7C15 (keyHash, Fibonacci
//     hashing). size is the smallest power of two >= 2*len(names), and at least 8, so at most
//     half of the slots are used and every probe sequence reaches an empty slot.
//   - Insertion takes the first free slot from the hashed one on (in table order). A lookup
//     walks the slots from the hashed one and stops at the first empty slot (-1): the name is
//     not in the table. Names with the same first 8 bytes ("Int32Value", "Int32Values") have
//     the same hash and always share one probe chain.
//   - A slot only gives a candidate: matchAt compares the whole name and its closing quote, so
//     a collision is never taken for a match.
type Keys struct {
	k     []keyInfo
	slots []int32 // open addressing over the first word of each name, for prediction misses
	shift uint
}

type keyInfo struct {
	w0, w1 uint64 // name+`"`: the word at offset 0 and the word at offset o1 (masked when n < 8)
	mask   uint64 // all ones, or the low n bytes when n < 8
	o1     int    // n-8, or 0 when n < 8
	n      int    // len(name) + 1: the closing quote is part of the match
	quoted string // name + `"`
}

// NewKeys builds the table for the given JSON field names.
//
// The word compares match the raw bytes of a key, which is exact only for a name that needs
// no escape in JSON: NewKeys panics on a name with a quote, a backslash, a byte below 0x20
// or invalid UTF-8, and on a duplicate name (proto field names never have any of these).
func NewKeys(names ...string) *Keys {
	ks := &Keys{k: make([]keyInfo, len(names))}
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		if seen[name] {
			panic(fmt.Sprintf("jsonscan: duplicate field name %q", name))
		}
		seen[name] = true
		if !utf8.ValidString(name) {
			panic(fmt.Sprintf("jsonscan: field name %q is not valid UTF-8", name))
		}
		for j := 0; j < len(name); j++ {
			if c := name[j]; c == '"' || c == '\\' || c < 0x20 {
				panic(fmt.Sprintf("jsonscan: field name %q needs escaping in JSON", name))
			}
		}
	}
	for i, name := range names {
		q := name + `"`
		ki := keyInfo{n: len(q), quoted: q, mask: ^uint64(0)}
		pad := make([]byte, len(q)+8)
		copy(pad, q)
		if len(q) < 8 {
			ki.mask = 1<<(8*uint(len(q))) - 1
		} else {
			ki.o1 = len(q) - 8
		}
		ki.w0 = load64(pad, 0) & ki.mask
		ki.w1 = load64(pad, ki.o1) & ki.mask
		ks.k[i] = ki
	}
	// The hash table (see Keys): a power of two with at most half of the slots used, so that
	// linear probing always ends at an empty slot.
	size := 8
	for size < 2*len(names) {
		size *= 2
	}
	ks.shift = uint(64 - bits.TrailingZeros(uint(size))) // keyHash(w) >> shift: the top log2(size) bits
	ks.slots = make([]int32, size)
	for i := range ks.slots {
		ks.slots[i] = -1
	}
	for i, name := range names {
		s := keyHash(firstWord(name)) >> ks.shift
		for ks.slots[s] >= 0 { // linear probing: the next free slot
			s = (s + 1) & uint64(size-1)
		}
		ks.slots[s] = int32(i)
	}
	return ks
}

// firstWord is the first 8 bytes of name, zero-padded when shorter: the word lookup hashes.
func firstWord(name string) uint64 {
	var pad [8]byte
	copy(pad[:], name)
	return load64(pad[:], 0)
}

// keyHash is Fibonacci hashing: the multiplier is 2^64 divided by the golden ratio (rounded
// to odd). Callers keep the top bits of the product, which depend on every bit of w, so
// words that differ in any byte spread over the table.
func keyHash(w uint64) uint64 { return w * 0x9E3779B97F4A7C15 }

// matchAt reports whether the key whose body starts at b[i] is k (name and closing quote).
// Two loads and two compares when 16 bytes of input remain; small enough to inline.
func (k *keyInfo) matchAt(b []byte, i int) bool {
	if k.n <= 16 && i+16 <= len(b) {
		return load64(b, i)&k.mask == k.w0 && load64(b, i+k.o1)&k.mask == k.w1
	}
	return k.matchSlow(b, i)
}

func (k *keyInfo) matchSlow(b []byte, i int) bool {
	return i+k.n <= len(b) && unsafe.String(unsafe.SliceData(b[i:]), k.n) == k.quoted
}

// lookup finds the name whose key body starts at b[i] by hashing the first word of the key
// (cut at the closing quote when shorter than 8 bytes), then walks the probe chain: each
// candidate is confirmed with matchAt, and an empty slot ends the walk (not in the table).
// The key bytes are not scanned. With fewer than 8 bytes of input left there is no word to
// load, and lookupSlow compares every name instead.
func (ks *Keys) lookup(b []byte, i int) int {
	if i+8 > len(b) {
		return ks.lookupSlow(b, i)
	}
	w := load64(b, i)
	if q := zeroBytes(w ^ (lo8 * '"')); q != 0 {
		w &= 1<<(uint(bits.TrailingZeros64(q))&^7) - 1
	}
	m := uint64(len(ks.slots) - 1)
	for s := keyHash(w) >> ks.shift; ; s = (s + 1) & m {
		idx := ks.slots[s]
		if idx < 0 {
			return -1
		}
		if ks.k[idx].matchAt(b, i) {
			return int(idx)
		}
	}
}

func (ks *Keys) lookupSlow(b []byte, i int) int {
	for j := range ks.k {
		if ks.k[j].matchSlow(b, i) {
			return j
		}
	}
	return -1
}

// Obj iterates the members of one object; it lives on the stack of the generated method.
type Obj struct {
	keys  *Keys
	next  int // predicted table index of the next member
	first bool
}

// ObjStart consumes the `{` that opens a message (whitespace before it is skipped). Anything
// else, null included, is ErrType: a nested message field set to null is handled by Msg
// before the message's decoder runs, and a top-level null is an error.
func (d *Decoder) ObjStart(o *Obj, keys *Keys) bool {
	o.keys = keys
	o.next = 0
	o.first = true
	d.skipWS()
	if d.pos >= len(d.buf) {
		d.fail(ErrEOF)
		return false
	}
	if d.buf[d.pos] != '{' {
		d.fail(ErrType)
		return false
	}
	if d.depth >= MaxDepth {
		d.fail(ErrDepth)
		return false
	}
	d.depth++
	d.pos++
	return true
}

// Next moves the cursor to the value of the next member whose name is in the table and
// returns its index, or -1 after the closing `}` and on error. Members with other names are
// skipped (and checked). The name after the previous match is tried first with two word
// compares, so input in ToJSON order never scans key bytes; a match covers the whole name
// and its closing quote, so it accepts exactly the bytes a full scan would.
//
// The tests b[i] <= ' ' before skipWSSlow are filters, as in skipWS: skipWSSlow skips only
// the four JSON whitespace bytes, and any other byte at the cursor is checked right after.
func (d *Decoder) Next(o *Obj) int {
	for {
		b := d.buf
		i := d.pos
		if i < len(b) && b[i] <= ' ' {
			d.skipWSSlow()
			i = d.pos
		}
		if i >= len(b) {
			d.fail(ErrEOF)
			return -1
		}
		c := b[i]
		if c == '}' {
			d.pos = i + 1
			d.depth--
			return -1
		}
		if !o.first {
			if c != ',' {
				d.failAt(i, ErrSyntax)
				return -1
			}
			i++
			if i < len(b) && b[i] <= ' ' {
				d.pos = i
				d.skipWSSlow()
				i = d.pos
			}
			if i >= len(b) {
				d.fail(ErrEOF)
				return -1
			}
			c = b[i]
		} else if d.depth >= MaxDepth {
			// The members are at depth d.depth+1, all of them: checked once, at the first.
			d.failAt(i, ErrDepth)
			return -1
		}
		o.first = false
		if c != '"' {
			d.failAt(i, ErrSyntax)
			return -1
		}
		i++
		idx := -1
		ks := o.keys.k
		if p := o.next; p < len(ks) && ks[p].matchAt(b, i) {
			idx = p
			i += ks[p].n
		} else if idx = o.keys.lookup(b, i); idx >= 0 {
			i += ks[idx].n
		} else {
			// Not a field name: checked as a string and skipped. A name written with escapes
			// is never a field name (see the package comment), so it is not decoded.
			end, _, err := scanString(b, i)
			if err != nil {
				d.failAt(end, err)
				return -1
			}
			i = end + 1
		}
		if i < len(b) && b[i] == ':' {
			i++
		} else {
			d.pos = i
			d.skipWS()
			i = d.pos
			if i >= len(b) || b[i] != ':' {
				d.failAt(i, ErrSyntax)
				return -1
			}
			i++
		}
		d.pos = i
		if i < len(b) && b[i] <= ' ' {
			d.skipWSSlow()
		}
		if idx >= 0 {
			o.next = idx + 1
			return idx
		}
		d.skipValue(d.depth + 1)
	}
}
