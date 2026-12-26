{{template "rs.header" .}}
{{with $m := (rsModel .).Msg}}
impl<'a> {{$m.ReaderName}}<'a> {
    /// Decodes the JSON document `input` into the message, merging with what it already holds
    /// (call `reset()` first to reuse an object). Strings without escapes borrow from `input`.
    #[inline]
    pub fn from_json(&mut self, input: &'a [u8]) -> ::baohulu::Result<()> {
        json::decode(self, input)
    }
}


impl<'a> json::Read<'a> for {{$m.ReaderName}}<'a> {
    fn merge_json(&mut self, r: &mut json::Reader<'a>, depth: u32) -> ::baohulu::Result<()> {
{{- if or $m.AsMap $m.AsArray}}
        // @{{if $m.AsMap}}AsMap{{else}}AsArray{{end}}: the JSON value is the field itself.
        {{template "rs.json.read" index $m.Fields 0}}
{{- else}}
        json::object(r, |r, key| {
{{- range $m.Fields}}
            if json::key_is(key, b"{{.JsonName}}") {
                return {{template "rs.json.read" .}};
            }
{{- end}}
            r.skip_value(depth)
        })
{{- end}}
    }
}
{{end}}
{{define "rs.json.read"}}
{{- if eq .Label "map"}}
{{- if .Pooled}}json::read_map_pooled::<{{.Key.Codec}}, _, _>(r, depth, &mut self.{{.Name}}, &mut self.{{.PoolName}})
{{- else}}json::read_map::<{{.Key.Codec}}, {{.DecCodec}}, _>(r, depth, &mut self.{{.Name}})
{{- end}}
{{- else if eq .Label "repeated"}}
{{- if .Pooled}}json::read_list_pooled(r, depth, &mut self.{{.Name}}, &mut self.{{.PoolName}})
{{- else}}json::read_list::<{{.DecCodec}}>(r, depth, &mut self.{{.Name}})
{{- end}}
{{- else if .Boxed}}json::read_boxed(r, depth, &mut self.{{.Name}}, &mut self.{{.PoolName}})
{{- else}}json::read::<{{.DecCodec}}>(r, depth, &mut self.{{.Name}})
{{- end}}
{{- end}}
