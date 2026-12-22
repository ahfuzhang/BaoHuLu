{{with csModel .}}
{{template "CsFileHeader" .}}
{{- /*
  安全加固说明（输入按“可能被恶意构造”处理；QiWa.Common.ProtobufUtils 保持不变，防护全部在生成代码中）：
  1. 长度：所有 LEN 字段先用 ulong 比较“声明长度 <= 剩余字节”再切片。原来直接 (int) 转换后 Slice：
     超长会抛异常；2^32+5 这样的长度会被截断成 5，静默按错误的边界解析。
  2. 未知 LEN 字段自己校验长度后跳过：QiWa.Common 0.2.5 之前版本的 ProtobufUtils.SkipField 内部用 (int)len
     计算跳过字节数，构造的长度可以让结果为负数，_pos 回退到 tag 之前，7 个字节就能让解码死循环。
     QiWa.Common 0.2.5 已修复，但生成的 csproj 引用 QiWa.Common Version="*"，离线或使用本地缓存时可能解析到旧版本，所以保留这里的校验。
  3. 嵌套深度：入口检查一次 depth，超过 pbMaxDepth 返回错误；并用 TryEnsureSufficientExecutionStack 兜底剩余栈空间。
     StackOverflowException 无法 catch，会直接结束进程。
  4. wire type：每个字段先检查 wire type；map entry 按“字段号 + wire type”匹配；超过 uint32 的 tag 直接拒绝，
     字段号不再被 (int) 截断成另一个字段号。
  5. 读失败一律返回错误：原来 map entry 里读失败是 break 后带着默认值继续，定长读取不检查返回值。
  6. packed：只在 packed 数据的范围内解码；定长元素的总长度必须是元素大小的整数倍。repeated 枚举同时支持 packed
     （proto3 默认编码）和逐个元素两种编码。
*/ -}}
{{with .Msg}}
{{- $goName := .GoName}}
{{- $hasNested := false}}
{{- range .Fields}}{{if or .IsMsg .MapValIsMsg}}{{$hasNested = true}}{{end}}{{end}}
public partial struct Readonly{{$goName}}
{
    /// <summary>Decodes protobuf binary data. Malformed input (truncated data, invalid lengths or wire types,
    /// nesting deeper than {{pbMaxDepth}} levels) returns an error instead of throwing.</summary>
    public Error FromProtobuf(ReadOnlySpan<byte> binary) => FromProtobuf(binary, 0);

