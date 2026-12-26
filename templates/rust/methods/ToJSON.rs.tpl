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
            // Every field is checked first; zero numbers, false, empty strings / bytes / lists / maps
            // and absent (None) messages are not written.
            let start = json::begin_object(w);
{{- range $m.Fields}}
{{- $v := printf "self.%s" .Name}}
{{- if .Boxed}}
            if let Some(v) = {{$v}}.as_deref() {
                json::msg(w, b"{{.JsonKey}}", v);
            }
{{- else if and (eq .Label "single") (eq .Kind "message")}}
            // Message stored inline: always written (like Go).
            json::msg(w, b"{{.JsonKey}}", &{{$v}});
{{- else}}
{{- $set := printf "!%s.is_empty()" $v}}
{{- if and (eq .Label "single") (eq .Kind "enum")}}{{$set = printf "%s.0 != 0" $v}}
{{- else if and (eq .Label "single") (eq .Kind "scalar")}}
{{- if eq .Value.Type "bool"}}{{$set = $v}}
{{- else if eq .Value.Type "f64" "f32"}}{{$set = printf "%s != 0.0" $v}}
{{- else}}{{$set = printf "%s != 0" $v}}
{{- end}}
{{- end}}
            if {{$set}} {
{{- if eq .Label "map"}}
                json::map::<{{.Key.Codec}}, {{.Codec}}, _>(w, b"{{.JsonKey}}", &{{$v}});
{{- else if eq .Label "repeated"}}
                json::list::<{{.Codec}}>(w, b"{{.JsonKey}}", &{{$v}});
{{- else}}
                json::field::<{{.Codec}}>(w, b"{{.JsonKey}}", &{{$v}});
{{- end}}
            }
{{- end}}
{{- end}}
            json::end_object(w, start);
{{- end}}
        })
    }
}
{{end}}
