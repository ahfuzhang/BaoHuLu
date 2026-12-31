package jsonscan

import (
	"encoding/base64"
	"strings"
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

// room returns the free tail of the arena, with space for at least n bytes; take then
// hands out its first m bytes (m <= n).
func (a *Arena) room(n int) []byte {
	if cap(a.b)-len(a.b) < n {
		c := 2 * cap(a.b)
		if c < n {
			c = n
		}
		if c < 256 {
			c = 256
		}
		a.b = make([]byte, 0, c)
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
		return strings.Clone(s)
	}
	copy(a.room(len(s)), s)
	b := a.take(len(s))
	return unsafe.String(unsafe.SliceData(b), len(b))
}

// PutBytes copies b into the arena.
func (a *Arena) PutBytes(b []byte) []byte {
	if len(b) == 0 {
		return b
	}
	if a == nil {
		return append([]byte(nil), b...)
	}
	copy(a.room(len(b)), b)
	return a.take(len(b))
}

// Reserve hands out n bytes of the arena (len n, cap n).
func (a *Arena) Reserve(n int) []byte {
	if a == nil {
		return make([]byte, n)
	}
	a.room(n)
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
