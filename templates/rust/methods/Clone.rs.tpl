{{template "rs.header" .}}
{{with $m := (rsModel .).Msg}}
impl<'a> {{$m.ReaderName}}<'a> {
    /// Copies the decoded message into an owned writer value (e.g. to modify and re-encode it, or
    /// to keep it after the input buffer is gone).
    pub fn to_message(&self) -> {{$m.Name}} {
        {{$m.Name}} {
{{- range $m.Fields}}
            {{.Name}}: ::baohulu::IntoOwned::into_owned_value(&self.{{.Name}}),
{{- end}}
        }
    }
}

impl<'a> ::baohulu::IntoOwned for {{$m.ReaderName}}<'a> {
    type Owned = {{$m.Name}};
    #[inline]
    fn into_owned_value(&self) -> {{$m.Name}} {
        self.to_message()
    }
}
{{end}}
