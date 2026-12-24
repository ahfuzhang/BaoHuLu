{{- /*
  ToJSON 的容量预留策略（先预留，后写入；写入时使用 AppendNoCheck，不再逐次检查容量）：
  - 字段名在生成时拼成一个常量：,"key": （带前导逗号、引号和冒号），一次 AppendNoCheck 写完，
    不再是 '"' / key / '":' 三次 Append。
  - 每个字段都以 ',' 开头；方法开始时记下起始位置，结束时如果写了字段就把第一个 ',' 改成 '{'，
    否则写 "{}"。这样不需要逐字段判断 _first。map entry 也用同样的办法。
  - _scalarMax：所有定长标量字段（bool/enum/整数/浮点/decimal）最多能写的字节数之和（字段名常量 + 值的最大长度：
    整数 20、带引号的 64 位整数 22、浮点 64、true 4），再加上 "{}" 的 2 字节，生成时就是常量。
    方法入口 Extend(_scalarMax) 一次，之后标量字段都不需要再检查容量。
  - 变长字段（string/bytes/message/repeated/map）先 Extend 本段需要的字节数再写，结束时 Extend(_scalarMax + 结尾字节数)。
    不变式：在两个字段之间，剩余空间 >= 尚未写入的标量字段和 '}' 所需的空间。
  - 字符串转义、嵌套 message 的 ToJSON 会自己预留空间；bytes 直接用 Base64.EncodeToUtf8 编码到缓冲区里，不再生成临时字符串。
  - AppendNoCheck 只是去掉 Extend，CLR 的数组边界检查仍然有效，预留不足时不会写坏内存。
    注意：数字的 AppendNoCheck 在空间不足时返回 Error 而不是抛异常，所以每个数字之前预留的长度必须 >= 它的最大长度。
*/ -}}

{{- /* CsJsonRepeatedItems：写 repeated 字段 .F 的元素（调用前已写入 '['，且列表非空），结尾的 ']' 由调用方写。 */ -}}
{{- define "CsJsonRepeatedItems"}}
{{- $f := .F}}{{$n := $f.Name}}
            for (int _i{{$n}} = 0; _i{{$n}} < {{$n}}.Count; _i{{$n}}++)
            {
                var _re{{$n}} = {{$n}}[_i{{$n}}];
{{- if $f.ElemIsMsg}}
                if (_i{{$n}} > 0) buf.Append((byte)',');
                _re{{$n}}.ToJSON(ref buf);
{{- else if $f.IsString}}
                buf.Extend(2);
                if (_i{{$n}} > 0) buf.AppendNoCheck((byte)',');
                buf.AppendNoCheck((byte)'"');
                buf.AppendAsJsonEscapedString(_re{{$n}});
                buf.Append((byte)'"');
{{- else if $f.IsBytes}}
                int _b64{{$n}} = _re{{$n}} == null ? 0 : Base64.GetMaxEncodedToUtf8Length(_re{{$n}}.Length);
                buf.Extend(3 + _b64{{$n}}); // ',' + '"' + base64 + '"'
                if (_i{{$n}} > 0) buf.AppendNoCheck((byte)',');
                buf.AppendNoCheck((byte)'"');
                Base64.EncodeToUtf8(_re{{$n}}, buf.Data.AsSpan(buf.Length), out _, out int _w{{$n}});
                buf.Length += _w{{$n}};
                buf.AppendNoCheck((byte)'"');
{{- else}}
{{- $v := printf "(long)_re%s" $n}}{{$q := false}}{{$max := 20}}
{{- if $f.IsBool}}{{$v = printf "_re%s" $n}}{{$max = 5}}
{{- else if $f.IsFixed64}}{{$q = true}}
{{- else if eq $f.ElemTypeCS "double"}}{{$v = printf "_re%s" $n}}{{$max = 64}}
{{- else if eq $f.ElemTypeCS "float"}}{{$v = printf "(double)_re%s" $n}}{{$max = 64}}
{{- else if eq $f.ElemTypeCS "long" "ulong"}}{{$v = printf "_re%s" $n}}{{$q = true}}
{{- end}}
{{- if $q}}{{$max = add $max 2}}{{end}}
                buf.Extend({{add $max 1}}); // ',' + value
                if (_i{{$n}} > 0) buf.AppendNoCheck((byte)',');
{{- if $q}}
                buf.AppendNoCheck((byte)'"'); buf.AppendNoCheck({{$v}}); buf.AppendNoCheck((byte)'"');
{{- else}}
                buf.AppendNoCheck({{$v}});
{{- end}}
{{- end}}
            }
{{- end}}

