{{- /*
  JSON 解码：基于 QiWa.Common.Json.JsonReader（自研流式 UTF-8 读取器，无 DOM、无异常、错误“粘滞”）。
  每个字段只生成一行：标量直接调用 r.ReadXxx()，map / repeated / 递归字段调用一次 JsonDecode 的泛型 helper，
  类型差异由 codec 结构体（Int32Json、StringJson、Readonly{X}Json ...）作为泛型参数表达，由 JIT 特化并内联。
  每个 message 另外只生成两个很小的 codec 结构体，供泛型 helper 构造嵌套消息。
*/ -}}
{{define "CsJsonCodec"}}
{{- $t := .CS -}}
{{- if .IsMsg}}{{.MsgCodec}}
{{- else if .IsEnum}}global::QiWa.Common.Json.EnumJson<{{$t}}>
{{- else if eq $t "string"}}global::QiWa.Common.Json.StringJson
{{- else if eq $t "byte[]"}}global::QiWa.Common.Json.BytesJson
{{- else if eq $t "bool"}}global::QiWa.Common.Json.BoolJson
{{- else if eq $t "double"}}global::QiWa.Common.Json.DoubleJson
{{- else if eq $t "float"}}global::QiWa.Common.Json.SingleJson
{{- else if eq $t "long"}}global::QiWa.Common.Json.Int64Json
{{- else if eq $t "ulong"}}global::QiWa.Common.Json.UInt64Json
{{- else if eq $t "uint"}}global::QiWa.Common.Json.UInt32Json
{{- else}}global::QiWa.Common.Json.Int32Json
{{- end}}
{{- end}}
{{define "CsJsonRead"}}
{{- if .IsMap -}}
global::QiWa.Common.Json.JsonDecode.Map<{{.MapKeyCS}}, {{if .MapValIsMsg}}{{.WrapReadonlyMapValCS}}{{else}}{{.ReadonlyMapValCS}}{{end}}, {{template "CsJsonCodec" (dict "CS" .MapKeyCS "IsMsg" false "IsEnum" false)}}, {{template "CsJsonCodec" (dict "CS" .ReadonlyMapValCS "IsMsg" .MapValIsMsg "IsEnum" .MapValIsEnum "MsgCodec" (concat .WrapReadonlyMapValCS "Json"))}}>(ref r, depth, ref {{.Name}})
{{- else if .IsRepeated -}}
global::QiWa.Common.Json.JsonDecode.List<{{.ReadonlyElemTypeCS}}, {{template "CsJsonCodec" (dict "CS" .ElemTypeCS "IsMsg" .ElemIsMsg "IsEnum" .IsEnum "MsgCodec" (concat .ReadonlyElemTypeCS "Json"))}}>(ref r, depth, ref {{.Name}})
{{- else if .UseDirectWrapper -}}
global::QiWa.Common.Json.JsonDecode.Boxed<{{.EffReadonlyType}}, {{.EffReadonlyType}}Json>(ref r, depth, ref {{.Name}})
{{- else if .IsMsg -}}
{{.Name}}.MergeJson(ref r, depth + 1)
{{- else if .IsDecimal -}}
{{.Name}} = global::QiWa.Common.Json.JsonDecode.Decimal(ref r, {{.DecimalRound}})
{{- else if .IsEnum -}}
{{.Name}} = ({{.ElemTypeCS}})r.ReadInt32()
{{- else if .IsString -}}
{{.Name}} = r.ReadString()
{{- else if .IsBytes -}}
{{.Name}} = r.ReadBytes()
{{- else if .IsBool -}}
{{.Name}} = r.ReadBool()
{{- else if eq .ElemTypeCS "double" -}}
{{.Name}} = r.ReadDouble()
{{- else if eq .ElemTypeCS "float" -}}
{{.Name}} = r.ReadSingle()
{{- else if eq .ElemTypeCS "long" -}}
{{.Name}} = r.ReadInt64()
{{- else if eq .ElemTypeCS "ulong" -}}
{{.Name}} = r.ReadUInt64()
{{- else if eq .ElemTypeCS "uint" -}}
{{.Name}} = r.ReadUInt32()
{{- else -}}
{{.Name}} = r.ReadInt32()
{{- end -}}
{{- end}}
{{with csModel .}}
{{template "CsFileHeader" .}}
{{with .Msg}}
{{- $goName := .GoName}}
public partial struct Readonly{{$goName}} : global::QiWa.Common.Json.IJsonMessage
{
    /// <summary>
    /// Decodes a UTF-8 JSON document into this message, merging with what it already holds
    /// (call <c>Reset()</c> first to reuse an object). Errors are returned, never thrown.
    /// </summary>
    public Error FromJSON(ReadOnlySpan<byte> text)
    {
        var r = new global::QiWa.Common.Json.JsonReader(text);
        MergeJson(ref r, 0);
        return r.Finish();
    }

    /// <summary>Merges a JSON value at nesting <paramref name="depth"/> into this message (nested messages).</summary>
    public void MergeJson(ref global::QiWa.Common.Json.JsonReader r, int depth)
    {
{{- if or .AsArray .AsMap}}
{{- $f := index .Fields 0}}
        // @{{if .AsMap}}AsMap{{else}}AsArray{{end}}: the JSON value is the field itself.
        {{template "CsJsonRead" $f}};
{{- else}}
        if (!r.BeginObject(depth))
        {
            return;
        }
        bool first = true;
        while (r.NextMember(ref first, out ReadOnlySpan<byte> key))
        {
{{- range .Fields}}
            if (key.SequenceEqual("{{.JsonName}}"u8))
            {
                {{template "CsJsonRead" .}};
                continue;
            }
{{- end}}
            r.SkipValue();
        }
{{- end}}
    }
}

/// <summary>JSON codec of <see cref="Readonly{{$goName}}"/> for the generic map/list helpers.</summary>
public struct Readonly{{$goName}}Json : global::QiWa.Common.Json.IJsonValue<Readonly{{$goName}}>
{
    /// <inheritdoc/>
    public static Readonly{{$goName}} Read(ref global::QiWa.Common.Json.JsonReader r, int depth)
    {
        Readonly{{$goName}} value = default;
        value.MergeJson(ref r, depth + 1);
        return value;
    }
}

/// <summary>JSON codec of <see cref="Readonly{{$goName}}Wrapper"/> (map values, recursive fields).</summary>
public struct Readonly{{$goName}}WrapperJson : global::QiWa.Common.Json.IJsonValue<Readonly{{$goName}}Wrapper>, global::QiWa.Common.Json.IJsonMerge<Readonly{{$goName}}Wrapper>
{
    /// <inheritdoc/>
    public static Readonly{{$goName}}Wrapper Read(ref global::QiWa.Common.Json.JsonReader r, int depth)
    {
        var box = new Readonly{{$goName}}Wrapper();
        box.Value.MergeJson(ref r, depth + 1);
        return box;
    }

    /// <inheritdoc/>
    public static void Merge(ref global::QiWa.Common.Json.JsonReader r, int depth, ref Readonly{{$goName}}Wrapper box)
    {
        box ??= new Readonly{{$goName}}Wrapper();
        box.Value.MergeJson(ref r, depth + 1);
    }
}
{{end}}{{end}}
