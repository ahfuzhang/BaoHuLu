{{with model . -}}
{{/* A single enum: type declaration and all enum values. */ -}}
{{template "partials/header.go.tpl" .}}
{{with .Enum}}
type {{.Name}} int32
{{$enumName := .Name}}
{{- $enumMaxLen := maxEnumValLen .Values}}
const (
{{- range .Values}}
	{{padRight (enumValueGoName .Name) $enumMaxLen}} {{$enumName}} = {{.Number}}
{{- end}}
)
{{end -}}
{{end -}}