{{- /* CsJsonMapEntries：写 map 字段 .F 的 entry，每个 entry 以 ',' 开头（调用方结束时把第一个 ',' 改成 '{'）。 */ -}}
{{- define "CsJsonMapEntries"}}
{{- $f := .F}}{{$n := $f.Name}}
{{- /* $kmax：非 string key 部分 ,"key 的最大长度；string key 单独预留。 */ -}}
{{- $kmax := 0}}
{{- if eq $f.MapKeyCS "string"}}
{{- else if eq $f.MapKeyCS "bool"}}{{$kmax = 7}}
{{- else}}{{$kmax = 22}}
{{- end}}
            foreach (var _kv{{$n}} in {{$n}})
            {
{{- if eq $f.MapKeyCS "string"}}
                if (_kv{{$n}}.Key == null) continue;
                buf.Extend(2);
                buf.AppendNoCheck(",\""u8);
                buf.AppendAsJsonEscapedString(_kv{{$n}}.Key);
{{- end}}
{{- $key := ""}}{{$kc := ""}}
{{- if eq $f.MapKeyCS "string"}}
{{- else if eq $f.MapKeyCS "bool"}}{{$kc = "key + "}}{{$key = printf "buf.AppendNoCheck(_kv%s.Key ? \",\\\"true\"u8 : \",\\\"false\"u8);" $n}}
{{- else}}{{$kc = "key + "}}{{$key = printf "buf.AppendNoCheck(\",\\\"\"u8); buf.AppendNoCheck((long)_kv%s.Key);" $n}}
{{- end}}
{{- if $f.MapValIsMsg}}
                buf.Extend({{add $kmax 6}}); // {{$kc}}"\":null"
{{- if $key}}
                {{$key}}
{{- end}}
                if (_kv{{$n}}.Value == null) buf.AppendNoCheck("\":null"u8);
                else { buf.AppendNoCheck("\":"u8); _kv{{$n}}.Value{{if $f.UseMapValWrapper}}.Value{{end}}.ToJSON(ref buf); }
{{- else if eq $f.MapVal "string"}}
                buf.Extend({{add $kmax 6}}); // {{$kc}}"\":null" (or "\":\"")
{{- if $key}}
                {{$key}}
{{- end}}
                if (_kv{{$n}}.Value == null) buf.AppendNoCheck("\":null"u8);
                else { buf.AppendNoCheck("\":\""u8); buf.AppendAsJsonEscapedString(_kv{{$n}}.Value); buf.Append((byte)'"'); }
{{- else if eq $f.MapVal "bytes"}}
                int _b64{{$n}} = _kv{{$n}}.Value == null ? 0 : Base64.GetMaxEncodedToUtf8Length(_kv{{$n}}.Value.Length);
                buf.Extend({{add $kmax 6}} + _b64{{$n}}); // {{$kc}}"\":\"" + base64 + '"' (or "\":null")
{{- if $key}}
                {{$key}}
{{- end}}
                if (_kv{{$n}}.Value == null) buf.AppendNoCheck("\":null"u8);
                else
                {
                    buf.AppendNoCheck("\":\""u8);
                    Base64.EncodeToUtf8(_kv{{$n}}.Value, buf.Data.AsSpan(buf.Length), out _, out int _w{{$n}});
                    buf.Length += _w{{$n}};
                    buf.AppendNoCheck((byte)'"');
                }
{{- else}}
{{- $v := printf "(long)_kv%s.Value" $n}}{{$q := false}}{{$max := 20}}
{{- if eq $f.MapVal "bool"}}{{$v = printf "_kv%s.Value" $n}}{{$max = 5}}
{{- else if eq $f.MapVal "double"}}{{$v = printf "_kv%s.Value" $n}}{{$max = 64}}
{{- else if eq $f.MapVal "float"}}{{$v = printf "(double)_kv%s.Value" $n}}{{$max = 64}}
{{- else if eq $f.MapVal "int64" "sint64" "sfixed64"}}{{$q = true}}
{{- else if eq $f.MapVal "uint64" "fixed64"}}{{$v = printf "_kv%s.Value" $n}}{{$q = true}}
{{- end}}
{{- if $q}}{{$max = add $max 2}}{{end}}
                buf.Extend({{add (add $kmax 2) $max}}); // {{$kc}}"\":" + value
{{- if $key}}
                {{$key}}
{{- end}}
{{- if $q}}
                buf.AppendNoCheck("\":\""u8); buf.AppendNoCheck({{$v}}); buf.AppendNoCheck((byte)'"');
{{- else}}
                buf.AppendNoCheck("\":"u8); buf.AppendNoCheck({{$v}});
{{- end}}
{{- end}}
            }
{{- end}}

