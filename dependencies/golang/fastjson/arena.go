package fastjson

import "unsafe"

// Arena is a byte buffer that owns the strings and bytes decoded for one Readonly object.
//
// A nil *Arena is valid: its methods then copy to the heap. Generated code passes a nil arena
// for messages without string or bytes fields, and the parser still needs memory when it
// unescapes a string, such as a quoted number written as "1\n".
type Arena struct {
	b []byte
}

func NewArena(bytes int) *Arena {
	return &Arena{
		b: make([]byte, 0, bytes),
	}
}

func (a *Arena) PutString(s string) string {
	if s == "" {
		return ""
	}
	if a == nil {
		a = &Arena{} // the append below copies s to the heap
	}
	start := len(a.b)
	if cap(a.b) < len(a.b)+len(s) {
		a.b = append(a.b, s...)
	} else {
		a.b = a.b[:start+len(s)]
	}
	buf := a.b[start : start+len(s)]
	copy(buf, s)
	return unsafe.String(unsafe.SliceData(buf), len(s))
}

func (a *Arena) PutBytes(bytes []byte) []byte {
	if len(bytes) == 0 {
		return bytes
	}
	if a == nil {
		a = &Arena{} // the append below copies bytes to the heap
	}
	start := len(a.b)
	if cap(a.b) < len(a.b)+len(bytes) {
		a.b = append(a.b, bytes...)
	} else {
		a.b = a.b[:start+len(bytes)]
	}
	buf := a.b[start : start+len(bytes)]
	copy(buf, bytes)
	return buf
}

func (a *Arena) Reserve(n int) []byte {
	if a == nil {
		return make([]byte, n)
	}
	start := len(a.b)
	if cap(a.b) < len(a.b)+n {
		temp := make([]byte, len(a.b)+n, (len(a.b)+n)*2)
		copy(temp, a.b)
		a.b = temp
	} else {
		a.b = a.b[:start+n]
	}
	return a.b[start : start+n]
}
