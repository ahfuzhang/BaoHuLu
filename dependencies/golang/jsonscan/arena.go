package jsonscan

import (
	"encoding/base64"
	"unsafe"
)

// Arena owns the bytes of the strings and byte slices decoded for one Readonly object
// (moved here from the former fastjson package): n strings cost one allocation instead of
// n, and nothing decoded points into the input, so the input buffer can be reused or
// cleared as soon as decoding returns.
//
// FromJSON sizes the arena to the input. A string or a base64 value never decodes to more
// bytes than it takes in the JSON text, so one decode never needs a second buffer.
//
// Memory handed out is never moved or reused: when the arena is full it starts a new
// buffer and leaves the old one to the strings that point into it. Every slice handed out
// has cap == len, so appending to it never writes into the arena.
//
// A nil *Arena is valid: its methods then allocate on the heap.
type Arena struct {
	b []byte
}

// NewArena returns an arena with room for the given number of bytes.
func NewArena(bytes int) *Arena {
	return &Arena{b: make([]byte, 0, bytes)}
}

// grow starts a new buffer with room for at least n bytes; the old one stays with the
// values that point into it. It is kept out of the callers so that PutString, PutBytes and
// Reserve stay small enough to inline (FromProtobuf calls them for every string).
func (a *Arena) grow(n int) {
	a.b = make([]byte, 0, max(2*cap(a.b), n, 256))
}

// room returns the free tail of the arena, with space for at least n bytes; take then
// hands out its first m bytes (m <= n).
func (a *Arena) room(n int) []byte {
	if cap(a.b)-len(a.b) < n {
		a.grow(n)
	}
	return a.b[len(a.b):cap(a.b)]
}

func (a *Arena) take(m int) []byte {
	start := len(a.b)
	a.b = a.b[:start+m]
	return a.b[start : start+m : start+m]
}

// PutString copies s into the arena.
func (a *Arena) PutString(s string) string {
	if len(s) == 0 {
		return ""
	}
	if a == nil {
		a = &Arena{} // a heap copy, through the same path (a call here would not inline)
	}
	if cap(a.b)-len(a.b) < len(s) {
		a.grow(len(s))
	}
	// Only the length of a.b changes (no pointer store, so no write barrier), as in take.
	start := len(a.b)
	a.b = a.b[:start+len(s)]
	copy(a.b[start:], s)
	return unsafe.String(unsafe.SliceData(a.b[start:]), len(s))
}

// PutBytes copies b into the arena.
func (a *Arena) PutBytes(b []byte) []byte {
	if len(b) == 0 {
		return b
	}
	if a == nil {
		return append([]byte(nil), b...)
	}
	if cap(a.b)-len(a.b) < len(b) {
		a.grow(len(b))
	}
	start := len(a.b)
	a.b = a.b[:start+len(b)]
	copy(a.b[start:], b)
	return a.b[start:len(a.b):len(a.b)]
}

// Reserve hands out n bytes of the arena (len n, cap n).
func (a *Arena) Reserve(n int) []byte {
	if a == nil {
		return make([]byte, n)
	}
	if cap(a.b)-len(a.b) < n {
		a.grow(n)
	}
	return a.take(n)
}

// putUnescaped writes the decoded value of a string body that scanString accepted.
// Decoding never makes a body longer (an escape of 2 or 6 bytes decodes to at most 3
// bytes, a pair of 12 bytes to 4), so it is written in place in the free tail.
func (a *Arena) putUnescaped(body []byte) string {
	if a == nil {
		return b2s(unescapeTo(make([]byte, 0, len(body)), body))
	}
	out := unescapeTo(a.room(len(body))[:0], body)
	b := a.take(len(out))
	return unsafe.String(unsafe.SliceData(b), len(b))
}

// putBase64 decodes the text of a bytes value into the arena (see base64For).
func (a *Arena) putBase64(text []byte) ([]byte, bool) {
	enc := base64For(text)
	if enc == nil {
		return nil, false
	}
	n := enc.DecodedLen(len(text))
	if a == nil {
		buf := make([]byte, n)
		m, err := enc.Decode(buf, text)
		return buf[:m:m], err == nil
	}
	m, err := enc.Decode(a.room(n)[:n], text)
	if err != nil {
		return nil, false
	}
	return a.take(m), true
}

var (
	b64Std    = base64.StdEncoding.Strict()
	b64URL    = base64.URLEncoding.Strict()
	b64RawStd = base64.RawStdEncoding.Strict()
	b64RawURL = base64.RawURLEncoding.Strict()
)

// base64For picks the encoding of a bytes value as the protobuf JSON mapping allows:
// standard or URL-safe alphabet, with or without padding (the choice protojson makes:
// URL-safe when the text has '-' or '_', unpadded when its length is not a multiple of 4).
// The decoders are strict (the unused bits of the last group must be zero), and line
// breaks, which encoding/base64 skips, are rejected here: they are not base64. It returns
// nil for text with a line break.
func base64For(text []byte) *base64.Encoding {
	url := false
	for _, c := range text {
		switch c {
		case '-', '_':
			url = true
		case '\r', '\n':
			return nil
		}
	}
	switch {
	case url && len(text)%4 != 0:
		return b64RawURL
	case url:
		return b64URL
	case len(text)%4 != 0:
		return b64RawStd
	}
	return b64Std
}
