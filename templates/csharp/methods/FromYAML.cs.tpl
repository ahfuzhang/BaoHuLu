{{- define "CsYamlReadonlyFile"}}{{template "CsYamlFileHeader" .}}
{{- with .Msg}}
{{- $goName := .GoName}}
{{$hasYamlNames := false}}
{{- range .Fields}}{{if .YamlName}}{{$hasYamlNames = true}}{{end}}{{end -}}
// ============================================================================
// Readonly{{$goName}} — FromYAML deserialization
// ============================================================================

public partial struct Readonly{{$goName}}
{
    public Error FromYAML(ReadOnlySpan<byte> binary)
    {
        ReadOnlySpan<byte> _src = binary;

        static bool _isSpace(byte _c) =>
            _c == (byte)' ' || _c == (byte)'\t' || _c == (byte)'\r' || _c == (byte)'\n';

        static ReadOnlySpan<byte> _trimLine(ReadOnlySpan<byte> _v)
        {
            while (_v.Length > 0 && (_v[_v.Length - 1] == (byte)'\n' || _v[_v.Length - 1] == (byte)'\r'))
                _v = _v.Slice(0, _v.Length - 1);
            return _v;
        }

        static ReadOnlySpan<byte> _trimSpace(ReadOnlySpan<byte> _v)
        {
            int _s = 0;
            int _e = _v.Length;
            while (_s < _e && _isSpace(_v[_s])) _s++;
            while (_e > _s && _isSpace(_v[_e - 1])) _e--;
            return _v.Slice(_s, _e - _s);
        }

        static ReadOnlySpan<byte> _trimLeftSpaces(ReadOnlySpan<byte> _v)
        {
            int _s = 0;
            while (_s < _v.Length && _v[_s] == (byte)' ') _s++;
            return _v.Slice(_s);
        }

        static ReadOnlySpan<byte> _stripInlineComment(ReadOnlySpan<byte> _v)
        {
            if (_v.Length == 0) return _v;
            if (_v[0] == (byte)'"')
            {
                int _qi = 1;
                while (_qi < _v.Length)
                {
                    if (_v[_qi] == (byte)'\\')
                    {
                        _qi += 2;
                        continue;
                    }
                    if (_v[_qi] == (byte)'"')
                    {
                        _qi++;
                        break;
                    }
                    _qi++;
                }
                return _v.Slice(0, _qi);
            }
            if (_v[0] == (byte)'\'')
            {
                int _qi = 1;
                while (_qi < _v.Length)
                {
                    if (_v[_qi] == (byte)'\'')
                    {
                        _qi++;
                        break;
                    }
                    _qi++;
                }
                return _v.Slice(0, _qi);
            }
            for (int _ci = 1; _ci < _v.Length; _ci++)
            {
                if (_v[_ci] == (byte)'#' && (_v[_ci - 1] == (byte)' ' || _v[_ci - 1] == (byte)'\t'))
                {
                    int _end = _ci - 1;
                    while (_end > 0 && (_v[_end - 1] == (byte)' ' || _v[_end - 1] == (byte)'\t')) _end--;
                    return _v.Slice(0, _end);
                }
            }
            return _v;
        }

        static void _splitLines(ReadOnlySpan<byte> _bytes, List<int> _starts, List<int> _ends)
        {
            _starts.Clear();
            _ends.Clear();
            int _lineStart = 0;
            for (int _p = 0; _p < _bytes.Length; _p++)
            {
                if (_bytes[_p] == (byte)'\n')
                {
                    _starts.Add(_lineStart);
                    _ends.Add(_p + 1);
                    _lineStart = _p + 1;
                }
            }
            if (_lineStart < _bytes.Length || _bytes.Length == 0)
            {
                _starts.Add(_lineStart);
                _ends.Add(_bytes.Length);
            }
        }

        static ReadOnlySpan<byte> _lineAt(ReadOnlySpan<byte> _bytes, List<int> _starts, List<int> _ends, int _idx)
        {
            int _start = _starts[_idx];
            return _bytes.Slice(_start, _ends[_idx] - _start);
        }

        static int _firstNonEmptyIndent(ReadOnlySpan<byte> _bytes, List<int> _starts, List<int> _ends)
        {
            for (int _i = 0; _i < _starts.Count; _i++)
            {
                ReadOnlySpan<byte> _s = _trimLine(_lineAt(_bytes, _starts, _ends, _i));
                if (_trimSpace(_s).Length > 0)
                {
                    ReadOnlySpan<byte> _t = _trimLeftSpaces(_s);
                    return _s.Length - _t.Length;
                }
            }
            return -1;
        }

        static ReadOnlySpan<byte> _collectIndentedBlock(ReadOnlySpan<byte> _bytes, List<int> _starts, List<int> _ends, int _baseIndent, ref int _ip)
        {
            int _start = _ip + 1 < _starts.Count ? _starts[_ip + 1] : _bytes.Length;
            int _end = _start;
            int _j = _ip + 1;
            while (_j < _starts.Count)
            {
                ReadOnlySpan<byte> _sl = _trimLine(_lineAt(_bytes, _starts, _ends, _j));
                if (_trimSpace(_sl).Length == 0)
                {
                    _end = _ends[_j];
                    _j++;
                    continue;
                }
                ReadOnlySpan<byte> _st = _trimLeftSpaces(_sl);
                if (_sl.Length - _st.Length > _baseIndent)
                {
                    _end = _ends[_j];
                    _j++;
                }
                else break;
            }
            _ip = _j - 1;
            return _bytes.Slice(_start, _end - _start);
        }

        static ReadOnlySpan<byte> _collectListItemBlock(ReadOnlySpan<byte> _bytes, List<int> _starts, List<int> _ends, int _baseIndent, ref int _ip)
        {
            int _start = _ip + 1 < _starts.Count ? _starts[_ip + 1] : _bytes.Length;
            int _end = _start;
            int _j = _ip + 1;
            int _itemBase = -1;
            while (_j < _starts.Count)
            {
                ReadOnlySpan<byte> _ssl = _trimLine(_lineAt(_bytes, _starts, _ends, _j));
                if (_trimSpace(_ssl).Length == 0)
                {
                    _end = _ends[_j];
                    _j++;
                    continue;
                }
                ReadOnlySpan<byte> _sst = _trimLeftSpaces(_ssl);
                int _ssi = _ssl.Length - _sst.Length;
                if (_itemBase < 0 && _ssi > _baseIndent + 2) _itemBase = _ssi;
                if (_itemBase < 0 || _ssi >= _itemBase)
                {
                    _end = _ends[_j];
                    _j++;
                }
                else break;
            }
            _ip = _j - 1;
            return _bytes.Slice(_start, _end - _start);
        }

        static string _unquoteStr(ReadOnlySpan<byte> v)
        {
            if (v.Length == 0) return string.Empty;
            if (v.Length >= 2 && v[0] == (byte)'"' && v[v.Length - 1] == (byte)'"')
            {
                byte[] _buf = new byte[v.Length - 2];
                int _n = 0;
                for (int _ui = 1; _ui < v.Length - 1; _ui++)
                {
                    if (v[_ui] == (byte)'\\' && _ui + 1 < v.Length - 1)
                    {
                        _ui++;
                        switch (v[_ui])
                        {
                            case (byte)'"': _buf[_n++] = (byte)'"'; break;
                            case (byte)'\\': _buf[_n++] = (byte)'\\'; break;
                            case (byte)'n': _buf[_n++] = (byte)'\n'; break;
                            case (byte)'r': _buf[_n++] = (byte)'\r'; break;
                            case (byte)'t': _buf[_n++] = (byte)'\t'; break;
                            default:
                                _buf[_n++] = (byte)'\\';
                                _buf[_n++] = v[_ui];
                                break;
                        }
                    }
                    else
                        _buf[_n++] = v[_ui];
                }
                return Encoding.UTF8.GetString(_buf, 0, _n);
            }
            if (v.Length >= 2 && v[0] == (byte)'\'' && v[v.Length - 1] == (byte)'\'')
                return Encoding.UTF8.GetString(v.Slice(1, v.Length - 2));
            return Encoding.UTF8.GetString(v);
        }

        static bool _isTrue(ReadOnlySpan<byte> _v) =>
            _v.SequenceEqual("true"u8) || _v.SequenceEqual("1"u8);

        static bool _parseInt(ReadOnlySpan<byte> _v, out int _value) =>
            Utf8Parser.TryParse(_v, out _value, out int _consumed) && _consumed == _v.Length;

        static bool _parseUInt(ReadOnlySpan<byte> _v, out uint _value) =>
            Utf8Parser.TryParse(_v, out _value, out int _consumed) && _consumed == _v.Length;

        static bool _parseLong(ReadOnlySpan<byte> _v, out long _value) =>
            Utf8Parser.TryParse(_v, out _value, out int _consumed) && _consumed == _v.Length;

        static bool _parseULong(ReadOnlySpan<byte> _v, out ulong _value) =>
            Utf8Parser.TryParse(_v, out _value, out int _consumed) && _consumed == _v.Length;

        static bool _parseFloat(ReadOnlySpan<byte> _v, out float _value) =>
            Utf8Parser.TryParse(_v, out _value, out int _consumed) && _consumed == _v.Length;

        static bool _parseDouble(ReadOnlySpan<byte> _v, out double _value) =>
            Utf8Parser.TryParse(_v, out _value, out int _consumed) && _consumed == _v.Length;

        static bool _decodeBase64(ReadOnlySpan<byte> _v, out byte[] _value)
        {
            _value = new byte[Base64.GetMaxDecodedFromUtf8Length(_v.Length)];
            OperationStatus _status = Base64.DecodeFromUtf8(_v, _value, out int _consumed, out int _written);
            if (_status != OperationStatus.Done || _consumed != _v.Length)
            {
                _value = System.Array.Empty<byte>();
                return false;
            }
            if (_written != _value.Length) System.Array.Resize(ref _value, _written);
            return true;
        }

        var _lineStarts = new List<int>();
        var _lineEnds = new List<int>();
        _splitLines(_src, _lineStarts, _lineEnds);
        int _baseIndent = _firstNonEmptyIndent(_src, _lineStarts, _lineEnds);
        if (_baseIndent < 0) return default;

{{- if .AsArray}}
{{- $fa := index .Fields 0}}
        // @AsArray: parse bare YAML array members directly into the single repeated field (no wrapper key).
        var _list{{$fa.Name}} = new {{$fa.ReadonlyType}}();
        for (int _i = 0; _i < _lineStarts.Count; _i++)
        {
            ReadOnlySpan<byte> _sl = _trimLine(_lineAt(_src, _lineStarts, _lineEnds, _i));
            ReadOnlySpan<byte> _rst = _trimSpace(_sl);
            if (_rst.Length == 0 || _rst[0] != (byte)'-') continue;
{{- if $fa.ElemIsMsg}}
            ReadOnlySpan<byte> _itemBytes = _collectListItemBlock(_src, _lineStarts, _lineEnds, _baseIndent, ref _i);
            {{$fa.ReadonlyElemTypeCS}} _elem{{$fa.Name}} = default;
            var _eerr{{$fa.Name}} = _elem{{$fa.Name}}.FromYAML(_itemBytes);
            if (_eerr{{$fa.Name}}.Err()) return _eerr{{$fa.Name}};
            _list{{$fa.Name}}.Add(_elem{{$fa.Name}});
{{- else}}
            ReadOnlySpan<byte> _item = _stripInlineComment(_trimSpace(_rst.Slice(1)));
{{- if eq $fa.Type "string"}}
            _list{{$fa.Name}}.Add(_unquoteStr(_item));
{{- else if eq $fa.Type "bytes"}}
            if (!_decodeBase64(_item, out byte[] _bitem{{$fa.Name}}))
                return global::QiWa.Common.Error.WithLoc(1, "bad base64 {{yamlKey $fa}}");
            _list{{$fa.Name}}.Add(_bitem{{$fa.Name}});
{{- else if eq $fa.Type "bool"}}
            _list{{$fa.Name}}.Add(_isTrue(_item));
{{- else if eq $fa.Type "double"}}
            if (!_parseDouble(_item, out double _vd{{$fa.Name}}))
                return global::QiWa.Common.Error.WithLoc(1, "bad double {{yamlKey $fa}}");
            _list{{$fa.Name}}.Add(_vd{{$fa.Name}});
{{- else if eq $fa.Type "float"}}
            if (!_parseFloat(_item, out float _vf{{$fa.Name}}))
                return global::QiWa.Common.Error.WithLoc(1, "bad float {{yamlKey $fa}}");
            _list{{$fa.Name}}.Add(_vf{{$fa.Name}});
{{- else if or (eq $fa.Type "uint64") (eq $fa.Type "fixed64")}}
            if (!_parseULong(_item, out ulong _vu{{$fa.Name}}))
                return global::QiWa.Common.Error.WithLoc(1, "bad uint64 {{yamlKey $fa}}");
            _list{{$fa.Name}}.Add(({{$fa.ElemTypeCS}})_vu{{$fa.Name}});
{{- else if or (eq $fa.Type "uint32") (eq $fa.Type "fixed32")}}
            if (!_parseUInt(_item, out uint _vui{{$fa.Name}}))
                return global::QiWa.Common.Error.WithLoc(1, "bad uint32 {{yamlKey $fa}}");
            _list{{$fa.Name}}.Add(({{$fa.ElemTypeCS}})_vui{{$fa.Name}});
{{- else if or (eq $fa.Type "int64") (eq $fa.Type "sint64") (eq $fa.Type "sfixed64")}}
            if (!_parseLong(_item, out long _vl{{$fa.Name}}))
                return global::QiWa.Common.Error.WithLoc(1, "bad int64 {{yamlKey $fa}}");
            _list{{$fa.Name}}.Add(({{$fa.ElemTypeCS}})_vl{{$fa.Name}});
{{- else if $fa.IsEnum}}
            if (!_parseInt(_item, out int _ve{{$fa.Name}}))
                return global::QiWa.Common.Error.WithLoc(1, "bad enum {{yamlKey $fa}}");
            _list{{$fa.Name}}.Add(({{$fa.ElemTypeCS}})_ve{{$fa.Name}});
{{- else}}
            if (!_parseInt(_item, out int _vi{{$fa.Name}}))
                return global::QiWa.Common.Error.WithLoc(1, "bad int {{yamlKey $fa}}");
            _list{{$fa.Name}}.Add(({{$fa.ElemTypeCS}})_vi{{$fa.Name}});
{{- end}}
{{- end}}
        }
        this.{{$fa.Name}} = _list{{$fa.Name}};
{{- else}}
        for (int _i = 0; _i < _lineStarts.Count; _i++)
        {
            ReadOnlySpan<byte> _line = _trimLine(_lineAt(_src, _lineStarts, _lineEnds, _i));
            if (_trimSpace(_line).Length == 0) continue;
            ReadOnlySpan<byte> _trimmed = _trimLeftSpaces(_line);
            int _curIndent = _line.Length - _trimmed.Length;
            if (_curIndent != _baseIndent) continue;
            if (_trimmed.Length > 0 && _trimmed[0] == (byte)'#') continue;
            int _colonPos = _trimmed.IndexOf((byte)':');
            if (_colonPos < 0) continue;
            ReadOnlySpan<byte> _key = _trimmed.Slice(0, _colonPos);
            ReadOnlySpan<byte> _valBytes = _stripInlineComment(_trimSpace(_trimmed.Slice(_colonPos + 1)));

{{range $i, $f := .Fields}}
            {{if $i}}else {{end}}if (_key.SequenceEqual({{if $hasYamlNames}}Encoding.UTF8.GetBytes(_{{$goName}}_YamlKeys.{{.Name}}){{else}}"{{yamlKey .}}"u8{{end}}))
{{- if .IsMap}}
            {
                ReadOnlySpan<byte> _sub = _collectIndentedBlock(_src, _lineStarts, _lineEnds, _baseIndent, ref _i);
                var _sStarts = new List<int>();
                var _sEnds = new List<int>();
                _splitLines(_sub, _sStarts, _sEnds);
                int _sbase = _firstNonEmptyIndent(_sub, _sStarts, _sEnds);
                if (_sbase >= 0)
                {
{{- if .MapValIsMsg}}
                    var _dict{{.Name}} = new {{.EffReadonlyType}}();
                    for (int _mj = 0; _mj < _sStarts.Count; _mj++)
                    {
                        ReadOnlySpan<byte> _sl = _trimLine(_lineAt(_sub, _sStarts, _sEnds, _mj));
                        if (_trimSpace(_sl).Length == 0) continue;
                        ReadOnlySpan<byte> _st2 = _trimLeftSpaces(_sl);
                        if (_sl.Length - _st2.Length != _sbase) continue;
                        int _mcp = _st2.IndexOf((byte)':');
                        if (_mcp < 0) continue;
                        ReadOnlySpan<byte> _mkBytes = _trimSpace(_st2.Slice(0, _mcp));
{{- if eq .MapKeyCS "string"}}
                        string _mk = _unquoteStr(_st2.Slice(0, _mcp));
{{- else if eq .MapKeyCS "bool"}}
                        bool _mk = _isTrue(_mkBytes);
{{- else if eq .MapKeyCS "ulong"}}
                        if (!_parseULong(_mkBytes, out ulong _mk))
                            return global::QiWa.Common.Error.WithLoc(1, "bad map key {{yamlKey .}}");
{{- else if eq .MapKeyCS "long"}}
                        if (!_parseLong(_mkBytes, out long _mk))
                            return global::QiWa.Common.Error.WithLoc(1, "bad map key {{yamlKey .}}");
{{- else if eq .MapKeyCS "uint"}}
                        if (!_parseUInt(_mkBytes, out uint _mk))
                            return global::QiWa.Common.Error.WithLoc(1, "bad map key {{yamlKey .}}");
{{- else}}
                        if (!_parseInt(_mkBytes, out int _mk))
                            return global::QiWa.Common.Error.WithLoc(1, "bad map key {{yamlKey .}}");
{{- end}}
                        ReadOnlySpan<byte> _entryBytes = _collectIndentedBlock(_sub, _sStarts, _sEnds, _sbase, ref _mj);
                        var _mval{{.Name}} = new {{.WrapReadonlyMapValCS}}();
                        var _mverr{{.Name}} = _mval{{.Name}}.Value.FromYAML(_entryBytes);
                        if (_mverr{{.Name}}.Err()) return _mverr{{.Name}};
                        _dict{{.Name}}[_mk] = _mval{{.Name}};
                    }
{{- else}}
                    var _dict{{.Name}} = new {{.EffReadonlyType}}();
                    for (int _mj = 0; _mj < _sStarts.Count; _mj++)
                    {
                        ReadOnlySpan<byte> _ss = _trimLine(_lineAt(_sub, _sStarts, _sEnds, _mj));
                        if (_trimSpace(_ss).Length == 0) continue;
                        ReadOnlySpan<byte> _st2 = _trimLeftSpaces(_ss);
                        if (_ss.Length - _st2.Length != _sbase) continue;
                        int _dcp = _st2.IndexOf((byte)':');
                        if (_dcp < 0) continue;
                        ReadOnlySpan<byte> _mv = _stripInlineComment(_trimSpace(_st2.Slice(_dcp + 1)));
                        ReadOnlySpan<byte> _dkBytes = _trimSpace(_st2.Slice(0, _dcp));
{{- if eq .MapKeyCS "string"}}
                        string _dk = _unquoteStr(_st2.Slice(0, _dcp));
{{- else if eq .MapKeyCS "bool"}}
                        bool _dk = _isTrue(_dkBytes);
{{- else if eq .MapKeyCS "ulong"}}
                        if (!_parseULong(_dkBytes, out ulong _dk))
                            return global::QiWa.Common.Error.WithLoc(1, "bad map key {{yamlKey .}}");
{{- else if eq .MapKeyCS "long"}}
                        if (!_parseLong(_dkBytes, out long _dk))
                            return global::QiWa.Common.Error.WithLoc(1, "bad map key {{yamlKey .}}");
{{- else if eq .MapKeyCS "uint"}}
                        if (!_parseUInt(_dkBytes, out uint _dk))
                            return global::QiWa.Common.Error.WithLoc(1, "bad map key {{yamlKey .}}");
{{- else}}
                        if (!_parseInt(_dkBytes, out int _dk))
                            return global::QiWa.Common.Error.WithLoc(1, "bad map key {{yamlKey .}}");
{{- end}}
{{- if eq .MapVal "string"}}
                        _dict{{.Name}}[_dk] = _unquoteStr(_mv);
{{- else if eq .MapVal "bytes"}}
                        if (!_decodeBase64(_mv, out byte[] _bv{{.Name}}))
                            return global::QiWa.Common.Error.WithLoc(1, "bad base64 {{yamlKey .}}");
                        _dict{{.Name}}[_dk] = _bv{{.Name}};
{{- else if eq .MapVal "bool"}}
                        _dict{{.Name}}[_dk] = _isTrue(_mv);
{{- else if eq .MapVal "double"}}
                        if (!_parseDouble(_mv, out double _mvd{{.Name}}))
                            return global::QiWa.Common.Error.WithLoc(1, "bad double {{yamlKey .}}");
                        _dict{{.Name}}[_dk] = _mvd{{.Name}};
{{- else if eq .MapVal "float"}}
                        if (!_parseFloat(_mv, out float _mvf{{.Name}}))
                            return global::QiWa.Common.Error.WithLoc(1, "bad float {{yamlKey .}}");
                        _dict{{.Name}}[_dk] = _mvf{{.Name}};
{{- else if or (eq .MapVal "uint64") (eq .MapVal "fixed64")}}
                        if (!_parseULong(_mv, out ulong _mvu{{.Name}}))
                            return global::QiWa.Common.Error.WithLoc(1, "bad uint64 {{yamlKey .}}");
                        _dict{{.Name}}[_dk] = ({{.MapValCS}})_mvu{{.Name}};
{{- else if or (eq .MapVal "int64") (eq .MapVal "sint64") (eq .MapVal "sfixed64")}}
                        if (!_parseLong(_mv, out long _mvl{{.Name}}))
                            return global::QiWa.Common.Error.WithLoc(1, "bad int64 {{yamlKey .}}");
                        _dict{{.Name}}[_dk] = ({{.MapValCS}})_mvl{{.Name}};
{{- else if or (eq .MapVal "uint32") (eq .MapVal "fixed32")}}
                        if (!_parseUInt(_mv, out uint _mvui{{.Name}}))
                            return global::QiWa.Common.Error.WithLoc(1, "bad uint32 {{yamlKey .}}");
                        _dict{{.Name}}[_dk] = ({{.MapValCS}})_mvui{{.Name}};
{{- else}}
                        if (!_parseInt(_mv, out int _mvi{{.Name}}))
                            return global::QiWa.Common.Error.WithLoc(1, "bad int {{yamlKey .}}");
                        _dict{{.Name}}[_dk] = ({{.MapValCS}})_mvi{{.Name}};
{{- end}}
                    }
{{- end}}
                    this.{{.Name}} = _dict{{.Name}};
                }
                continue;
            }
{{- else if .IsRepeated}}
            {
                ReadOnlySpan<byte> _sub = _collectIndentedBlock(_src, _lineStarts, _lineEnds, _baseIndent, ref _i);
                var _sStarts = new List<int>();
                var _sEnds = new List<int>();
                _splitLines(_sub, _sStarts, _sEnds);
{{- if .ElemIsMsg}}
                var _list{{.Name}} = new {{.ReadonlyType}}();
                for (int _rj = 0; _rj < _sStarts.Count; _rj++)
                {
                    ReadOnlySpan<byte> _sl = _trimLine(_lineAt(_sub, _sStarts, _sEnds, _rj));
                    ReadOnlySpan<byte> _rst = _trimSpace(_sl);
                    if (_rst.Length == 0 || _rst[0] != (byte)'-') continue;
                    ReadOnlySpan<byte> _itemBytes = _collectListItemBlock(_sub, _sStarts, _sEnds, _baseIndent, ref _rj);
                    {{.ReadonlyElemTypeCS}} _elem{{.Name}} = default;
                    var _eerr{{.Name}} = _elem{{.Name}}.FromYAML(_itemBytes);
                    if (_eerr{{.Name}}.Err()) return _eerr{{.Name}};
                    _list{{.Name}}.Add(_elem{{.Name}});
                }
                this.{{.Name}} = _list{{.Name}};
{{- else}}
                var _list{{.Name}} = new {{.ReadonlyType}}();
                for (int _rj = 0; _rj < _sStarts.Count; _rj++)
                {
                    ReadOnlySpan<byte> _ss = _trimLine(_lineAt(_sub, _sStarts, _sEnds, _rj));
                    ReadOnlySpan<byte> _rst = _trimSpace(_ss);
                    if (_rst.Length == 0 || _rst[0] != (byte)'-') continue;
                    ReadOnlySpan<byte> _item = _stripInlineComment(_trimSpace(_rst.Slice(1)));
{{- if eq .Type "string"}}
                    _list{{.Name}}.Add(_unquoteStr(_item));
{{- else if eq .Type "bytes"}}
                    if (!_decodeBase64(_item, out byte[] _bitem{{.Name}}))
                        return global::QiWa.Common.Error.WithLoc(1, "bad base64 {{yamlKey .}}");
                    _list{{.Name}}.Add(_bitem{{.Name}});
{{- else if eq .Type "bool"}}
                    _list{{.Name}}.Add(_isTrue(_item));
{{- else if eq .Type "double"}}
                    if (!_parseDouble(_item, out double _vd{{.Name}}))
                        return global::QiWa.Common.Error.WithLoc(1, "bad double {{yamlKey .}}");
                    _list{{.Name}}.Add(_vd{{.Name}});
{{- else if eq .Type "float"}}
                    if (!_parseFloat(_item, out float _vf{{.Name}}))
                        return global::QiWa.Common.Error.WithLoc(1, "bad float {{yamlKey .}}");
                    _list{{.Name}}.Add(_vf{{.Name}});
{{- else if or (eq .Type "uint64") (eq .Type "fixed64")}}
                    if (!_parseULong(_item, out ulong _vu{{.Name}}))
                        return global::QiWa.Common.Error.WithLoc(1, "bad uint64 {{yamlKey .}}");
                    _list{{.Name}}.Add(({{.ElemTypeCS}})_vu{{.Name}});
{{- else if or (eq .Type "uint32") (eq .Type "fixed32")}}
                    if (!_parseUInt(_item, out uint _vui{{.Name}}))
                        return global::QiWa.Common.Error.WithLoc(1, "bad uint32 {{yamlKey .}}");
                    _list{{.Name}}.Add(({{.ElemTypeCS}})_vui{{.Name}});
{{- else if or (eq .Type "int64") (eq .Type "sint64") (eq .Type "sfixed64")}}
                    if (!_parseLong(_item, out long _vl{{.Name}}))
                        return global::QiWa.Common.Error.WithLoc(1, "bad int64 {{yamlKey .}}");
                    _list{{.Name}}.Add(({{.ElemTypeCS}})_vl{{.Name}});
{{- else if .IsEnum}}
                    if (!_parseInt(_item, out int _ve{{.Name}}))
                        return global::QiWa.Common.Error.WithLoc(1, "bad enum {{yamlKey .}}");
                    _list{{.Name}}.Add(({{.ElemTypeCS}})_ve{{.Name}});
{{- else}}
                    if (!_parseInt(_item, out int _vi{{.Name}}))
                        return global::QiWa.Common.Error.WithLoc(1, "bad int {{yamlKey .}}");
                    _list{{.Name}}.Add(({{.ElemTypeCS}})_vi{{.Name}});
{{- end}}
                }
                this.{{.Name}} = _list{{.Name}};
{{- end}}
                continue;
            }
{{- else if .IsMsg}}
            {
                ReadOnlySpan<byte> _sub = _collectIndentedBlock(_src, _lineStarts, _lineEnds, _baseIndent, ref _i);
{{- if .UseDirectWrapper}}
                if (this.{{.Name}} == null) this.{{.Name}} = new {{.EffReadonlyType}}();
                var _merr{{.Name}} = this.{{.Name}}.Value.FromYAML(_sub);
{{- else}}
                var _merr{{.Name}} = this.{{.Name}}.FromYAML(_sub);
{{- end}}
                if (_merr{{.Name}}.Err()) return _merr{{.Name}};
                continue;
            }
{{- else if .IsDecimal}}
            {
                if (!_parseDouble(_valBytes, out double _dval{{.Name}}))
                    return global::QiWa.Common.Error.WithLoc(1, "bad decimal {{yamlKey .}}");
                this.{{.Name}} = Math.Round((decimal)_dval{{.Name}}, {{.DecimalRound}}, MidpointRounding.AwayFromZero);
                continue;
            }
{{- else if .IsBool}}
            {
                this.{{.Name}} = _isTrue(_valBytes);
                continue;
            }
{{- else if .IsString}}
            {
                this.{{.Name}} = _unquoteStr(_valBytes);
                continue;
            }
{{- else if .IsBytes}}
            {
                if (!_decodeBase64(_valBytes, out byte[] _bval{{.Name}}))
                    return global::QiWa.Common.Error.WithLoc(1, "bad base64 {{yamlKey .}}");
                this.{{.Name}} = _bval{{.Name}};
                continue;
            }
{{- else if eq .Type "double"}}
            {
                if (!_parseDouble(_valBytes, out double _dv{{.Name}}))
                    return global::QiWa.Common.Error.WithLoc(1, "bad double {{yamlKey .}}");
                this.{{.Name}} = _dv{{.Name}};
                continue;
            }
{{- else if eq .Type "float"}}
            {
                if (!_parseFloat(_valBytes, out float _fv{{.Name}}))
                    return global::QiWa.Common.Error.WithLoc(1, "bad float {{yamlKey .}}");
                this.{{.Name}} = _fv{{.Name}};
                continue;
            }
{{- else if or (eq .Type "uint64") (eq .Type "fixed64")}}
            {
                if (!_parseULong(_valBytes, out ulong _uv{{.Name}}))
                    return global::QiWa.Common.Error.WithLoc(1, "bad uint64 {{yamlKey .}}");
                this.{{.Name}} = ({{.ReadonlyType}})_uv{{.Name}};
                continue;
            }
{{- else if or (eq .Type "uint32") (eq .Type "fixed32")}}
            {
                if (!_parseUInt(_valBytes, out uint _uiv{{.Name}}))
                    return global::QiWa.Common.Error.WithLoc(1, "bad uint32 {{yamlKey .}}");
                this.{{.Name}} = ({{.ReadonlyType}})_uiv{{.Name}};
                continue;
            }
{{- else if or (eq .Type "int64") (eq .Type "sint64") (eq .Type "sfixed64")}}
            {
                if (!_parseLong(_valBytes, out long _lv{{.Name}}))
                    return global::QiWa.Common.Error.WithLoc(1, "bad int64 {{yamlKey .}}");
                this.{{.Name}} = ({{.ReadonlyType}})_lv{{.Name}};
                continue;
            }
{{- else if .IsEnum}}
            {
                if (!_parseInt(_valBytes, out int _ev{{.Name}}))
                    return global::QiWa.Common.Error.WithLoc(1, "bad enum {{yamlKey .}}");
                this.{{.Name}} = ({{.ReadonlyType}})_ev{{.Name}};
                continue;
            }
{{- else}}
            {
                if (!_parseInt(_valBytes, out int _iv{{.Name}}))
                    return global::QiWa.Common.Error.WithLoc(1, "bad int {{yamlKey .}}");
                this.{{.Name}} = ({{.ReadonlyType}})_iv{{.Name}};
                continue;
            }
{{- end}}
{{end}}
        }
{{- end}}
        return default;
    }
}
{{end}}{{end}}

{{with csModel .}}{{template "CsYamlReadonlyFile" .}}{{end}}
