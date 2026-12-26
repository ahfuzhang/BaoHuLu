{{- /*
  测试与 benchmark 共用的样本构造：每个 message 一个 sample_xxx() 函数（测试代码，不是编解码代码）。
  参数 dict "Model" rsSchemaModel "Message" schema message "N" 每个 map/repeated 的元素个数。
  环上的 message 字段（递归）用默认值，避免无限递归。
*/ -}}
{{define "rs.sample.scalar"}}
{{- $t := .RawName -}}
{{- if eq $t "double"}}1.5f64{{else if eq $t "float"}}2.5f32{{else if eq $t "int32"}}-3i32{{else if eq $t "int64"}}-(1i64 << 60){{else if eq $t "uint32"}}4u32{{else if eq $t "uint64"}}(1u64 << 60){{else if eq $t "sint32"}}-5i32{{else if eq $t "sint64"}}-6i64{{else if eq $t "fixed32"}}7u32{{else if eq $t "fixed64"}}8u64{{else if eq $t "sfixed32"}}-9i32{{else if eq $t "sfixed64"}}-10i64{{else if eq $t "bool"}}true{{else if eq $t "string"}}String::from("s \"q\" \\ \n\u{1} é😀"){{else if eq $t "bytes"}}vec![0u8, 1, 2, 255]{{end}}
{{- end}}

{{- /* map key built from the loop index `i` (usize). */ -}}
{{define "rs.sample.key"}}
{{- $t := .RawName -}}
{{- if eq $t "string"}}format!("k\"{i}"){{else if eq $t "bool"}}(i % 2 == 0){{else if eq $t "int32" "sint32" "sfixed32"}}(i as i32 - 1){{else if eq $t "int64" "sint64" "sfixed64"}}(i as i64 - 1){{else if eq $t "uint32" "fixed32"}}(i as u32){{else}}(i as u64){{end}}
{{- end}}

{{define "rs.sample.value"}}
{{- $f := .Field -}}{{- $ref := .Ref -}}
{{- if eq $ref.Kind "scalar"}}{{template "rs.sample.scalar" $ref}}
{{- else if eq $ref.Kind "enum"}}{{$v := 0}}{{range $ref.Enum.Values}}{{if and (eq $v 0) (ne .Number 0)}}{{$v = .Number}}{{end}}{{end}}{{$ref.Enum.Name}}({{$v}})
{{- else if $f.InCycle}}{{$ref.Message.Name}}::default()
{{- else}}sample_{{snakeCase $ref.Message.Name}}()
{{- end}}
{{- end}}

{{define "rs.sample.fns"}}
{{- $model := .Model -}}{{- $n := .N -}}
{{- range .Schema.Messages}}{{if .Generate}}{{$m := get $model.Messages .ID}}
fn sample_{{snakeCase $m.Name}}() -> {{$m.Name}} {
    {{$m.Name}} {
{{- range $m.Fields}}
{{- if eq .Label "map"}}
        {{.Name}}: (0..{{$n}}usize).map(|i| ({{template "rs.sample.key" .KeyRef}}, {{template "rs.sample.value" (dict "Field" . "Ref" .TypeRef)}})).collect(),
{{- else if eq .Label "repeated"}}
        {{.Name}}: (0..{{$n}}usize).map(|_| {{template "rs.sample.value" (dict "Field" . "Ref" .TypeRef)}}).collect(),
{{- else if .Boxed}}
        {{.Name}}: Some(Box::new({{.Value.Type}}::default())),
{{- else}}
        {{.Name}}: {{template "rs.sample.value" (dict "Field" . "Ref" .TypeRef)}},
{{- end}}
{{- end}}
    }
}
{{end}}{{end}}
{{- end}}