{{- with csModel .}}
{{template "CsFileHeader" .}}
{{with .Msg}}
{{- $goName := .GoName}}
public partial struct {{$goName}}
{
    public readonly void ToJSON(ref RentedBuffer buf)
    {
        // Capacity is reserved before writing, and the writes skip the per-write capacity checks (AppendNoCheck).
{{- if .AsArray}}
{{- $f := index .Fields 0}}
        // @AsArray: serialize the single repeated field directly as a bare JSON array.
        if ({{$f.Name}} != null && {{$f.Name}}.Count > 0)
        {
            buf.Append((byte)'[');
{{- template "CsJsonRepeatedItems" (dict "F" $f)}}
            buf.Append((byte)']');
        }
        else buf.Append("[]"u8);
{{- else if .AsMap}}
{{- $f := index .Fields 0}}
        // @AsMap: serialize the map directly without a field-name wrapper.
        // Every entry starts with ','; the first one is replaced with '{' at the end.
        int _start = buf.Length;
        if ({{$f.Name}} != null)
        {
{{- template "CsJsonMapEntries" (dict "F" $f)}}
        }
        buf.Extend(2);
        if (buf.Length == _start) buf.AppendNoCheck("{}"u8);
        else { buf.Data[_start] = (byte)'{'; buf.AppendNoCheck((byte)'}'); }
{{- else}}
{{- $scalarMax := 2}}
{{- range .Fields}}
{{- if not (or .IsMap .IsRepeated .IsMsg .IsString .IsBytes)}}
{{- $k := add (len .JsonName) 4}}
{{- if .IsBool}}{{$scalarMax = add $scalarMax (add $k 4)}}
{{- else if .IsEnum}}{{$scalarMax = add $scalarMax (add $k 20)}}
{{- else if or .IsDecimal (eq .WriterType "double" "float")}}{{$scalarMax = add $scalarMax (add $k 64)}}
{{- else if or .IsFixed64 (eq .WriterType "long" "ulong")}}{{$scalarMax = add $scalarMax (add $k 22)}}
{{- else}}{{$scalarMax = add $scalarMax (add $k 20)}}
{{- end}}
{{- end}}
{{- end}}
        // _scalarMax bounds what all fixed-size scalar fields can write (",\"key\":" + at most 20/22/64/4 value bytes
        // each) plus "{}". Every variable-length field reserves its own room and then re-reserves _scalarMax, so between
        // two fields the remaining room always covers the scalar fields not yet written and the closing '}'.
        const int _scalarMax = {{$scalarMax}};
        buf.Extend(_scalarMax);
        // Every field starts with ','; the first one is replaced with '{' at the end.
        int _start = buf.Length;
{{- range .Fields}}
{{- $n := .Name}}
{{- $key := printf "\",\\\"%s\\\":\"u8" .JsonName}}
{{- $klen := add (len .JsonName) 4}}
{{- if .IsMap}}
        if ({{$n}} != null && {{$n}}.Count > 0)
        {
            buf.Extend({{$klen}});
            buf.AppendNoCheck({{$key}});
            int _ms{{$n}} = buf.Length;
{{- template "CsJsonMapEntries" (dict "F" .)}}
            buf.Extend(_scalarMax + 2);
            if (buf.Length == _ms{{$n}}) buf.AppendNoCheck("{}"u8);
            else { buf.Data[_ms{{$n}}] = (byte)'{'; buf.AppendNoCheck((byte)'}'); }
        }
{{- else if .IsRepeated}}
        if ({{$n}} != null && {{$n}}.Count > 0)
        {
            buf.Extend({{add $klen 1}});
            buf.AppendNoCheck({{printf "\",\\\"%s\\\":[\"u8" .JsonName}});
{{- template "CsJsonRepeatedItems" (dict "F" .)}}
            buf.Extend(_scalarMax + 1);
            buf.AppendNoCheck((byte)']');
        }
{{- else if .IsMsg}}
{{- if .UseDirectWrapper}}
        if ({{$n}} != null)
        {
            buf.Extend({{$klen}});
            buf.AppendNoCheck({{$key}});
            {{$n}}.Value.ToJSON(ref buf);
            buf.Extend(_scalarMax);
        }
{{- else}}
        {
            buf.Extend({{$klen}});
            buf.AppendNoCheck({{$key}});
            {{$n}}.ToJSON(ref buf);
            buf.Extend(_scalarMax);
        }
{{- end}}
{{- else if .IsString}}
        if (!string.IsNullOrEmpty({{$n}}))
        {
            buf.Extend({{add $klen 1}});
            buf.AppendNoCheck({{printf "\",\\\"%s\\\":\\\"\"u8" .JsonName}});
            buf.AppendAsJsonEscapedString({{$n}});
            buf.Extend(_scalarMax + 1);
            buf.AppendNoCheck((byte)'"');
        }
{{- else if .IsBytes}}
        if ({{$n}} != null && {{$n}}.Length > 0)
        {
            buf.Extend(_scalarMax + {{add $klen 2}} + Base64.GetMaxEncodedToUtf8Length({{$n}}.Length));
            buf.AppendNoCheck({{printf "\",\\\"%s\\\":\\\"\"u8" .JsonName}});
            Base64.EncodeToUtf8({{$n}}, buf.Data.AsSpan(buf.Length), out _, out int _w{{$n}});
            buf.Length += _w{{$n}};
            buf.AppendNoCheck((byte)'"');
        }
{{- else if .IsBool}}
        if ({{$n}})
        {
            buf.AppendNoCheck({{printf "\",\\\"%s\\\":true\"u8" .JsonName}});
        }
{{- else if .IsEnum}}
        if ((int){{$n}} != 0)
        {
            buf.AppendNoCheck({{$key}});
            buf.AppendNoCheck((long)(int){{$n}});
        }
{{- else if .IsDecimal}}
        if ({{$n}} != 0m)
        {
            buf.AppendNoCheck({{$key}});
            buf.AppendNoCheck((double)Math.Round({{$n}}, {{.DecimalRound}}, MidpointRounding.AwayFromZero));
        }
{{- else if eq .WriterType "double"}}
        if ({{$n}} != 0.0)
        {
            buf.AppendNoCheck({{$key}});
            buf.AppendNoCheck({{$n}});
        }
{{- else if eq .WriterType "float"}}
        if ({{$n}} != 0.0f)
        {
            buf.AppendNoCheck({{$key}});
            buf.AppendNoCheck((double){{$n}});
        }
{{- else if .IsFixed64}}
        if ({{$n}} != {{csDefault .WriterType}})
        {
            buf.AppendNoCheck({{printf "\",\\\"%s\\\":\\\"\"u8" .JsonName}});
            buf.AppendNoCheck((long){{$n}});
            buf.AppendNoCheck((byte)'"');
        }
{{- else if eq .WriterType "long" "ulong"}}
        if ({{$n}} != 0)
        {
            buf.AppendNoCheck({{printf "\",\\\"%s\\\":\\\"\"u8" .JsonName}});
            buf.AppendNoCheck({{$n}});
            buf.AppendNoCheck((byte)'"');
        }
{{- else}}
        if ({{$n}} != {{csDefault .WriterType}})
        {
            buf.AppendNoCheck({{$key}});
            buf.AppendNoCheck((long){{$n}});
        }
{{- end}}
{{- end}}
        if (buf.Length == _start) buf.AppendNoCheck("{}"u8);
        else { buf.Data[_start] = (byte)'{'; buf.AppendNoCheck((byte)'}'); }
{{- end}}
    }
}
{{end}}{{end}}
