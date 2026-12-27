package jsonscan

import (
	"math/bits"
	"unsafe"
)

// Keys is the field-name table of one message type: data built once per type, not code.
// The generated FromJSON lists the names in ToJSON order, so the i-th name is `case i` of
// its switch, and input written by ToJSON always matches the next name in the table.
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
func NewKeys(names ...string) *Keys {
	ks := &Keys{k: make([]keyInfo, len(names))}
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
	size := 8
	for size < 2*len(names) {
		size *= 2
	}
	ks.shift = uint(64 - bits.TrailingZeros(uint(size)))
	ks.slots = make([]int32, size)
	for i := range ks.slots {
		ks.slots[i] = -1
	}
	for i, name := range names {
		s := keyHash(firstWord(name)) >> ks.shift
		for ks.slots[s] >= 0 {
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
// (cut at the closing quote when shorter than 8 bytes); the candidate is confirmed with
// matchAt. The key bytes are not scanned.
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

// ObjStart consumes the `{` that opens a top-level message. Anything else, null included,
// is an error (the fastjson path rejects a top-level null too).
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
// compares, so input in ToJSON order never scans key bytes.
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
			end, _, ok := scanString(b, i)
			if !ok {
				d.failAt(end, ErrEOF)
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
