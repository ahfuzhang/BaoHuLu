{{with csModel .}}
{{template "CsFileHeader" .}}
{{with .Msg}}
{{- $goName := .GoName}}
public partial struct {{$goName}}
{
    public readonly int ProtobufSize()
    {
        int _size = 0;
{{- range .Fields}}
{{- if .IsMap}}
        var _m{{.Name}} = {{.Name}};
        if (_m{{.Name}} != null)
        {
            foreach (var _kv{{.Name}} in _m{{.Name}})
            {
{{- if eq .MapKey "string"}}
                if (_kv{{.Name}}.Key == null) continue;
{{- end}}
                int _entrySize{{.Name}} = 0;
{{- if eq .MapKey "string"}}
                int _klen{{.Name}} = (_kv{{.Name}}.Key.Length > 0) ? Encoding.UTF8.GetByteCount(_kv{{.Name}}.Key) : 0;
                _entrySize{{.Name}} += {{tagSize 1 2}} /* TagSize(1, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_klen{{.Name}}) | 1UL) + 6) / 7 + (_klen{{.Name}}));
{{- else if eq .MapKey "bool"}}
                _entrySize{{.Name}} += {{tagSize 1 0}} /* TagSize(1, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)(_kv{{.Name}}.Key ? 1UL : 0UL) | 1UL) + 6) / 7;
{{- else if eq .MapKey "fixed32"}}
                _entrySize{{.Name}} += {{tagSize 1 5}} /* TagSize(1, 32bit=5) */ + 4;
{{- else if eq .MapKey "sfixed32"}}
                _entrySize{{.Name}} += {{tagSize 1 5}} /* TagSize(1, 32bit=5) */ + 4;
{{- else if eq .MapKey "fixed64"}}
                _entrySize{{.Name}} += {{tagSize 1 1}} /* TagSize(1, 64bit=1) */ + 8;
{{- else if eq .MapKey "sfixed64"}}
                _entrySize{{.Name}} += {{tagSize 1 1}} /* TagSize(1, 64bit=1) */ + 8;
{{- else if eq .MapKey "sint32"}}
                _entrySize{{.Name}} += {{tagSize 1 0}} /* TagSize(1, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)(ZigZagEncode32(_kv{{.Name}}.Key)) | 1UL) + 6) / 7;
{{- else if eq .MapKey "sint64"}}
                _entrySize{{.Name}} += {{tagSize 1 0}} /* TagSize(1, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)(ZigZagEncode64(_kv{{.Name}}.Key)) | 1UL) + 6) / 7;
{{- else}}
                _entrySize{{.Name}} += {{tagSize 1 0}} /* TagSize(1, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)((ulong)_kv{{.Name}}.Key) | 1UL) + 6) / 7;
{{- end}}
{{- if .MapValIsMsg}}
{{- if .UseMapValWrapper}}
                int _vsize{{.Name}} = _kv{{.Name}}.Value != null ? _kv{{.Name}}.Value.Value.ProtobufSize() : 0;
{{- else}}
                int _vsize{{.Name}} = _kv{{.Name}}.Value != null ? _kv{{.Name}}.Value.ProtobufSize() : 0;
{{- end}}
                _entrySize{{.Name}} += {{tagSize 2 2}} /* TagSize(2, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_vsize{{.Name}}) | 1UL) + 6) / 7 + (_vsize{{.Name}}));
{{- else if eq .MapVal "string"}}
                int _vlen{{.Name}} = _kv{{.Name}}.Value != null ? Encoding.UTF8.GetByteCount(_kv{{.Name}}.Value) : 0;
                _entrySize{{.Name}} += {{tagSize 2 2}} /* TagSize(2, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_vlen{{.Name}}) | 1UL) + 6) / 7 + (_vlen{{.Name}}));
{{- else if eq .MapVal "bytes"}}
                int _vlen{{.Name}} = _kv{{.Name}}.Value != null ? _kv{{.Name}}.Value.Length : 0;
                _entrySize{{.Name}} += {{tagSize 2 2}} /* TagSize(2, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_vlen{{.Name}}) | 1UL) + 6) / 7 + (_vlen{{.Name}}));
{{- else if eq .MapVal "double"}}
                _entrySize{{.Name}} += {{tagSize 2 1}} /* TagSize(2, 64bit=1) */ + 8;
{{- else if eq .MapVal "float"}}
                _entrySize{{.Name}} += {{tagSize 2 5}} /* TagSize(2, 32bit=5) */ + 4;
{{- else if eq .MapVal "fixed32"}}
                _entrySize{{.Name}} += {{tagSize 2 5}} /* TagSize(2, 32bit=5) */ + 4;
{{- else if eq .MapVal "sfixed32"}}
                _entrySize{{.Name}} += {{tagSize 2 5}} /* TagSize(2, 32bit=5) */ + 4;
{{- else if eq .MapVal "fixed64"}}
                _entrySize{{.Name}} += {{tagSize 2 1}} /* TagSize(2, 64bit=1) */ + 8;
{{- else if eq .MapVal "sfixed64"}}
                _entrySize{{.Name}} += {{tagSize 2 1}} /* TagSize(2, 64bit=1) */ + 8;
{{- else if eq .MapVal "sint32"}}
                _entrySize{{.Name}} += {{tagSize 2 0}} /* TagSize(2, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)(ZigZagEncode32(_kv{{.Name}}.Value)) | 1UL) + 6) / 7;
{{- else if eq .MapVal "sint64"}}
                _entrySize{{.Name}} += {{tagSize 2 0}} /* TagSize(2, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)(ZigZagEncode64(_kv{{.Name}}.Value)) | 1UL) + 6) / 7;
{{- else if eq .MapVal "bool"}}
                _entrySize{{.Name}} += {{tagSize 2 0}} /* TagSize(2, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)(_kv{{.Name}}.Value ? 1UL : 0UL) | 1UL) + 6) / 7;
{{- else}}
                _entrySize{{.Name}} += {{tagSize 2 0}} /* TagSize(2, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)((ulong)_kv{{.Name}}.Value) | 1UL) + 6) / 7;
{{- end}}
                _size += {{tagSize .Number 2}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_entrySize{{.Name}}) | 1UL) + 6) / 7 + (_entrySize{{.Name}}));
            }
        }
{{- else if .IsRepeated}}
        // One snapshot of the list: no enumerator (which throws if the list changes), and every pass below sees
        // the same elements.
        var _rs{{.Name}} = System.Runtime.InteropServices.CollectionsMarshal.AsSpan({{.Name}});
        if (_rs{{.Name}}.Length > 0)
        {
{{- if .IsPackable}}
{{- if .IsFixed32}}
            _size += {{tagSize .Number 2}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_rs{{.Name}}.Length * 4) | 1UL) + 6) / 7 + (_rs{{.Name}}.Length * 4));
{{- else if .IsFixed64}}
            _size += {{tagSize .Number 2}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_rs{{.Name}}.Length * 8) | 1UL) + 6) / 7 + (_rs{{.Name}}.Length * 8));
{{- else if .IsBool}}
            _size += {{tagSize .Number 2}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_rs{{.Name}}.Length) | 1UL) + 6) / 7 + (_rs{{.Name}}.Length));
{{- else if .IsSint32}}
            int _packed{{.Name}} = 0;
            foreach (var _pv{{.Name}} in _rs{{.Name}})
            {
                _packed{{.Name}} += (64 - BitOperations.LeadingZeroCount((ulong)(ZigZagEncode32(_pv{{.Name}})) | 1UL) + 6) / 7;
            }
            _size += {{tagSize .Number 2}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_packed{{.Name}}) | 1UL) + 6) / 7 + (_packed{{.Name}}));
{{- else if .IsSint64}}
            int _packed{{.Name}} = 0;
            foreach (var _pv{{.Name}} in _rs{{.Name}})
            {
                _packed{{.Name}} += (64 - BitOperations.LeadingZeroCount((ulong)(ZigZagEncode64(_pv{{.Name}})) | 1UL) + 6) / 7;
            }
            _size += {{tagSize .Number 2}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_packed{{.Name}}) | 1UL) + 6) / 7 + (_packed{{.Name}}));
{{- else}}
            int _packed{{.Name}} = 0;
            foreach (var _pv{{.Name}} in _rs{{.Name}})
            {
                _packed{{.Name}} += (64 - BitOperations.LeadingZeroCount((ulong)((ulong)_pv{{.Name}}) | 1UL) + 6) / 7;
            }
            _size += {{tagSize .Number 2}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_packed{{.Name}}) | 1UL) + 6) / 7 + (_packed{{.Name}}));
{{- end}}
{{- else if .IsString}}
            foreach (var _sv{{.Name}} in _rs{{.Name}})
            {
                int _len{{.Name}} = (_sv{{.Name}} != null && _sv{{.Name}}.Length > 0) ? Encoding.UTF8.GetByteCount(_sv{{.Name}}) : 0;
                _size += {{tagSize .Number 2}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_len{{.Name}}) | 1UL) + 6) / 7 + (_len{{.Name}}));
            }
{{- else if .IsBytes}}
            foreach (var _bv{{.Name}} in _rs{{.Name}})
            {
                int _len{{.Name}} = _bv{{.Name}} != null ? _bv{{.Name}}.Length : 0;
                _size += {{tagSize .Number 2}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_len{{.Name}}) | 1UL) + 6) / 7 + (_len{{.Name}}));
            }
{{- else if .ElemIsMsg}}
            foreach (var _mv{{.Name}} in _rs{{.Name}})
            {
                // Empty elements are encoded too: the element count and positions are part of the data.
                int _subSize{{.Name}} = _mv{{.Name}}.ProtobufSize();
                _size += {{tagSize .Number 2}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_subSize{{.Name}}) | 1UL) + 6) / 7 + (_subSize{{.Name}}));
            }
{{- else}}
            foreach (var _ev{{.Name}} in _rs{{.Name}})
            {
                _size += {{tagSize .Number 0}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)((ulong)_ev{{.Name}}) | 1UL) + 6) / 7;
            }
{{- end}}
        }
{{- else if .IsMsg}}
{{- if .UseDirectWrapper}}
        var _w{{.Name}} = {{.Name}};
        if (_w{{.Name}} != null)
        {
            int _subSize{{.Name}} = _w{{.Name}}.Value.ProtobufSize();
            if (_subSize{{.Name}} > 0)
                _size += {{tagSize .Number 2}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_subSize{{.Name}}) | 1UL) + 6) / 7 + (_subSize{{.Name}}));
        }
{{- else}}
        {
            int _subSize{{.Name}} = {{.Name}}.ProtobufSize();
            if (_subSize{{.Name}} > 0)
                _size += {{tagSize .Number 2}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_subSize{{.Name}}) | 1UL) + 6) / 7 + (_subSize{{.Name}}));
        }
{{- end}}
{{- else if .IsString}}
        var _sv{{.Name}} = {{.Name}};
        if (!string.IsNullOrEmpty(_sv{{.Name}}))
        {
            int _len{{.Name}} = Encoding.UTF8.GetByteCount(_sv{{.Name}});
            _size += {{tagSize .Number 2}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_len{{.Name}}) | 1UL) + 6) / 7 + (_len{{.Name}}));
        }
{{- else if .IsBytes}}
        var _bv{{.Name}} = {{.Name}};
        if (_bv{{.Name}} != null && _bv{{.Name}}.Length > 0)
        {
            _size += {{tagSize .Number 2}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_bv{{.Name}}.Length) | 1UL) + 6) / 7 + (_bv{{.Name}}.Length));
        }
{{- else if .IsBool}}
        if ({{.Name}})
        {
            _size += {{tagSize .Number 0}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, Varint=0) */ + 1;
        }
{{- else if .IsFixed32}}
        if ({{.Name}} != {{csDefault .WriterType}})
        {
            _size += {{tagSize .Number 5}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, 32bit=5) */ + 4;
        }
{{- else if .IsDecimal}}
        if ({{.Name}} != 0m)
        {
            _size += {{tagSize .Number 1}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, 64bit=1) */ + 8;
        }
{{- else if .IsFixed64}}
        if ({{.Name}} != {{csDefault .WriterType}})
        {
            _size += {{tagSize .Number 1}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, 64bit=1) */ + 8;
        }
{{- else if .IsSint32}}
        if ({{.Name}} != 0)
        {
            _size += {{tagSize .Number 0}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)(ZigZagEncode32({{.Name}})) | 1UL) + 6) / 7;
        }
{{- else if .IsSint64}}
        if ({{.Name}} != 0)
        {
            _size += {{tagSize .Number 0}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)(ZigZagEncode64({{.Name}})) | 1UL) + 6) / 7;
        }
{{- else if .IsEnum}}
        if ((int){{.Name}} != 0)
        {
            _size += {{tagSize .Number 0}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)((ulong)(int){{.Name}}) | 1UL) + 6) / 7;
        }
{{- else}}
        if ({{.Name}} != {{csDefault .WriterType}})
        {
            _size += {{tagSize .Number 0}} /* TagSize({{$goName}}Tags.Tag{{.Name}}, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)((ulong){{.Name}}) | 1UL) + 6) / 7;
        }
{{- end}}
{{- end}}
        return _size;
    }

{{- /*
  ToProtobuf 的容量预留策略（先预留，后写入，写入时不再逐次检查容量）。ToProtobuf 永远成功、不抛异常：
  - 所有预留都通过 _PbReserve / _PbRoom：空间不够就扩容（_PbGrow），default(RentedBuffer)（Data 为 null）当作空缓冲区处理。
  - 计算长度和写入用的是同一份值：string/bytes/wrapper 引用先读到局部变量，List 先取一次 CollectionsMarshal.AsSpan 快照
    （不用枚举器：List 被修改时枚举器会抛异常）。唯一的两遍写入（packed varint：先算长度再写）在第二遍逐元素检查空间。
  - 嵌套 message 自己预留自己的空间；它写的比 ProtobufSize 多时（例如另一个线程在改它），后面的预留照样扩容，不会失败。
  - _scalarMax：所有定长标量字段（bool/varint/enum/fixed32/fixed64/decimal）最多能写的字节数之和，
    每个字段按 tag 长度 + 值的最大长度（varint 10、fixed64 8、fixed32 4、bool 1）计算，生成时就是常量。
    每个标量段入口 _PbRoom(_scalarMax) 一次，段内的标量字段都不需要再检查容量。
  - 变长字段（string/bytes/message/repeated/map entry）写入前先 _PbReserve(_scalarMax + 本字段的精确上界)。
    多预留 _scalarMax 是为了保证：变长字段用掉自己那部分之后，剩余空间仍然 >= 后面标量字段的需要。
    （不变式：任何时刻剩余空间 >= 尚未写入的标量字段的上界之和。）
  - 长度前缀是 int，varint 最多 5 字节；tag 在生成时编码成常量字节（csPutTag），长度为 tagSize。
  - 嵌套 message 的 ToProtobuf 会为自己再做预留。变长字段通过 Span<byte> 写入，数组边界检查仍然有效。
  - 连续的标量字段（标量段）通过 ref byte _d + nint _p 写入，不做逐次边界检查：段入口的 _PbRoom 会独立地
    （不依赖前面的 Extend，也不依赖 ProtobufSize 与嵌套 message 实际写入是否一致）检查剩余空间 >= _scalarMax，
    不满足就扩容；段内所有写入的总长度 <= _scalarMax（生成时计算的常量），所以不会越界，也不会写坏内存。
  - 标量字段的值先读到局部变量 _v<字段名>：通过 ref byte 写入后，JIT 无法证明 this 没有被改写，不读到局部变量就会重复加载。
*/ -}}
{{- $scalarMax := 0}}
{{- range .Fields}}
{{- if not (or .IsMap .IsRepeated .IsMsg .IsString .IsBytes)}}
{{- if .IsBool}}{{$scalarMax = add $scalarMax (add (tagSize .Number 0) 1)}}
{{- else if .IsFixed32}}{{$scalarMax = add $scalarMax (add (tagSize .Number 5) 4)}}
{{- else if or .IsFixed64 .IsDecimal}}{{$scalarMax = add $scalarMax (add (tagSize .Number 1) 8)}}
{{- else}}{{$scalarMax = add $scalarMax (add (tagSize .Number 0) 10)}}
{{- end}}
{{- end}}
{{- end}}
{{- $sm := ""}}{{if gt $scalarMax 0}}{{$sm = "_scalarMax + "}}{{end}}

    public readonly Error ToProtobuf(ref RentedBuffer buf)
    {
        // Capacity is reserved before writing (growing the buffer if needed, never failing), and the writes skip the
        // per-write capacity checks.
{{- if gt $scalarMax 0}}
        // _scalarMax bounds what all fixed-size scalar fields can write (tag + at most 10/8/4/1 value bytes each).
        // Every run of scalar fields starts with _PbRoom(ref buf, _scalarMax); every variable-length field reserves
        // its exact bound plus _scalarMax, so the scalar fields after it usually need no growing. Nested messages
        // reserve their own room as well.
        const int _scalarMax = {{$scalarMax}};
{{- else}}
        // Every field reserves its exact bound before it is written. Nested messages reserve their own room as well.
{{- end}}
        // Writes go through a local cursor (Span<byte> _s over the reserved room + int _p; in a run of scalar fields
        // ref byte _d + nint _p over room made sure of once by _PbRoom) and buf.Length is updated
        // once per group of writes: the JIT keeps _p in a register instead of loading and storing buf.Length for
        // every byte. buf.Length is always brought up to date before a nested ToProtobuf(ref buf) call.
{{- $inRun := false}}
{{- range .Fields}}
{{- $scalar := not (or .IsMap .IsRepeated .IsMsg .IsString .IsBytes)}}
{{- if and $scalar (not $inRun)}}
        {
            // consecutive fixed-size scalar fields, covered by _scalarMax: _PbRoom makes sure of the room once, the writes
            // below go through ref byte _d + nint _p without per-write bounds checks.
            ref byte _d = ref _PbRoom(ref buf, _scalarMax);
            nint _p = 0;
{{- $inRun = true}}
{{- else if and (not $scalar) $inRun}}
            System.Diagnostics.Debug.Assert(_p <= _scalarMax, "a scalar run wrote more than _scalarMax bytes");
            buf.Length += (int)_p;
        }
{{- $inRun = false}}
{{- end}}
{{- if .IsMap}}
        var _m{{.Name}} = {{.Name}};
        if (_m{{.Name}} != null)
        {
            foreach (var _kv{{.Name}} in _m{{.Name}})
            {
{{- if eq .MapKey "string"}}
                if (_kv{{.Name}}.Key == null) continue;
{{- end}}
                int _entrySize{{.Name}} = 0;
{{- if eq .MapKey "string"}}
                int _klen{{.Name}} = (_kv{{.Name}}.Key.Length > 0) ? Encoding.UTF8.GetByteCount(_kv{{.Name}}.Key) : 0;
                _entrySize{{.Name}} += {{tagSize 1 2}} /* TagSize(1, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_klen{{.Name}}) | 1UL) + 6) / 7 + (_klen{{.Name}}));
{{- else if eq .MapKey "bool"}}
                _entrySize{{.Name}} += {{tagSize 1 0}} /* TagSize(1, Varint=0) */ + 1;
{{- else if or (eq .MapKey "fixed32") (eq .MapKey "sfixed32")}}
                _entrySize{{.Name}} += {{tagSize 1 5}} /* TagSize(1, 32bit=5) */ + 4;
{{- else if or (eq .MapKey "fixed64") (eq .MapKey "sfixed64")}}
                _entrySize{{.Name}} += {{tagSize 1 1}} /* TagSize(1, 64bit=1) */ + 8;
{{- else if eq .MapKey "sint32"}}
                _entrySize{{.Name}} += {{tagSize 1 0}} /* TagSize(1, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)(ZigZagEncode32(_kv{{.Name}}.Key)) | 1UL) + 6) / 7;
{{- else if eq .MapKey "sint64"}}
                _entrySize{{.Name}} += {{tagSize 1 0}} /* TagSize(1, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)(ZigZagEncode64(_kv{{.Name}}.Key)) | 1UL) + 6) / 7;
{{- else}}
                _entrySize{{.Name}} += {{tagSize 1 0}} /* TagSize(1, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)((ulong)_kv{{.Name}}.Key) | 1UL) + 6) / 7;
{{- end}}
{{- if .MapValIsMsg}}
{{- if .UseMapValWrapper}}
                int _valMsgSize{{.Name}} = _kv{{.Name}}.Value != null ? _kv{{.Name}}.Value.Value.ProtobufSize() : 0;
{{- else}}
                int _valMsgSize{{.Name}} = _kv{{.Name}}.Value != null ? _kv{{.Name}}.Value.ProtobufSize() : 0;
{{- end}}
                _entrySize{{.Name}} += {{tagSize 2 2}} /* TagSize(2, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_valMsgSize{{.Name}}) | 1UL) + 6) / 7 + (_valMsgSize{{.Name}}));
{{- else if eq .MapVal "string"}}
                int _vlen{{.Name}} = (_kv{{.Name}}.Value != null && _kv{{.Name}}.Value.Length > 0) ? Encoding.UTF8.GetByteCount(_kv{{.Name}}.Value) : 0;
                _entrySize{{.Name}} += {{tagSize 2 2}} /* TagSize(2, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_vlen{{.Name}}) | 1UL) + 6) / 7 + (_vlen{{.Name}}));
{{- else if eq .MapVal "bytes"}}
                int _vlen{{.Name}} = _kv{{.Name}}.Value != null ? _kv{{.Name}}.Value.Length : 0;
                _entrySize{{.Name}} += {{tagSize 2 2}} /* TagSize(2, LenDelim=2) */ + ((64 - BitOperations.LeadingZeroCount((ulong)(_vlen{{.Name}}) | 1UL) + 6) / 7 + (_vlen{{.Name}}));
{{- else if or (eq .MapVal "double") (eq .MapVal "fixed64") (eq .MapVal "sfixed64")}}
                _entrySize{{.Name}} += {{tagSize 2 1}} /* TagSize(2, 64bit=1) */ + 8;
{{- else if or (eq .MapVal "float") (eq .MapVal "fixed32") (eq .MapVal "sfixed32")}}
                _entrySize{{.Name}} += {{tagSize 2 5}} /* TagSize(2, 32bit=5) */ + 4;
{{- else if eq .MapVal "sint32"}}
                _entrySize{{.Name}} += {{tagSize 2 0}} /* TagSize(2, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)(ZigZagEncode32(_kv{{.Name}}.Value)) | 1UL) + 6) / 7;
{{- else if eq .MapVal "sint64"}}
                _entrySize{{.Name}} += {{tagSize 2 0}} /* TagSize(2, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)(ZigZagEncode64(_kv{{.Name}}.Value)) | 1UL) + 6) / 7;
{{- else if eq .MapVal "bool"}}
                _entrySize{{.Name}} += {{tagSize 2 0}} /* TagSize(2, Varint=0) */ + 1;
{{- else}}
                _entrySize{{.Name}} += {{tagSize 2 0}} /* TagSize(2, Varint=0) */ + (64 - BitOperations.LeadingZeroCount((ulong)((ulong)_kv{{.Name}}.Value) | 1UL) + 6) / 7;
{{- end}}
                // tag + entry length (varint, <= 5 bytes) + entry
                _PbReserve(ref buf, {{$sm}}{{tagSize .Number 2}} + 5 + _entrySize{{.Name}});
                Span<byte> _s = buf.Data.AsSpan(buf.Length);
                int _p = 0;
                {{csSpanTag .Number 2}} // {{$goName}}Tags.Tag{{.Name}}, LEN
                _p = _PbPutVarint(_s, _p, (ulong)_entrySize{{.Name}});
                // key (field 1)
{{- if eq .MapKey "string"}}
                {{csSpanTag 1 2}}
                _p = _PbPutVarint(_s, _p, (ulong)_klen{{.Name}});
                if (_klen{{.Name}} > 0) _p += Encoding.UTF8.GetBytes(_kv{{.Name}}.Key, _s.Slice(_p));
{{- else if eq .MapKey "bool"}}
                {{csSpanTag 1 0}}
                _s[_p++] = _kv{{.Name}}.Key ? (byte)1 : (byte)0;
{{- else if or (eq .MapKey "fixed32") (eq .MapKey "sfixed32")}}
                {{csSpanTag 1 5}}
                BinaryPrimitives.Write{{if eq .MapKey "sfixed32"}}Int32{{else}}UInt32{{end}}LittleEndian(_s.Slice(_p), _kv{{.Name}}.Key);
                _p += 4;
{{- else if or (eq .MapKey "fixed64") (eq .MapKey "sfixed64")}}
                {{csSpanTag 1 1}}
                BinaryPrimitives.Write{{if eq .MapKey "sfixed64"}}Int64{{else}}UInt64{{end}}LittleEndian(_s.Slice(_p), _kv{{.Name}}.Key);
                _p += 8;
{{- else if eq .MapKey "sint32"}}
                {{csSpanTag 1 0}}
                _p = _PbPutVarint(_s, _p, ZigZagEncode32(_kv{{.Name}}.Key));
{{- else if eq .MapKey "sint64"}}
                {{csSpanTag 1 0}}
                _p = _PbPutVarint(_s, _p, ZigZagEncode64(_kv{{.Name}}.Key));
{{- else}}
                {{csSpanTag 1 0}}
                _p = _PbPutVarint(_s, _p, (ulong)_kv{{.Name}}.Key);
{{- end}}
                // value (field 2)
{{- if .MapValIsMsg}}
                {{csSpanTag 2 2}}
                _p = _PbPutVarint(_s, _p, (ulong)_valMsgSize{{.Name}});
                buf.Length += _p; // before the nested call, which appends through buf
                if (_valMsgSize{{.Name}} > 0)
                {
{{- if .UseMapValWrapper}}
                    _kv{{.Name}}.Value.Value.ToProtobuf(ref buf);
{{- else}}
                    _kv{{.Name}}.Value.ToProtobuf(ref buf);
{{- end}}
                }
{{- else}}
{{- if eq .MapVal "string"}}
                {{csSpanTag 2 2}}
                _p = _PbPutVarint(_s, _p, (ulong)_vlen{{.Name}});
                if (_vlen{{.Name}} > 0) _p += Encoding.UTF8.GetBytes(_kv{{.Name}}.Value!, _s.Slice(_p)); // _vlen > 0 implies non-null
{{- else if eq .MapVal "bytes"}}
                {{csSpanTag 2 2}}
                _p = _PbPutVarint(_s, _p, (ulong)_vlen{{.Name}});
                if (_vlen{{.Name}} > 0) // _vlen > 0 implies non-null
                {
                    _kv{{.Name}}.Value!.CopyTo(_s.Slice(_p));
                    _p += _vlen{{.Name}};
                }
{{- else if or (eq .MapVal "double") (eq .MapVal "fixed64") (eq .MapVal "sfixed64")}}
                {{csSpanTag 2 1}}
                BinaryPrimitives.Write{{if eq .MapVal "double"}}Double{{else if eq .MapVal "sfixed64"}}Int64{{else}}UInt64{{end}}LittleEndian(_s.Slice(_p), _kv{{.Name}}.Value);
                _p += 8;
{{- else if or (eq .MapVal "float") (eq .MapVal "fixed32") (eq .MapVal "sfixed32")}}
                {{csSpanTag 2 5}}
                BinaryPrimitives.Write{{if eq .MapVal "float"}}Single{{else if eq .MapVal "sfixed32"}}Int32{{else}}UInt32{{end}}LittleEndian(_s.Slice(_p), _kv{{.Name}}.Value);
                _p += 4;
{{- else if eq .MapVal "sint32"}}
                {{csSpanTag 2 0}}
                _p = _PbPutVarint(_s, _p, ZigZagEncode32(_kv{{.Name}}.Value));
{{- else if eq .MapVal "sint64"}}
                {{csSpanTag 2 0}}
                _p = _PbPutVarint(_s, _p, ZigZagEncode64(_kv{{.Name}}.Value));
{{- else if eq .MapVal "bool"}}
                {{csSpanTag 2 0}}
                _s[_p++] = _kv{{.Name}}.Value ? (byte)1 : (byte)0;
{{- else}}
                {{csSpanTag 2 0}}
                _p = _PbPutVarint(_s, _p, (ulong)_kv{{.Name}}.Value);
{{- end}}
                buf.Length += _p;
{{- end}}
            }
        }
{{- else if .IsRepeated}}
        // One snapshot of the list: no enumerator (which throws if the list changes), and every pass below sees
        // the same elements.
        var _rs{{.Name}} = System.Runtime.InteropServices.CollectionsMarshal.AsSpan({{.Name}});
        if (_rs{{.Name}}.Length > 0)
        {
{{- if .IsPackable}}
{{- if or .IsFixed32 .IsFixed64}}
{{- $width := 4}}{{if .IsFixed64}}{{$width = 8}}{{end}}
            int _plen{{.Name}} = _rs{{.Name}}.Length * {{$width}};
            _PbReserve(ref buf, {{$sm}}{{tagSize .Number 2}} + 5 + _plen{{.Name}});
            Span<byte> _s = buf.Data.AsSpan(buf.Length);
            int _p = 0;
            {{csSpanTag .Number 2}} // {{$goName}}Tags.Tag{{.Name}}, LEN (packed)
            _p = _PbPutVarint(_s, _p, (ulong)_plen{{.Name}});
            Span<byte> _pdst{{.Name}} = _s.Slice(_p, _plen{{.Name}});
            if (BitConverter.IsLittleEndian)
            {
                // The in-memory layout of the elements already is the little-endian wire format.
                System.Runtime.InteropServices.MemoryMarshal.AsBytes(_rs{{.Name}}).CopyTo(_pdst{{.Name}});
            }
            else
            {
                int _poff{{.Name}} = 0;
                foreach (var _pv{{.Name}} in _rs{{.Name}})
                {
                    BinaryPrimitives.Write{{if eq .Type "float"}}Single{{else if eq .Type "double"}}Double{{else if eq .Type "fixed32"}}UInt32{{else if eq .Type "sfixed32"}}Int32{{else if eq .Type "fixed64"}}UInt64{{else}}Int64{{end}}LittleEndian(_pdst{{.Name}}.Slice(_poff{{.Name}}), _pv{{.Name}});
                    _poff{{.Name}} += {{$width}};
                }
            }
            buf.Length += _p + _plen{{.Name}};
{{- else if .IsBool}}
            _PbReserve(ref buf, {{$sm}}{{tagSize .Number 2}} + 5 + _rs{{.Name}}.Length);
            Span<byte> _s = buf.Data.AsSpan(buf.Length);
            int _p = 0;
            {{csSpanTag .Number 2}} // {{$goName}}Tags.Tag{{.Name}}, LEN (packed)
            _p = _PbPutVarint(_s, _p, (ulong)_rs{{.Name}}.Length);
            foreach (var _pv{{.Name}} in _rs{{.Name}})
                _s[_p++] = _pv{{.Name}} ? (byte)1 : (byte)0;
            buf.Length += _p;
{{- else}}
{{- $enc := printf "(ulong)_pv%s" .Name}}
{{- if .IsSint32}}{{$enc = printf "ZigZagEncode32(_pv%s)" .Name}}{{else if .IsSint64}}{{$enc = printf "ZigZagEncode64(_pv%s)" .Name}}{{end}}
            int _len{{.Name}} = 0;
            foreach (var _pv{{.Name}} in _rs{{.Name}})
                _len{{.Name}} += (64 - BitOperations.LeadingZeroCount({{$enc}} | 1UL) + 6) / 7;
            // + 10: with unchanged elements the room before every element is >= 10 more than what is left to write,
            // so the per-element check below never grows the buffer.
            _PbReserve(ref buf, {{$sm}}{{tagSize .Number 2}} + 5 + _len{{.Name}} + 10);
            Span<byte> _s = buf.Data.AsSpan(buf.Length);
            int _p = 0;
            {{csSpanTag .Number 2}} // {{$goName}}Tags.Tag{{.Name}}, LEN (packed)
            _p = _PbPutVarint(_s, _p, (ulong)_len{{.Name}});
            foreach (var _pv{{.Name}} in _rs{{.Name}})
            {
                if (_s.Length - _p < 10)
                {
                    // Only reached if an element changed after the size pass: grow instead of writing past the room.
                    buf.Length += _p;
                    _PbReserve(ref buf, 10);
                    _s = buf.Data.AsSpan(buf.Length);
                    _p = 0;
                }
                _p = _PbPutVarint(_s, _p, {{$enc}});
            }
            buf.Length += _p;
{{- end}}
{{- else if .IsString}}
            foreach (var _sv{{.Name}} in _rs{{.Name}})
            {
                int _len{{.Name}} = (_sv{{.Name}} != null && _sv{{.Name}}.Length > 0) ? Encoding.UTF8.GetByteCount(_sv{{.Name}}) : 0;
                _PbReserve(ref buf, {{$sm}}{{tagSize .Number 2}} + 5 + _len{{.Name}});
                Span<byte> _s = buf.Data.AsSpan(buf.Length);
                int _p = 0;
                {{csSpanTag .Number 2}} // {{$goName}}Tags.Tag{{.Name}}, LEN
                _p = _PbPutVarint(_s, _p, (ulong)_len{{.Name}});
                if (_len{{.Name}} > 0) _p += Encoding.UTF8.GetBytes(_sv{{.Name}}!, _s.Slice(_p)); // _len > 0 implies non-null
                buf.Length += _p;
            }
{{- else if .IsBytes}}
            foreach (var _bv{{.Name}} in _rs{{.Name}})
            {
                int _len{{.Name}} = _bv{{.Name}} != null ? _bv{{.Name}}.Length : 0;
                _PbReserve(ref buf, {{$sm}}{{tagSize .Number 2}} + 5 + _len{{.Name}});
                Span<byte> _s = buf.Data.AsSpan(buf.Length);
                int _p = 0;
                {{csSpanTag .Number 2}} // {{$goName}}Tags.Tag{{.Name}}, LEN
                _p = _PbPutVarint(_s, _p, (ulong)_len{{.Name}});
                if (_len{{.Name}} > 0) // _len > 0 implies non-null
                {
                    _bv{{.Name}}!.CopyTo(_s.Slice(_p));
                    _p += _len{{.Name}};
                }
                buf.Length += _p;
            }
{{- else if .ElemIsMsg}}
            foreach (var _mv{{.Name}} in _rs{{.Name}})
            {
                int len = _mv{{.Name}}.ProtobufSize();
                _PbReserve(ref buf, {{$sm}}{{tagSize .Number 2}} + 5 + len);
                Span<byte> _s = buf.Data.AsSpan(buf.Length);
                int _p = 0;
                {{csSpanTag .Number 2}} // {{$goName}}Tags.Tag{{.Name}}, LEN
                _p = _PbPutVarint(_s, _p, (ulong)len);
                buf.Length += _p; // before the nested call, which appends through buf
                if (len > 0) _mv{{.Name}}.ToProtobuf(ref buf);
            }
{{- else}}
            // tag + varint (<= 10 bytes) per element
            _PbReserve(ref buf, {{$sm}}_rs{{.Name}}.Length * ({{tagSize .Number 0}} + 10));
            Span<byte> _s = buf.Data.AsSpan(buf.Length);
            int _p = 0;
            foreach (var _ev{{.Name}} in _rs{{.Name}})
            {
                {{csSpanTag .Number 0}} // {{$goName}}Tags.Tag{{.Name}}, VARINT
                _p = _PbPutVarint(_s, _p, (ulong)_ev{{.Name}});
            }
            buf.Length += _p;
{{- end}}
        }
{{- else if .IsMsg}}
{{- $recv := .Name}}{{if .UseDirectWrapper}}{{$recv = printf "_w%s.Value" .Name}}{{end}}
{{- if .UseDirectWrapper}}
        var _w{{.Name}} = {{.Name}};
        if (_w{{.Name}} != null)
{{- end}}
        {
            int len = {{$recv}}.ProtobufSize();
            if (len > 0)
            {
                _PbReserve(ref buf, {{$sm}}{{tagSize .Number 2}} + 5 + len);
                Span<byte> _s = buf.Data.AsSpan(buf.Length);
                int _p = 0;
                {{csSpanTag .Number 2}} // {{$goName}}Tags.Tag{{.Name}}, LEN
                _p = _PbPutVarint(_s, _p, (ulong)len);
                buf.Length += _p; // before the nested call, which appends through buf
                {{$recv}}.ToProtobuf(ref buf);
            }
        }
{{- else if .IsString}}
        var _sv{{.Name}} = {{.Name}};
        if (!string.IsNullOrEmpty(_sv{{.Name}}))
        {
            int _len{{.Name}} = Encoding.UTF8.GetByteCount(_sv{{.Name}});
            _PbReserve(ref buf, {{$sm}}{{tagSize .Number 2}} + 5 + _len{{.Name}});
            Span<byte> _s = buf.Data.AsSpan(buf.Length);
            int _p = 0;
            {{csSpanTag .Number 2}} // {{$goName}}Tags.Tag{{.Name}}, LEN
            _p = _PbPutVarint(_s, _p, (ulong)_len{{.Name}});
            _p += Encoding.UTF8.GetBytes(_sv{{.Name}}, _s.Slice(_p));
            buf.Length += _p;
        }
{{- else if .IsBytes}}
        var _bv{{.Name}} = {{.Name}};
        if (_bv{{.Name}} != null && _bv{{.Name}}.Length > 0)
        {
            _PbReserve(ref buf, {{$sm}}{{tagSize .Number 2}} + 5 + _bv{{.Name}}.Length);
            Span<byte> _s = buf.Data.AsSpan(buf.Length);
            int _p = 0;
            {{csSpanTag .Number 2}} // {{$goName}}Tags.Tag{{.Name}}, LEN
            _p = _PbPutVarint(_s, _p, (ulong)_bv{{.Name}}.Length);
            _bv{{.Name}}.CopyTo(_s.Slice(_p));
            buf.Length += _p + _bv{{.Name}}.Length;
        }
{{- else if .IsBool}}
            if ({{.Name}})
            {
                {{csRefTagVarint .Number "1UL"}} // {{$goName}}Tags.Tag{{.Name}}, VARINT
            }
{{- else if .IsFixed32}}
            var _v{{.Name}} = {{.Name}};
            if (_v{{.Name}} != {{csDefault .WriterType}})
            {
                {{csRefTag .Number 5}} // {{$goName}}Tags.Tag{{.Name}}, I32
                _PbPut32(ref _d, _p, {{if eq .Type "float"}}BitConverter.SingleToUInt32Bits(_v{{.Name}}){{else}}(uint)_v{{.Name}}{{end}});
                _p += 4;
            }
{{- else if .IsDecimal}}
            var _v{{.Name}} = {{.Name}};
            if (_v{{.Name}} != 0m)
            {
                {{csRefTag .Number 1}} // {{$goName}}Tags.Tag{{.Name}}, I64
                _PbPut64(ref _d, _p, BitConverter.DoubleToUInt64Bits((double)Math.Round(_v{{.Name}}, {{.DecimalRound}}, MidpointRounding.AwayFromZero)));
                _p += 8;
            }
{{- else if .IsFixed64}}
            var _v{{.Name}} = {{.Name}};
            if (_v{{.Name}} != {{csDefault .WriterType}})
            {
                {{csRefTag .Number 1}} // {{$goName}}Tags.Tag{{.Name}}, I64
                _PbPut64(ref _d, _p, {{if eq .Type "double"}}BitConverter.DoubleToUInt64Bits(_v{{.Name}}){{else}}(ulong)_v{{.Name}}{{end}});
                _p += 8;
            }
{{- else if .IsSint32}}
            var _v{{.Name}} = {{.Name}};
            if (_v{{.Name}} != 0)
            {
                {{csRefTagVarint .Number (printf "ZigZagEncode32(_v%s)" .Name)}} // {{$goName}}Tags.Tag{{.Name}}, VARINT
            }
{{- else if .IsSint64}}
            var _v{{.Name}} = {{.Name}};
            if (_v{{.Name}} != 0)
            {
                {{csRefTagVarint .Number (printf "ZigZagEncode64(_v%s)" .Name)}} // {{$goName}}Tags.Tag{{.Name}}, VARINT
            }
{{- else if .IsEnum}}
            int _v{{.Name}} = (int){{.Name}};
            if (_v{{.Name}} != 0)
            {
                {{csRefTagVarint .Number (printf "(ulong)_v%s" .Name)}} // {{$goName}}Tags.Tag{{.Name}}, VARINT
            }
{{- else}}
            var _v{{.Name}} = {{.Name}};
            if (_v{{.Name}} != {{csDefault .WriterType}})
            {
                {{csRefTagVarint .Number (printf "(ulong)_v%s" .Name)}} // {{$goName}}Tags.Tag{{.Name}}, VARINT
            }
{{- end}}
{{- end}}
{{- if $inRun}}
            System.Diagnostics.Debug.Assert(_p <= _scalarMax, "a scalar run wrote more than _scalarMax bytes");
            buf.Length += (int)_p;
        }
{{- end}}
        return default;
    }

    /// <summary>Writes a varint at s[p..] and returns the new position. One-byte values (the common case) take an
    /// inlined fast path; longer values go through <see cref="_PbPutVarintSlow"/>, which is kept out of line so the
    /// inlined code stays small.</summary>
    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining)]
    private static int _PbPutVarint(Span<byte> s, int p, ulong value)
    {
        if (value < 0x80)
        {
            s[p] = (byte)value;
            return p + 1;
        }
        return _PbPutVarintSlow(s, p, value);
    }

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static int _PbPutVarintSlow(Span<byte> s, int p, ulong value)
    {
        while (value >= 0x80)
        {
            s[p++] = (byte)(value | 0x80);
            value >>= 7;
        }
        s[p++] = (byte)value;
        return p;
    }


    // ── Reserving room: ToProtobuf never fails ─────────────────────────────────────────────────────────────────
    // Every write is preceded by _PbReserve (or _PbRoom), and a short room always means growing the buffer, never an
    // error or an exception: not for default(RentedBuffer) (no array yet), and not when a nested message writes more
    // than its ProtobufSize (for example because another thread changed it). Sizes are computed from values that
    // were read once into locals (strings, bytes, wrapper references, list snapshots), so a write never needs more
    // than what was reserved for it; the only exception to that, the second pass over a packed varint list, checks
    // the room per element.

    /// <summary>Makes sure buf has at least <paramref name="room"/> free bytes, growing it if needed.</summary>
    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining)]
    private static void _PbReserve(ref RentedBuffer buf, int room)
    {
        byte[] data = buf.Data;
        if (data == null || data.Length - buf.Length < room) _PbGrow(ref buf, room);
    }

    /// <summary>Slow path of <see cref="_PbReserve"/> and <see cref="_PbRoom"/>, kept out of line.</summary>
    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static void _PbGrow(ref RentedBuffer buf, int room)
    {
        if (buf.Data == null) buf = new RentedBuffer(room); // default(RentedBuffer): empty, no array rented yet
        else buf.Extend(room); // keeps buf.Length, may replace buf.Data
    }
{{- if gt $scalarMax 0}}

    // ── Scalar-run writers: ref byte d + nint p, no per-write bounds checks ─────────────────────────────────────
    // A scalar run starts with _PbRoom(ref buf, _scalarMax), which makes sure at least _scalarMax bytes are free:
    // it checks the room itself (independently of the reservations before it, and of whether ProtobufSize matched
    // what the nested messages wrote) and, if the room is short, grows the buffer instead of failing. _scalarMax is
    // the sum, computed at generation time, of the largest encoding of every fixed-size scalar field
    // (tag + 10/8/4/1 bytes), so no write in a run can go past the room.

    /// <summary>Makes sure buf has at least <paramref name="room"/> free bytes (growing it if needed) and returns a
    /// reference to buf.Data[buf.Length].</summary>
    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining)]
    private static ref byte _PbRoom(ref RentedBuffer buf, int room)
    {
        byte[] data = buf.Data;
        int len = buf.Length;
        if (data == null || (uint)len > (uint)data.Length || (uint)(data.Length - len) < (uint)room)
        {
            _PbGrow(ref buf, room);
            data = buf.Data;
            len = buf.Length;
        }
        return ref System.Runtime.CompilerServices.Unsafe.Add(ref System.Runtime.InteropServices.MemoryMarshal.GetArrayDataReference(data), (nint)(uint)len);
    }

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining)]
    private static void _PbPut8(ref byte d, nint p, byte value) => System.Runtime.CompilerServices.Unsafe.Add(ref d, p) = value;

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining)]
    private static void _PbPut32(ref byte d, nint p, uint value) =>
        System.Runtime.CompilerServices.Unsafe.WriteUnaligned(ref System.Runtime.CompilerServices.Unsafe.Add(ref d, p),
            BitConverter.IsLittleEndian ? value : BinaryPrimitives.ReverseEndianness(value));

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining)]
    private static void _PbPut64(ref byte d, nint p, ulong value) =>
        System.Runtime.CompilerServices.Unsafe.WriteUnaligned(ref System.Runtime.CompilerServices.Unsafe.Add(ref d, p),
            BitConverter.IsLittleEndian ? value : BinaryPrimitives.ReverseEndianness(value));

    /// <summary>Writes a varint at d[p..] and returns the new position (fast path for one-byte values).</summary>
    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining)]
    private static nint _PbPutVarint(ref byte d, nint p, ulong value)
    {
        if (value < 0x80)
        {
            System.Runtime.CompilerServices.Unsafe.Add(ref d, p) = (byte)value;
            return p + 1;
        }
        return _PbPutVarintSlow(ref d, p, value);
    }

    /// <summary>Writes a one-byte tag and a varint at d[p..] and returns the new position. A value below 0x80 is
    /// written together with the tag as one 16-bit store.</summary>
    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining)]
    private static nint _PbPutTagVarint(ref byte d, nint p, byte tag, ulong value)
    {
        if (value < 0x80)
        {
            ushort w = (ushort)(tag | ((uint)value << 8));
            System.Runtime.CompilerServices.Unsafe.WriteUnaligned(ref System.Runtime.CompilerServices.Unsafe.Add(ref d, p),
                BitConverter.IsLittleEndian ? w : BinaryPrimitives.ReverseEndianness(w));
            return p + 2;
        }
        System.Runtime.CompilerServices.Unsafe.Add(ref d, p) = tag;
        return _PbPutVarintSlow(ref d, p + 1, value);
    }

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static nint _PbPutVarintSlow(ref byte d, nint p, ulong value)
    {
        while (value >= 0x80)
        {
            System.Runtime.CompilerServices.Unsafe.Add(ref d, p++) = (byte)(value | 0x80);
            value >>= 7;
        }
        System.Runtime.CompilerServices.Unsafe.Add(ref d, p++) = (byte)value;
        return p;
    }
{{- end}}
}
{{end}}{{end}}
