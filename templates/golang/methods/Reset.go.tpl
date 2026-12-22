{{with model . -}}
{{/* Reset for both the writable and Readonly types lives in this one file. */ -}}
{{template "partials/header.go.tpl" .}}
{{if hasDecimalFields .Msg.Fields}}
import "github.com/govalues/decimal"
{{end}}
{{- with .Msg}}
{{- $goName := .GoName}}
func (m *{{$goName}}) Reset() {
	clear(m.arena) // pointer might be cause not GC correctly, so must use memset(0) to dereference
	m.arena = m.arena[:0]
{{- range .Fields}}
{{- if .Map}}
	clear(m.{{.Name}})
{{- else if .Repeated}}
	m.{{.Name}} = m.{{.Name}}[:0]
{{- else if .IsMsg}}
{{- if .IsRecursive}}
	m.{{.Name}} = nil
{{- else}}
	m.{{.Name}}.Reset()
{{- end}}
{{- else if isSliceType .GoType}}
	m.{{.Name}} = m.{{.Name}}[:0]
{{- else if .IsDecimal}}
	m.{{.Name}} = decimal.Decimal{}
{{- else}}
	m.{{.Name}} = {{zeroVal .GoType}}
{{- end}}
{{- end}}
	/*
		Risk of misuse: After calling `Reset()`, the data in objects referencing the value portion of
		a map, as well as members of array types, might be set to \0. If you want this to persist,
		be sure to use the `Clone()` method to copy them before calling `Reset()`.

		Reference to string and bytes types is safe, as these types are copied during decoding.
	*/
}

func (r *Readonly{{$goName}}) Reset() {
	r.rawBufferLen = 0
	r.parser.Reset()
{{- range .Fields}}
{{- if .Map}}
	clear(r.{{.Name}})
{{- if (mapValIsMsg .MapVal)}}
	clear(r._{{.Name}}Arr)
	r._{{.Name}}Arr = r._{{.Name}}Arr[:0]
{{- end}}
{{- else if .Repeated}}
	r.{{.Name}} = r.{{.Name}}[:0]
{{- else if .IsMsg}}
{{- if .IsRecursive}}
	r._has{{.Name}} = false
	if r.{{.Name}} != nil {
		r.{{.Name}}.Reset()
	}
{{- else}}
	r.{{.Name}}.Reset()
{{- end}}
{{- else if isSliceType .ReaderType}}
	r.{{.Name}} = r.{{.Name}}[:0]
{{- else if .IsDecimal}}
	r.{{.Name}} = decimal.Decimal{}
{{- else}}
	r.{{.Name}} = {{readerZero .ReaderType}}
{{- end}}
{{- end}}
	r.strArena = nil // Make the object no longer referenced, and let the GC manage its lifecycle.
}
{{end -}}
{{end -}}
