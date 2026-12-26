{{template "rs.header" .}}
{{with $m := (rsModel .).Msg}}
impl<'a> {{$m.ReaderName}}<'a> {
    /// Decodes protobuf `input` into the message, merging with what it already holds (call
    /// `reset()` first to reuse an object). Strings and bytes borrow from `input`.
    /// The input is untrusted: malformed data and nesting deeper than 100 levels return an error.
    #[inline]
    pub fn from_protobuf(&mut self, input: &'a [u8]) -> ::baohulu::Result<()> {
        pb::decode(self, input)
    }
}

impl<'a> pb::Read<'a> for {{$m.ReaderName}}<'a> {
    fn merge_pb(&mut self, r: pb::Reader<'a>, depth: u32) -> ::baohulu::Result<()> {
        pb::message(r, |r, tag| match tag {
{{- range $m.ByNumber}}
{{- if eq .Label "map"}}
{{- $tag := add (mul .Number 8) 2}}
{{- if .Pooled}}
            {{$tag}} => pb::read_map_pooled::<{{.Key.Codec}}, _, _, {{$tag}}>(r, depth, &mut self.{{.Name}}, &mut self.{{.PoolName}}),
{{- else}}
            {{$tag}} => pb::read_map::<{{.Key.Codec}}, {{.DecCodec}}, _, {{$tag}}>(r, depth, &mut self.{{.Name}}),
{{- end}}
{{- else if eq .Label "repeated"}}
{{- if .Packable}}
            {{.PackedTag}} => pb::read_packed::<{{.Codec}}>(r, &mut self.{{.Name}}),
            {{.Tag}} => pb::read_unpacked::<{{.Codec}}>(r, &mut self.{{.Name}}),
{{- else if .Pooled}}
            {{.Tag}} => pb::read_push_pooled(r, depth, &mut self.{{.Name}}, &mut self.{{.PoolName}}),
{{- else}}
            {{.Tag}} => pb::read_push::<{{.DecCodec}}>(r, depth, &mut self.{{.Name}}),
{{- end}}
{{- else if .Boxed}}
            {{.Tag}} => pb::read_boxed(r, depth, &mut self.{{.Name}}, &mut self.{{.PoolName}}),
{{- else}}
            {{.Tag}} => pb::read::<{{.DecCodec}}>(r, depth, &mut self.{{.Name}}),
{{- end}}
{{- end}}
            _ => r.skip(tag),
        })
    }
}
{{end}}
