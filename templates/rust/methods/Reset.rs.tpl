{{template "rs.header" .}}
{{with $m := (rsModel .).Msg}}
impl {{$m.Name}} {
    /// Clears all fields, keeping the capacity of strings, vectors and maps.
    pub fn reset(&mut self) {
{{- range $m.Fields}}
{{- if or (ne .Label "single") (eq .Kind "string" "bytes")}}
        self.{{.Name}}.clear();
{{- else if .Boxed}}
        self.{{.Name}} = None;
{{- else if eq .Kind "message"}}
        self.{{.Name}}.reset();
{{- else}}
        self.{{.Name}} = Default::default();
{{- end}}
{{- end}}
    }
}

impl ::baohulu::Reset for {{$m.Name}} {
    #[inline]
    fn reset(&mut self) {
        {{$m.Name}}::reset(self)
    }
}

impl<'a> {{$m.ReaderName}}<'a> {
    /// Clears all fields for reuse. Maps, vectors and nested messages keep their capacity, so a
    /// reused object decodes the next input without re-allocating them; buffers of owned strings
    /// and bytes (JSON escapes, base64) go back to a per-thread pool for the next decode.
    pub fn reset(&mut self) {
{{- range $m.Fields}}
{{- if .Boxed}}
        ::baohulu::reset_boxed(&mut self.{{.Name}}, &mut self.{{.PoolName}});
{{- else if and .Pooled (eq .Label "map")}}
        ::baohulu::reset_map_pooled(&mut self.{{.Name}}, &mut self.{{.PoolName}});
{{- else if .Pooled}}
        ::baohulu::reset_vec_pooled(&mut self.{{.Name}}, &mut self.{{.PoolName}});
{{- else if and (eq .Label "repeated") (eq .Kind "string" "bytes")}}
        ::baohulu::recycle_vec(&mut self.{{.Name}});
{{- else if and (eq .Label "map") (ne .Kind "message") (or (eq .Kind "string" "bytes") (eq .Key.Kind "string"))}}
        ::baohulu::recycle_map(&mut self.{{.Name}});
{{- else if ne .Label "single"}}
        self.{{.Name}}.clear();
{{- else if eq .Kind "message"}}
        self.{{.Name}}.reset();
{{- else if eq .Kind "string" "bytes"}}
        ::baohulu::Recycle::recycle(&mut self.{{.Name}});
{{- else}}
        self.{{.Name}} = Default::default();
{{- end}}
{{- end}}
    }
}

impl<'a> ::baohulu::Reset for {{$m.ReaderName}}<'a> {
    #[inline]
    fn reset(&mut self) {
        {{$m.ReaderName}}::reset(self)
    }
}
{{end}}
