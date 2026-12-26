{{template "rs.header" .}}
{{with $m := (rsModel .).Msg}}
{{rsDocComment $m.Comments ""}}/// Writer type of `{{$.Message.FullName}}`: build it and call `to_protobuf()` / `to_json()`.
#[derive(Debug, Clone, Default, PartialEq)]
pub struct {{$m.Name}} {
{{- range $m.Fields}}
{{rsDocComment .Comments "    "}}    pub {{.Name}}: {{.Writer}},
{{- end}}
}

{{rsDocComment $m.Comments ""}}/// Read-only type of `{{$.Message.FullName}}`: filled by `from_protobuf()` / `from_json()`.
/// Strings and bytes borrow from the input (`'a`). Call `reset()` to reuse the object: it keeps the
/// capacity of maps, vectors and nested messages.
#[derive(Debug, Clone, Default)]
pub struct {{$m.ReaderName}}<'a> {
{{- range $m.Fields}}
{{rsDocComment .Comments "    "}}    pub {{.Name}}: {{.Reader}},
{{- end}}
{{- range $m.Fields}}{{if .PoolType}}
    #[doc(hidden)]
    pub(super) {{.PoolName}}: {{.PoolType}},
{{- end}}{{end}}
    #[doc(hidden)]
    pub(super) _input: ::core::marker::PhantomData<&'a [u8]>,
}
{{end}}
