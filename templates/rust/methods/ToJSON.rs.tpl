{{template "rs.header" .}}
{{with $m := (rsModel .).Msg}}
impl {{$m.Name}} {
    /// Appends the JSON encoding of the message to `buf`.
    #[inline]
    pub fn to_json(&self, buf: &mut Vec<u8>) {
        json::encode(self, buf)
    }
}

impl json::Write for {{$m.Name}} {
    fn write_json(&self, w: &mut Writer) {
        // The cursor is copied to a local for the whole body so that it stays in registers.
        w.scope(|w| {
{{- if $m.AsMap}}{{with index $m.Fields 0}}
        // @AsMap: the message is written as its map.
        json::map_body::<{{.Key.Codec}}, {{.Codec}}, _>(w, &self.{{.Name}});
{{- end}}
{{- else if $m.AsArray}}{{with index $m.Fields 0}}
        // @AsArray: the message is written as its list.
        json::list_body::<{{.Codec}}>(w, &self.{{.Name}});
{{- end}}
{{- else}}
        let start = json::begin_object(w);
{{- range $m.Fields}}
{{- if eq .Label "map"}}
        json::map::<{{.Key.Codec}}, {{.Codec}}, _>(w, b"{{.JsonKey}}", &self.{{.Name}});
{{- else if eq .Label "repeated"}}
        json::list::<{{.Codec}}>(w, b"{{.JsonKey}}", &self.{{.Name}});
{{- else if .Boxed}}
        json::msg_opt(w, b"{{.JsonKey}}", &self.{{.Name}});
{{- else if eq .Kind "message"}}
        json::msg(w, b"{{.JsonKey}}", &self.{{.Name}});
{{- else}}
        json::field::<{{.Codec}}>(w, b"{{.JsonKey}}", &self.{{.Name}});
{{- end}}
{{- end}}
        json::end_object(w, start);
{{- end}}
        })
    }
}
{{end}}
