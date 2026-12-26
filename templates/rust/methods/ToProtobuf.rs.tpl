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
    // Inlined into `pb::encode` (top level, cursor in a local) and into `write_pb` (nested messages).
    // Every field is checked first; zero numbers, false, empty strings / bytes / lists / maps and
    // absent (None) messages are not written.
    #[inline(always)]
    fn write_fields(&self, w: &mut Writer) {
{{- range $m.PbGroups}}
{{- if has . "Run"}}
        // Scalar fields {{.First}}..={{.Last}}: one capacity check for at most {{.Max}} bytes.
        let mut s = pb::scalars::<{{.Max}}>(w);
{{- range .Run}}
        if {{rsIsSet .}} {
            s.put::<{{.Codec}}, {{.Tag}}>(self.{{.Name}});
        }
{{- end}}
{{- else}}{{with .Field}}
{{- if .Boxed}}
        if let Some(v) = self.{{.Name}}.as_deref() {
            pb::put_msg::<_, {{.Tag}}>(w, v);
        }
{{- else if and (eq .Label "single") (eq .Kind "message")}}
        // Message stored inline: omitted when it encodes to nothing (like Go).
        pb::put_msg_nonempty::<_, {{.Tag}}>(w, &self.{{.Name}});
{{- else}}
        if {{rsIsSet .}} {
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
{{- else if eq .Kind "string"}}
            pb::put_str::<{{.Tag}}>(w, &self.{{.Name}});
{{- else if eq .Kind "bytes"}}
            pb::put_bytes::<{{.Tag}}>(w, &self.{{.Name}});
{{- else}}
            pb::put::<{{.Codec}}, {{.Tag}}>(w, self.{{.Name}});
{{- end}}
        }
{{- end}}
{{- end}}{{end}}
{{- end}}
    }
}
{{end}}
