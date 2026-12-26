{{template "rs.header" .}}
{{with .Enum}}
{{rsDocComment .Comments ""}}/// Protobuf enum `{{.FullName}}`. Open enum: values not listed below are kept as they are.
#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Hash, PartialOrd, Ord)]
#[repr(transparent)]
pub struct {{.Name}}(pub i32);

impl {{.Name}} {
{{- range .Values}}
    pub const {{.Name}}: {{$.Enum.Name}} = {{$.Enum.Name}}({{.Number}});
{{- end}}

    /// Name of the value as declared in the proto file, `None` for unknown values.
    pub fn name(self) -> Option<&'static str> {
        match self.0 {
{{- $seen := dict}}
{{- range .Values}}{{if not (has $seen (printf "%d" .Number))}}{{set $seen (printf "%d" .Number) true}}
            {{.Number}} => Some("{{.Name}}"),
{{- end}}{{end}}
            _ => None,
        }
    }
}

::baohulu::proto_enum!({{.Name}});
{{end}}
