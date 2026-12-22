{{- /*
  Protobuf 解码（FromProtobuf.cs.tpl）的安全加固子模板。
  解码输入来自网络，必须假设它是被恶意构造的。QiWa.Common.ProtobufUtils 保持简单，
  所有防护都在生成代码里完成，并尽量放在循环外、一次判断完成。
*/ -}}

{{- /*
  pbMaxDepth：嵌套 message 的最大深度。
  .NET 的栈溢出（StackOverflowException）无法 catch，进程直接退出；不限制深度时，
  几 MB 的 Next{Next{...}} 就能做到。取 100：与 Google.Protobuf 的默认值相同，
  Go 模板使用同一个值，避免同一份数据在一种语言能解、另一种语言报错。
*/ -}}
{{define "fn/pbMaxDepth"}}100{{end}}

{{- /* csPbWireType：proto 标量类型名 → 标准 wire type（0 varint、1 64bit、2 LEN、5 32bit）。枚举等非标量名返回 0。 */ -}}
{{define "fn/csPbWireType"}}{{- $name := index .Args 0 -}}{{- $wire := 0 -}}{{- if eq $name "double" "fixed64" "sfixed64" -}}{{- $wire = 1 -}}{{- else if eq $name "float" "fixed32" "sfixed32" -}}{{- $wire = 5 -}}{{- else if eq $name "string" "bytes" -}}{{- $wire = 2 -}}{{- end -}}{{return $wire}}{{end}}
