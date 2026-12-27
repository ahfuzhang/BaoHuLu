package fastjson

import "testing"

// Generated code parses messages without string or bytes fields with a nil arena; unescaping
// a string there (a quoted number such as "1\n" or "1") used to dereference nil.
func TestNilArenaUnescape(t *testing.T) {
	var p Parser
	v, err := p.Parse(`{"a":"12","b":"x\ny","c":"plain"}`, nil)
	if err != nil {
		t.Fatal(err)
	}
	obj, err := v.Object()
	if err != nil {
		t.Fatal(err)
	}
	members := map[string]*Value{}
	obj.Visit(func(k []byte, v *Value) bool {
		members[string(k)] = v
		return true
	}, &p, true)
	a := members["a"]
	if a.Type(&p) != TypeString {
		t.Fatalf("a: type %s", a.Type(&p))
	}
	if b, err := a.StringBytes(); err != nil || string(b) != "12" {
		t.Fatalf("a: %q %v", b, err)
	}
	if s, err := members["b"].UnescapeString(&p); err != nil || s != "x\ny" {
		t.Fatalf("b: %q %v", s, err)
	}
	if s, err := members["c"].UnescapeString(&p); err != nil || s != "plain" {
		t.Fatalf("c: %q %v", s, err)
	}
}

func TestNilArena(t *testing.T) {
	var a *Arena
	src := []byte("abc")
	b := a.PutBytes(src)
	src[0] = 'x'
	if string(b) != "abc" {
		t.Fatalf("PutBytes: %q", b)
	}
	if s := a.PutString("def"); s != "def" {
		t.Fatalf("PutString: %q", s)
	}
	if r := a.Reserve(4); len(r) != 4 {
		t.Fatalf("Reserve: len %d", len(r))
	}
	if a.PutString("") != "" || len(a.PutBytes(nil)) != 0 {
		t.Fatal("empty input")
	}
}