    /// <summary>嵌套 message 使用：depth 为当前嵌套深度。</summary>
    internal Error FromProtobuf(ReadOnlySpan<byte> binary, int depth)
    {
{{- if $hasNested}}
        // [安全加固] 嵌套深度限制：在入口检查一次，不进入循环。
        // StackOverflowException 无法 catch，不限制时几 MB 的 Next{Next{...}} 就能让进程直接退出。
        // 只限制层数还不够：这个方法的栈帧很大（实测 Release 约 3~5 KB/层，Debug 约 10~20 KB/层），
        // 在 1 MB 栈的线程（Windows 默认）上或 Debug 构建中，不到 {{pbMaxDepth}} 层就可能溢出。
        // 所以嵌套调用时再用 TryEnsureSufficientExecutionStack 兜底：剩余栈不足时返回错误而不是崩溃（不抛异常，开销为几 ns）。
        if (depth > {{pbMaxDepth}} || (depth > 0 && !global::System.Runtime.CompilerServices.RuntimeHelpers.TryEnsureSufficientExecutionStack()))
            return global::QiWa.Common.Error.WithLoc(1, "exceeded maximum nesting depth ({{pbMaxDepth}}) or insufficient stack");
{{- end}}
        // [安全加固] 所有错误出口统一 goto Fail，只保留一处 Error.WithLoc 调用：每个出口各自调用会让方法体膨胀、
        // 栈帧变大（每次调用都要清零整个栈帧），也会挤占 JIT 的内联预算。
        string _errMsg;
        // local decode variables
{{- range .Fields}}
{{- if .IsMap}}
        var _{{.Name}}Dict = this.{{.Name}} ?? new {{.EffLocalType}}();
{{- else if .IsRepeated}}
        var _{{.Name}}List = this.{{.Name}} ?? new {{.LocalType}}();
        _{{.Name}}List.Clear();
{{- end}}
{{- end}}

        int _pos = 0;
        while (_pos < binary.Length)
        {
            // [安全加固] protobuf 的 tag 是 uint32，超过 uint.MaxValue 的 tag 直接拒绝（合并在读 tag 失败的同一个分支里）。
            // 原来 (int)(_tagRaw >> 3) 会截断：字段号 2^32+14 会被当成 14 号字段解析。限制之后 (int) 转换不会截断，
            // switch 仍然按 int 进行，可以编译成跳转表。
            if (!TryReadVarint(binary, _pos, out ulong _tagRaw, out int _tagBytes) || _tagRaw > uint.MaxValue)
                { _errMsg = "failed to read tag"; goto Fail; }
            _pos += _tagBytes;
            int _wireType = (int)(_tagRaw & 7);
            switch ((int)(_tagRaw >> 3))
            {
{{- range .Fields}}
                case {{$goName}}Tags.Tag{{.Name}}: // {{.Name}}
{{- if .IsMap}}
{{- $kwt := csPbWireType .MapKey}}
{{- $vwt := 2}}
{{- if not .MapValIsMsg}}{{$vwt = csPbWireType .MapVal}}{{end}}
                    {
                        if (_wireType != WireTypeLenDelim)
                            { _errMsg = "wrong wire type for field {{.Name}}"; goto Fail; }
                        // [安全加固] 先校验长度再切片，(int) 转换在校验之后才安全。
                        if (!TryReadVarint(binary, _pos, out ulong _elen{{.Name}}, out int _elb{{.Name}}) || _elen{{.Name}} > (ulong)(binary.Length - _pos - _elb{{.Name}}))
                            { _errMsg = "bad map {{.Name}}"; goto Fail; }
                        _pos += _elb{{.Name}};
                        var _entBin{{.Name}} = binary.Slice(_pos, (int)_elen{{.Name}});
                        _pos += (int)_elen{{.Name}};
{{- if eq .MapKeyCS "string"}}
                        {{.MapKeyCS}} _entKey{{.Name}} = string.Empty;
{{- else}}
                        {{.MapKeyCS}} _entKey{{.Name}} = default;
{{- end}}
{{- if .UseMapValWrapper}}
                        {{.WrapReadonlyMapValCS}} _entVal{{.Name}} = null;
{{- else if eq .ReadonlyMapValCS "string"}}
                        {{.ReadonlyMapValCS}} _entVal{{.Name}} = string.Empty;
{{- else}}
                        {{.ReadonlyMapValCS}} _entVal{{.Name}} = default;
{{- end}}
                        int _ep{{.Name}} = 0;
                        while (_ep{{.Name}} < _entBin{{.Name}}.Length)
                        {
                            if (!TryReadVarint(_entBin{{.Name}}, _ep{{.Name}}, out ulong _etag{{.Name}}, out int _etb{{.Name}}) || _etag{{.Name}} > uint.MaxValue)
                                { _errMsg = "bad map {{.Name}} entry"; goto Fail; }
                            _ep{{.Name}} += _etb{{.Name}};
                            // [安全加固] 字段号与 wire type 一起匹配（按完整 tag 比较），wire type 不符的 key/value 当作未知字段跳过
                            // （与 protobuf-go 一致）；任何读取失败都返回错误，不再 break 后带着默认值继续。
                            switch ((int)_etag{{.Name}})
                            {
                                case {{add 8 $kwt}}: // map key: (1 << 3) | wire type {{$kwt}}
                                {
{{- if eq .MapKey "string"}}
                                    if (!TryReadVarint(_entBin{{.Name}}, _ep{{.Name}}, out ulong _ksl{{.Name}}, out int _ksb{{.Name}}) || _ksl{{.Name}} > (ulong)(_entBin{{.Name}}.Length - _ep{{.Name}} - _ksb{{.Name}}))
                                        { _errMsg = "bad map {{.Name}} key"; goto Fail; }
                                    _ep{{.Name}} += _ksb{{.Name}};
                                    _entKey{{.Name}} = Encoding.UTF8.GetString(_entBin{{.Name}}.Slice(_ep{{.Name}}, (int)_ksl{{.Name}}));
                                    _ep{{.Name}} += (int)_ksl{{.Name}};
{{- else if or (eq .MapKey "fixed32") (eq .MapKey "sfixed32")}}
                                    if (!TryReadFixed32(_entBin{{.Name}}, _ep{{.Name}}, out uint _kf32{{.Name}}))
                                        { _errMsg = "bad map {{.Name}} key"; goto Fail; }
                                    _entKey{{.Name}} = ({{.MapKeyCS}})_kf32{{.Name}}; _ep{{.Name}} += 4;
{{- else if or (eq .MapKey "fixed64") (eq .MapKey "sfixed64")}}
                                    if (!TryReadFixed64(_entBin{{.Name}}, _ep{{.Name}}, out ulong _kf64{{.Name}}))
                                        { _errMsg = "bad map {{.Name}} key"; goto Fail; }
                                    _entKey{{.Name}} = ({{.MapKeyCS}})_kf64{{.Name}}; _ep{{.Name}} += 8;
{{- else}}
                                    if (!TryReadVarint(_entBin{{.Name}}, _ep{{.Name}}, out ulong _kv{{.Name}}, out int _kvb{{.Name}}))
                                        { _errMsg = "bad map {{.Name}} key"; goto Fail; }
{{- if eq .MapKey "bool"}}
                                    _entKey{{.Name}} = _kv{{.Name}} != 0; _ep{{.Name}} += _kvb{{.Name}};
{{- else if eq .MapKey "sint32"}}
                                    _entKey{{.Name}} = ZigZagDecode32(_kv{{.Name}}); _ep{{.Name}} += _kvb{{.Name}};
{{- else if eq .MapKey "sint64"}}
                                    _entKey{{.Name}} = ZigZagDecode64(_kv{{.Name}}); _ep{{.Name}} += _kvb{{.Name}};
{{- else}}
                                    _entKey{{.Name}} = ({{.MapKeyCS}})_kv{{.Name}}; _ep{{.Name}} += _kvb{{.Name}};
{{- end}}
{{- end}}
                                    break;
                                }
                                case {{add 16 $vwt}}: // map value: (2 << 3) | wire type {{$vwt}}
                                {
{{- if or .MapValIsMsg (eq .MapVal "string") (eq .MapVal "bytes")}}
                                    if (!TryReadVarint(_entBin{{.Name}}, _ep{{.Name}}, out ulong _vl{{.Name}}, out int _vlb{{.Name}}) || _vl{{.Name}} > (ulong)(_entBin{{.Name}}.Length - _ep{{.Name}} - _vlb{{.Name}}))
                                        { _errMsg = "bad map {{.Name}} value"; goto Fail; }
                                    _ep{{.Name}} += _vlb{{.Name}};
{{- if .MapValIsMsg}}
                                    {{.ReadonlyMapValCS}} _vsubInner{{.Name}} = default;
                                    var _vsubErr{{.Name}} = _vsubInner{{.Name}}.FromProtobuf(_entBin{{.Name}}.Slice(_ep{{.Name}}, (int)_vl{{.Name}}), depth + 1);
                                    if (_vsubErr{{.Name}}.Err()) return _vsubErr{{.Name}};
{{- if .UseMapValWrapper}}
                                    _entVal{{.Name}} = new {{.WrapReadonlyMapValCS}}() { Value = _vsubInner{{.Name}} };
{{- else}}
                                    _entVal{{.Name}} = _vsubInner{{.Name}};
{{- end}}
{{- else if eq .MapVal "string"}}
                                    _entVal{{.Name}} = Encoding.UTF8.GetString(_entBin{{.Name}}.Slice(_ep{{.Name}}, (int)_vl{{.Name}}));
{{- else}}
                                    _entVal{{.Name}} = _entBin{{.Name}}.Slice(_ep{{.Name}}, (int)_vl{{.Name}}).ToArray();
{{- end}}
                                    _ep{{.Name}} += (int)_vl{{.Name}};
{{- else if or (eq .MapVal "float") (eq .MapVal "fixed32") (eq .MapVal "sfixed32")}}
                                    if (!TryReadFixed32(_entBin{{.Name}}, _ep{{.Name}}, out uint _vf32{{.Name}}))
                                        { _errMsg = "bad map {{.Name}} value"; goto Fail; }
{{- if eq .MapVal "float"}}
                                    _entVal{{.Name}} = BitConverter.UInt32BitsToSingle(_vf32{{.Name}}); _ep{{.Name}} += 4;
{{- else}}
                                    _entVal{{.Name}} = ({{.MapValCS}})_vf32{{.Name}}; _ep{{.Name}} += 4;
{{- end}}
{{- else if or (eq .MapVal "double") (eq .MapVal "fixed64") (eq .MapVal "sfixed64")}}
                                    if (!TryReadFixed64(_entBin{{.Name}}, _ep{{.Name}}, out ulong _vf64{{.Name}}))
                                        { _errMsg = "bad map {{.Name}} value"; goto Fail; }
{{- if eq .MapVal "double"}}
                                    _entVal{{.Name}} = BitConverter.UInt64BitsToDouble(_vf64{{.Name}}); _ep{{.Name}} += 8;
{{- else}}
                                    _entVal{{.Name}} = ({{.MapValCS}})_vf64{{.Name}}; _ep{{.Name}} += 8;
{{- end}}
{{- else}}
                                    if (!TryReadVarint(_entBin{{.Name}}, _ep{{.Name}}, out ulong _vv{{.Name}}, out int _vvb{{.Name}}))
                                        { _errMsg = "bad map {{.Name}} value"; goto Fail; }
{{- if eq .MapVal "bool"}}
                                    _entVal{{.Name}} = _vv{{.Name}} != 0; _ep{{.Name}} += _vvb{{.Name}};
{{- else if eq .MapVal "sint32"}}
                                    _entVal{{.Name}} = ZigZagDecode32(_vv{{.Name}}); _ep{{.Name}} += _vvb{{.Name}};
{{- else if eq .MapVal "sint64"}}
                                    _entVal{{.Name}} = ZigZagDecode64(_vv{{.Name}}); _ep{{.Name}} += _vvb{{.Name}};
{{- else}}
                                    _entVal{{.Name}} = ({{.MapValCS}})_vv{{.Name}}; _ep{{.Name}} += _vvb{{.Name}};
{{- end}}
{{- end}}
                                    break;
                                }
                                default:
                                {
                                    // [安全加固] 未知字段：字段号 0 非法（tag < 8）；跳过方式见 SkipUnknownField。
                                    if (_etag{{.Name}} < 8 || !SkipUnknownField(_entBin{{.Name}}, _ep{{.Name}}, (int)(_etag{{.Name}} & 7), out int _eskip{{.Name}}))
                                        { _errMsg = "bad map {{.Name}} entry"; goto Fail; }
                                    _ep{{.Name}} += _eskip{{.Name}};
                                    break;
                                }
                            }
                        }
                        _{{.Name}}Dict[_entKey{{.Name}}] = _entVal{{.Name}};
                    }
{{- else if .IsRepeated}}
                    {
{{- if or .IsPackable .IsEnum}}
                        _{{.Name}}List ??= new {{.LocalType}}();
                        // [安全加固] repeated 标量/枚举有两种合法编码：packed（LEN）和逐个元素（元素自身的 wire type），其他 wire type 报错。
                        if (_wireType == WireTypeLenDelim)
                        { // packed
                            if (!TryReadVarint(binary, _pos, out ulong _plen{{.Name}}, out int _plb{{.Name}}) || _plen{{.Name}} > (ulong)(binary.Length - _pos - _plb{{.Name}}))
                                { _errMsg = "bad packed {{.Name}}"; goto Fail; }
                            _pos += _plb{{.Name}};
                            // [安全加固] 只在 packed 数据范围内解码，最后一个元素不会越界读到后面的字段。
                            var _pk{{.Name}} = binary.Slice(_pos, (int)_plen{{.Name}});
                            _pos += (int)_plen{{.Name}};
{{- if .IsFixed32}}
                            // [安全加固] 定长 4 字节：总长度不是 4 的整数倍就是坏数据，一开始就拒绝；之后的读取不会失败。
                            if ((_pk{{.Name}}.Length & 3) != 0)
                                { _errMsg = "bad packed {{.Name}}: length is not a multiple of 4"; goto Fail; }
                            _{{.Name}}List.EnsureCapacity(_{{.Name}}List.Count + (_pk{{.Name}}.Length >> 2));
                            for (int _pi{{.Name}} = 0; _pi{{.Name}} < _pk{{.Name}}.Length; _pi{{.Name}} += 4)
                            {
                                TryReadFixed32(_pk{{.Name}}, _pi{{.Name}}, out uint _pf32{{.Name}});
{{- if eq .Type "float"}}
                                _{{.Name}}List.Add(BitConverter.UInt32BitsToSingle(_pf32{{.Name}}));
{{- else if eq .Type "sfixed32"}}
                                _{{.Name}}List.Add((int)_pf32{{.Name}});
{{- else}}
                                _{{.Name}}List.Add(_pf32{{.Name}});
{{- end}}
                            }
{{- else if .IsFixed64}}
                            // [安全加固] 定长 8 字节：总长度不是 8 的整数倍就是坏数据，一开始就拒绝；之后的读取不会失败。
                            if ((_pk{{.Name}}.Length & 7) != 0)
                                { _errMsg = "bad packed {{.Name}}: length is not a multiple of 8"; goto Fail; }
                            _{{.Name}}List.EnsureCapacity(_{{.Name}}List.Count + (_pk{{.Name}}.Length >> 3));
                            for (int _pi{{.Name}} = 0; _pi{{.Name}} < _pk{{.Name}}.Length; _pi{{.Name}} += 8)
                            {
                                TryReadFixed64(_pk{{.Name}}, _pi{{.Name}}, out ulong _pf64{{.Name}});
{{- if eq .Type "double"}}
                                _{{.Name}}List.Add(BitConverter.UInt64BitsToDouble(_pf64{{.Name}}));
{{- else if eq .Type "sfixed64"}}
                                _{{.Name}}List.Add((long)_pf64{{.Name}});
{{- else}}
                                _{{.Name}}List.Add(_pf64{{.Name}});
{{- end}}
                            }
{{- else}}
                            int _pi{{.Name}} = 0;
                            while (_pi{{.Name}} < _pk{{.Name}}.Length)
                            {
                                if (!TryReadVarint(_pk{{.Name}}, _pi{{.Name}}, out ulong _pv{{.Name}}, out int _pvb{{.Name}}))
                                    { _errMsg = "bad packed {{.Name}}"; goto Fail; }
{{- if .IsBool}}
                                _{{.Name}}List.Add(_pv{{.Name}} != 0);
{{- else if .IsSint32}}
                                _{{.Name}}List.Add(ZigZagDecode32(_pv{{.Name}}));
{{- else if .IsSint64}}
                                _{{.Name}}List.Add(ZigZagDecode64(_pv{{.Name}}));
{{- else}}
                                _{{.Name}}List.Add(({{.ElemTypeCS}})_pv{{.Name}});
{{- end}}
                                _pi{{.Name}} += _pvb{{.Name}};
                            }
{{- end}}
                        }
                        else if (_wireType == {{if .IsFixed32}}WireType32Bit{{else if .IsFixed64}}WireType64Bit{{else}}WireTypeVarint{{end}})
                        { // non-packed single element
{{- if .IsFixed32}}
                            if (!TryReadFixed32(binary, _pos, out uint _npf32{{.Name}}))
                                { _errMsg = "bad fixed32 {{.Name}}"; goto Fail; }
{{- if eq .Type "float"}}
                            _{{.Name}}List.Add(BitConverter.UInt32BitsToSingle(_npf32{{.Name}})); _pos += 4;
{{- else if eq .Type "sfixed32"}}
                            _{{.Name}}List.Add((int)_npf32{{.Name}}); _pos += 4;
{{- else}}
                            _{{.Name}}List.Add(_npf32{{.Name}}); _pos += 4;
{{- end}}
{{- else if .IsFixed64}}
                            if (!TryReadFixed64(binary, _pos, out ulong _npf64{{.Name}}))
                                { _errMsg = "bad fixed64 {{.Name}}"; goto Fail; }
{{- if eq .Type "double"}}
                            _{{.Name}}List.Add(BitConverter.UInt64BitsToDouble(_npf64{{.Name}})); _pos += 8;
{{- else if eq .Type "sfixed64"}}
                            _{{.Name}}List.Add((long)_npf64{{.Name}}); _pos += 8;
{{- else}}
                            _{{.Name}}List.Add(_npf64{{.Name}}); _pos += 8;
{{- end}}
{{- else if .IsBool}}
                            if (!TryReadVarint(binary, _pos, out ulong _npbool{{.Name}}, out int _npboolb{{.Name}}))
                                { _errMsg = "bad bool {{.Name}}"; goto Fail; }
                            _{{.Name}}List.Add(_npbool{{.Name}} != 0); _pos += _npboolb{{.Name}};
{{- else if .IsSint32}}
                            if (!TryReadVarint(binary, _pos, out ulong _npsz{{.Name}}, out int _npszb{{.Name}}))
                                { _errMsg = "bad sint32 {{.Name}}"; goto Fail; }
                            _{{.Name}}List.Add(ZigZagDecode32(_npsz{{.Name}})); _pos += _npszb{{.Name}};
{{- else if .IsSint64}}
                            if (!TryReadVarint(binary, _pos, out ulong _npsz64{{.Name}}, out int _npsz64b{{.Name}}))
                                { _errMsg = "bad sint64 {{.Name}}"; goto Fail; }
                            _{{.Name}}List.Add(ZigZagDecode64(_npsz64{{.Name}})); _pos += _npsz64b{{.Name}};
{{- else}}
                            if (!TryReadVarint(binary, _pos, out ulong _npv{{.Name}}, out int _npvb{{.Name}}))
                                { _errMsg = "bad varint {{.Name}}"; goto Fail; }
                            _{{.Name}}List.Add(({{.ElemTypeCS}})_npv{{.Name}}); _pos += _npvb{{.Name}};
{{- end}}
                        }
                        else
                            { _errMsg = "wrong wire type for field {{.Name}}"; goto Fail; }
{{- else}}
                        // repeated non-packable
                        if (_wireType != WireTypeLenDelim)
                            { _errMsg = "wrong wire type for field {{.Name}}"; goto Fail; }
                        _{{.Name}}List ??= new {{.LocalType}}();
                        // [安全加固] 先校验长度再切片。
                        if (!TryReadVarint(binary, _pos, out ulong _rlen{{.Name}}, out int _rlb{{.Name}}) || _rlen{{.Name}} > (ulong)(binary.Length - _pos - _rlb{{.Name}}))
                            { _errMsg = "bad element {{.Name}}"; goto Fail; }
                        _pos += _rlb{{.Name}};
{{- if .IsString}}
                        _{{.Name}}List.Add(Encoding.UTF8.GetString(binary.Slice(_pos, (int)_rlen{{.Name}})));
{{- else if .IsBytes}}
                        _{{.Name}}List.Add(binary.Slice(_pos, (int)_rlen{{.Name}}).ToArray());
{{- else}}
                        {{.ReadonlyElemTypeCS}} _rsub{{.Name}} = default;
                        var _rsuberr{{.Name}} = _rsub{{.Name}}.FromProtobuf(binary.Slice(_pos, (int)_rlen{{.Name}}), depth + 1);
                        if (_rsuberr{{.Name}}.Err()) return _rsuberr{{.Name}};
                        _{{.Name}}List.Add(_rsub{{.Name}});
{{- end}}
                        _pos += (int)_rlen{{.Name}};
{{- end}}
                    }
{{- else if .IsMsg}}
                    {
                        if (_wireType != WireTypeLenDelim)
                            { _errMsg = "wrong wire type for field {{.Name}}"; goto Fail; }
                        // [安全加固] 先校验长度再切片。
                        if (!TryReadVarint(binary, _pos, out ulong _mlen{{.Name}}, out int _mlb{{.Name}}) || _mlen{{.Name}} > (ulong)(binary.Length - _pos - _mlb{{.Name}}))
                            { _errMsg = "bad msg {{.Name}}"; goto Fail; }
                        _pos += _mlb{{.Name}};
{{- if .UseDirectWrapper}}
                        if (this.{{.Name}} == null) this.{{.Name}} = new {{.EffReadonlyType}}();
                        var _subErr{{.Name}} = this.{{.Name}}.Value.FromProtobuf(binary.Slice(_pos, (int)_mlen{{.Name}}), depth + 1);
{{- else}}
                        var _subErr{{.Name}} = this.{{.Name}}.FromProtobuf(binary.Slice(_pos, (int)_mlen{{.Name}}), depth + 1);
{{- end}}
                        if (_subErr{{.Name}}.Err()) return _subErr{{.Name}};
                        _pos += (int)_mlen{{.Name}};
                    }
{{- else if or .IsString .IsBytes}}
                    {
                        if (_wireType != WireTypeLenDelim)
                            { _errMsg = "wrong wire type for field {{.Name}}"; goto Fail; }
                        // [安全加固] 先校验长度再切片。
                        if (!TryReadVarint(binary, _pos, out ulong _slen{{.Name}}, out int _slb{{.Name}}) || _slen{{.Name}} > (ulong)(binary.Length - _pos - _slb{{.Name}}))
                            { _errMsg = "bad {{if .IsString}}string{{else}}bytes{{end}} {{.Name}}"; goto Fail; }
                        _pos += _slb{{.Name}};
{{- if .IsString}}
                        this.{{.Name}} = Encoding.UTF8.GetString(binary.Slice(_pos, (int)_slen{{.Name}}));
{{- else}}
                        this.{{.Name}} = binary.Slice(_pos, (int)_slen{{.Name}}).ToArray();
{{- end}}
                        _pos += (int)_slen{{.Name}};
                    }
{{- else if .IsFixed32}}
                    {
                        if (_wireType != WireType32Bit)
                            { _errMsg = "wrong wire type for field {{.Name}}"; goto Fail; }
                        if (!TryReadFixed32(binary, _pos, out uint _f32v{{.Name}}))
                            { _errMsg = "bad fixed32 {{.Name}}"; goto Fail; }
{{- if eq .Type "float"}}
                        this.{{.Name}} = BitConverter.UInt32BitsToSingle(_f32v{{.Name}});
{{- else if eq .Type "sfixed32"}}
                        this.{{.Name}} = (int)_f32v{{.Name}};
{{- else}}
                        this.{{.Name}} = _f32v{{.Name}};
{{- end}}
                        _pos += 4;
                    }
{{- else if .IsDecimal}}
                    {
                        if (_wireType != WireType64Bit)
                            { _errMsg = "wrong wire type for field {{.Name}}"; goto Fail; }
                        if (!TryReadFixed64(binary, _pos, out ulong _f64v{{.Name}}))
                            { _errMsg = "bad fixed64 {{.Name}}"; goto Fail; }
                        // [安全加固] (decimal)double 对 NaN、Infinity 和超过 decimal 范围的值会抛 OverflowException，先拒绝。
                        double _f64d{{.Name}} = BitConverter.UInt64BitsToDouble(_f64v{{.Name}});
                        if (!(Math.Abs(_f64d{{.Name}}) < 7.9e28))
                            { _errMsg = "decimal {{.Name}} out of range"; goto Fail; }
                        this.{{.Name}} = Math.Round((decimal)_f64d{{.Name}}, {{.DecimalRound}}, MidpointRounding.AwayFromZero);
                        _pos += 8;
                    }
{{- else if .IsFixed64}}
                    {
                        if (_wireType != WireType64Bit)
                            { _errMsg = "wrong wire type for field {{.Name}}"; goto Fail; }
                        if (!TryReadFixed64(binary, _pos, out ulong _f64v{{.Name}}))
                            { _errMsg = "bad fixed64 {{.Name}}"; goto Fail; }
{{- if eq .Type "double"}}
                        this.{{.Name}} = BitConverter.UInt64BitsToDouble(_f64v{{.Name}});
{{- else if eq .Type "sfixed64"}}
                        this.{{.Name}} = (long)_f64v{{.Name}};
{{- else}}
                        this.{{.Name}} = _f64v{{.Name}};
{{- end}}
                        _pos += 8;
                    }
{{- else if .IsBool}}
                    {
                        if (_wireType != WireTypeVarint)
                            { _errMsg = "wrong wire type for field {{.Name}}"; goto Fail; }
                        if (!TryReadVarint(binary, _pos, out ulong _boolv{{.Name}}, out int _boolb{{.Name}}))
                            { _errMsg = "bad bool {{.Name}}"; goto Fail; }
                        this.{{.Name}} = _boolv{{.Name}} != 0;
                        _pos += _boolb{{.Name}};
                    }
{{- else if .IsSint32}}
                    {
                        if (_wireType != WireTypeVarint)
                            { _errMsg = "wrong wire type for field {{.Name}}"; goto Fail; }
                        if (!TryReadVarint(binary, _pos, out ulong _sz32v{{.Name}}, out int _sz32b{{.Name}}))
                            { _errMsg = "bad sint32 {{.Name}}"; goto Fail; }
                        this.{{.Name}} = ZigZagDecode32(_sz32v{{.Name}});
                        _pos += _sz32b{{.Name}};
                    }
{{- else if .IsSint64}}
                    {
                        if (_wireType != WireTypeVarint)
                            { _errMsg = "wrong wire type for field {{.Name}}"; goto Fail; }
                        if (!TryReadVarint(binary, _pos, out ulong _sz64v{{.Name}}, out int _sz64b{{.Name}}))
                            { _errMsg = "bad sint64 {{.Name}}"; goto Fail; }
                        this.{{.Name}} = ZigZagDecode64(_sz64v{{.Name}});
                        _pos += _sz64b{{.Name}};
                    }
{{- else}}
                    {
                        // varint / enum
                        if (_wireType != WireTypeVarint)
                            { _errMsg = "wrong wire type for field {{.Name}}"; goto Fail; }
                        if (!TryReadVarint(binary, _pos, out ulong _varv{{.Name}}, out int _varb{{.Name}}))
                            { _errMsg = "bad varint {{.Name}}"; goto Fail; }
                        this.{{.Name}} = ({{.WriterType}})_varv{{.Name}};
                        _pos += _varb{{.Name}};
                    }
{{- end}}
                    break;
{{- end}}
                default:
                    // [安全加固] 未知字段：字段号 0 非法（tag < 8；上限 2^29-1 已由 tag <= uint.MaxValue 保证），
                    // 跳过方式见 SkipUnknownField。只在未知字段分支检查，已知字段没有额外开销。
                    if (_tagRaw < 8 || !SkipUnknownField(binary, _pos, _wireType, out int _skip))
                        { _errMsg = "invalid field number or truncated binary data"; goto Fail; }
                    _pos += _skip;
                    break;
            }
        }
{{- range .Fields}}
{{- if .IsMap}}
        this.{{.Name}} = _{{.Name}}Dict;
{{- else if .IsRepeated}}
        this.{{.Name}} = _{{.Name}}List;
{{- end}}
{{- end}}
        return default;
    Fail:
        return global::QiWa.Common.Error.WithLoc(1, _errMsg);
    }
{{- /* SkipUnknownField 放在这里，确保每个 message 只定义一次。 */}}

    /// <summary>[安全加固] 跳过一个未知字段。LEN 自己用 ulong 校验长度（QiWa.Common 0.2.5 之前版本的 SkipField
    /// 内部 (int)len 可能为负数，让读位置回退而死循环），其他 wire type 交给 SkipField。冷路径，不内联，保持 FromProtobuf 主体小。</summary>
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static bool SkipUnknownField(ReadOnlySpan<byte> buf, int pos, int wireType, out int skipped)
    {
        if (wireType == WireTypeLenDelim)
        {
            if (!TryReadVarint(buf, pos, out ulong len, out int lenBytes) || len > (ulong)(buf.Length - pos - lenBytes))
            {
                skipped = 0;
                return false;
            }
            skipped = lenBytes + (int)len;
            return true;
        }
        return SkipField(buf, pos, wireType, out skipped);
    }
}
{{end}}{{end}}
