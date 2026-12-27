package jsonscan

import (
	"math/bits"
	"unsafe"
)

// Keys is the per-message field-name table (data, built once per message type).
// Field i of the table is the i-th `case` of the generated switch.
type Keys struct {
	k     []keyInfo
	slots []int32 // open-addressing hash of the names (fallback when the prediction misses)
	shift uint
}


type keyInfo struct {
	w0, w1 uint64 // name+`"`: word at offset 0 and at offset o1 (both masked when n < 8)
	mask   uint64 // all ones, or the low n bytes when n < 8
	o1     int    // n-8, or 0 when n < 8
	n      int    // len(name) + 1 (closing quote included)
	quoted string // name + `"`
}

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
		pad := make([]byte, len(name)+8)
		copy(pad, name)
		w := load64(pad, 0)
		if len(name) < 8 {
			w &= 1<<(8*uint(len(name))) - 1
		}
		s := keyHash(w) >> ks.shift
		for ks.slots[s] >= 0 {
			s = (s + 1) & uint64(size-1)
		}
		ks.slots[s] = int32(i)
	}
	return ks
}

func keyHash(w uint64) uint64 { return w * 0x9E3779B97F4A7C15 }

// matchAt reports whether the key starting at i (just after the opening quote) is k.
// Two loads and two compares when 16 bytes of input remain (inlined).
func (k *keyInfo) matchAt(b []byte, i int) bool {
	if k.n <= 16 && i+16 <= len(b) {
		return load64(b, i)&k.mask == k.w0 && load64(b, i+k.o1)&k.mask == k.w1
	}
	return k.matchSlow(b, i)
}

func (k *keyInfo) matchSlow(b []byte, i int) bool {
	return i+k.n <= len(b) && unsafe.String(unsafe.SliceData(b[i:]), k.n) == k.quoted
}

// Obj is the member iterator of one object; it lives on the generated function's stack.
type Obj struct {
	keys  *Keys
	next  int // predicted index of the next member
	first bool
}

// ObjStart consumes `{` (true) or `null` (false: the message stays empty).
func (d *Decoder) ObjStart(o *Obj, keys *Keys) bool {
	o.keys = keys
	o.next = 0
	o.first = true
	d.skipWS()
	if d.pos < len(d.buf) {
		switch d.buf[d.pos] {
		case '{':
			d.pos++
			return true
		case 'n':
			d.literal("null")
			return false
		}
	}
	d.fail(ErrType)
	return false
}

// Next positions the cursor at the value of the next known member and returns its index
// in keys, or -1 at `}` / on error. Unknown members are skipped. The member that follows
// the previous one in the table is tried first with two word compares, so input written in
// declaration order never scans key bytes.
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
			return -1
		}
		if !o.first {
			if c != ',' {
				d.fail(ErrSyntax)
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
			d.fail(ErrSyntax)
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
				d.fail(ErrEOF)
				return -1
			}
			i = end + 1
		}
		// `:`
		if i < len(b) && b[i] == ':' {
			i++
		} else {
			d.pos = i
			d.skipWS()
			i = d.pos
			if i >= len(b) || b[i] != ':' {
				d.fail(ErrSyntax)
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
		d.Skip()
	}
}

// lookup finds the key that starts at i, hashing its first word (cut at the closing quote
// when shorter than 8 bytes); the candidate is verified with matchAt. No scan of the key.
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

// literal consumes the exact literal s (true/false/null).
func (d *Decoder) literal(s string) {
	if d.pos+len(s) <= len(d.buf) && unsafe.String(unsafe.SliceData(d.buf[d.pos:]), len(s)) == s {
		d.pos += len(s)
		return
	}
	d.fail(ErrSyntax)
}

// Skip skips one JSON value of any type.
func (d *Decoder) Skip() {
	d.skipWS()
	if d.pos >= len(d.buf) {
		d.fail(ErrEOF)
		return
	}
	b := d.buf
	switch c := b[d.pos]; {
	case c == '"':
		end, _, ok := scanString(b, d.pos+1)
		if !ok {
			d.fail(ErrEOF)
			return
		}
		d.pos = end + 1
	case c == '{' || c == '[':
		d.skipContainer()
	case c == 't':
		d.literal("true")
	case c == 'f':
		d.literal("false")
	case c == 'n':
		d.literal("null")
	case c == '-' || (c >= '0' && c <= '9'):
		i := d.pos + 1
		for i < len(b) && isNumChar(b[i]) {
			i++
		}
		d.pos = i
	default:
		d.fail(ErrSyntax)
	}
}

func isNumChar(c byte) bool {
	return (c >= '0' && c <= '9') || c == '.' || c == '-' || c == '+' || c == 'e' || c == 'E'
}

const maxDepth = 300

func (d *Decoder) skipContainer() {
	b := d.buf
	i := d.pos
	var stack [maxDepth/64 + 1]uint64
	level := 0
	for i < len(b) {
		c := b[i]
		switch c {
		case '"':
			end, _, ok := scanString(b, i+1)
			if !ok {
				d.fail(ErrEOF)
				return
			}
			i = end + 1
			continue
		case '{', '[':
			if level >= maxDepth {
				d.fail(ErrDepth)
				return
			}
			if c == '{' {
				stack[level/64] |= 1 << (level % 64)
			} else {
				stack[level/64] &^= 1 << (level % 64)
			}
			level++
		case '}', ']':
			if level == 0 {
				d.fail(ErrSyntax)
				return
			}
			level--
			isObj := stack[level/64]>>(level%64)&1 == 1
			if isObj != (c == '}') {
				d.fail(ErrSyntax)
				return
			}
			if level == 0 {
				d.pos = i + 1
				return
			}
		}
		i++
	}
	d.fail(ErrEOF)
}


// NextKey is the variant used with a Go `switch string(key)` in generated code:
// it returns the raw key (SWAR scan, no prediction) with the cursor at the value.
func (d *Decoder) NextKey(o *Obj) ([]byte, bool) {
	b := d.buf
	i := d.pos
	if i < len(b) && b[i] <= ' ' {
		d.skipWSSlow()
		i = d.pos
	}
	if i >= len(b) {
		d.fail(ErrEOF)
		return nil, false
	}
	c := b[i]
	if c == '}' {
		d.pos = i + 1
		return nil, false
	}
	if !o.first {
		if c != ',' {
			d.fail(ErrSyntax)
			return nil, false
		}
		i++
		if i < len(b) && b[i] <= ' ' {
			d.pos = i
			d.skipWSSlow()
			i = d.pos
		}
		if i >= len(b) {
			d.fail(ErrEOF)
			return nil, false
		}
		c = b[i]
	}
	o.first = false
	if c != '"' {
		d.fail(ErrSyntax)
		return nil, false
	}
	i++
	end, _, ok := scanString(b, i)
	if !ok {
		d.fail(ErrEOF)
		return nil, false
	}
	key := b[i:end]
	i = end + 1
	if i < len(b) && b[i] == ':' {
		i++
	} else {
		d.pos = i
		d.skipWS()
		i = d.pos
		if i >= len(b) || b[i] != ':' {
			d.fail(ErrSyntax)
			return nil, false
		}
		i++
	}
	d.pos = i
	if i < len(b) && b[i] <= ' ' {
		d.skipWSSlow()
	}
	return key, true
}
