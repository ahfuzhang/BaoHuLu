{{with model . -}}
{{/* JSON decoding: FromJSON and decodeJSON, on the single-pass reader jsonscan. */ -}}
{{template "partials/header.go.tpl" .}}

import (
	"github.com/ahfuzhang/BaoHuLu/dependencies/golang/jsonscan"
{{- if hasDecimalFields .Msg.Fields}}
	"github.com/govalues/decimal"
{{- end}}
)
{{with .Msg}}
{{- $goName := .GoName}}
{{- if not (or .AsMap .AsArray)}}
// _{{$goName}}_jsonKeys lists the JSON names in ToJSON order; a name's index is its case in decodeJSON.
var _{{$goName}}_jsonKeys = jsonscan.NewKeys(
{{- range .Fields}}
	NameOf{{$goName}}{{.Name}},
{{- end}}
)
{{end}}
// FromJSON decodes src in a single pass, without a parse tree: each value is written
// straight into its field, and strings and bytes are copied into the object's arena, so
// the decoded object does not refer to src. Members in ToJSON order are matched without
// scanning their names.
func (r *Readonly{{$goName}}) FromJSON(src []byte) error {
	r.rawBufferLen = len(src)
{{- if hasStringOrBytesFields .Fields}}
	if r.strArena == nil {
		r.strArena = jsonscan.NewArena(r.rawBufferLen)
	}
{{- end}}
	var d jsonscan.Decoder
	d.Reset(src)
	d.SetArena(r.strArena)
	r.decodeJSON(&d)
	return d.Done()
}

// decodeJSON decodes the value at the cursor into r. FromJSON calls it for the whole
// document, and the decoders of other messages call it for a nested {{$goName}}.
func (r *Readonly{{$goName}}) decodeJSON(d *jsonscan.Decoder) {
{{- if or .AsMap .AsArray}}
{{- $f := index .Fields 0}}
	if d.NotNull() {
		{{jsonDecodeCall $f}}
	}
{{- else}}
	var o jsonscan.Obj
	if !d.ObjStart(&o, _{{$goName}}_jsonKeys) {
		return
	}
	for {
		switch d.Next(&o) {
{{- range $i, $f := .Fields}}
		case {{$i}}:
			{{jsonDecodeCall $f}}
{{- end}}
		case -1:
			return
		}
	}
{{- end}}
}
{{end -}}
{{end -}}
