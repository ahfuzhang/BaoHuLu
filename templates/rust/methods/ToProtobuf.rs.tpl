{{template "rs.header" .}}
{{with $m := (rsModel .).Msg}}
impl {{$m.Name}} {
    /// Appends the protobuf encoding of the message to `buf`.
    #[inline]
    pub fn to_protobuf(&self, buf: &mut Vec<u8>) {
        pb::encode(self, buf)
    }
}

impl pb::Write for {{$m.Name}} {
    fn write_pb(&self, w: &mut Writer) {
        // The cursor is copied to a local for the whole body so that it stays in registers.
        w.scope(|w| {
{{- range $m.PbGroups}}
{{- if has . "Run"}}
            pb::put_scalars(w, (
{{- range .Run}}
                pb::F::<{{.Codec}}, {{.Tag}}>(self.{{.Name}}),
{{- end}}
            ));
{{- else}}{{with .Field}}
{{- if eq .Label "map"}}
            pb::put_map::<{{.Key.Codec}}, {{.Codec}}, _, {{add (mul .Number 8) 2}}>(w, &self.{{.Name}});
{{- else if eq .Label "repeated"}}
{{- if .Packable}}
            pb::put_packed::<{{.Codec}}, {{.PackedTag}}>(w, &self.{{.Name}});
{{- else if eq .Kind "message"}}
            pb::put_repeated_msg::<_, {{.Tag}}>(w, &self.{{.Name}});
{{- else}}
            pb::put_repeated_bytes::<_, {{.Tag}}>(w, &self.{{.Name}});
{{- end}}
{{- else if .Boxed}}
            pb::put_msg_opt::<_, {{.Tag}}>(w, &self.{{.Name}});
{{- else if eq .Kind "message"}}
            pb::put_msg::<_, {{.Tag}}>(w, &self.{{.Name}});
{{- else if eq .Kind "string"}}
            pb::put_str::<{{.Tag}}>(w, &self.{{.Name}});
{{- else if eq .Kind "bytes"}}
            pb::put_bytes::<{{.Tag}}>(w, &self.{{.Name}});
{{- end}}
{{- end}}{{end}}
{{- end}}
        })
    }
}
{{end}}
