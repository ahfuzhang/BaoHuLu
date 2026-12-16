{{with model .}}
{{/* Protobuf encoding: size calculation and append encoding. */ -}}
{{template "partials/header.go.tpl" .}}

import (
	"math"
	"math/bits"
	"unsafe"

	"github.com/ahfuzhang/BaoHuLu/dependencies/golang/utils"
)

// Keep field-dependent imports valid for every message shape.
var (
	_ = math.Float32bits
	_ = bits.Len64
	_ = unsafe.Pointer(nil)
	_ = utils.AppendVarint
)

{{with .Msg}}
{{- $goName := .GoName}}
func (m *{{$goName}}) ProtobufSize() int {
	size := 0
{{- range .Fields}}
{{- if .Map}}
	for k, v := range m.{{.Name}} {
		entrySize := 0
		{{- if eq .MapKey "string"}}
		{
			kn := len(k)
			entrySize += {{tagSize 1 2}} /* TagSize(1, LenDelim=2) */ + (bits.Len64((uint64(kn))|1) + 6) / 7 + kn
		}
		{{- else if eq .MapKey "bool"}}
		{
			var bk uint64
			if k {
				bk = 1
			}
			entrySize += {{tagSize 1 0}} /* TagSize(1, Varint=0) */ + (bits.Len64((bk)|1) + 6) / 7
		}
		{{- else if eq .MapKey "fixed32"}}
		_ = k
		entrySize += {{tagSize 1 5}} /* TagSize(1, 32bit=5) */ + 4
		{{- else if eq .MapKey "sfixed32"}}
		_ = k
		entrySize += {{tagSize 1 5}} /* TagSize(1, 32bit=5) */ + 4
		{{- else if eq .MapKey "fixed64"}}
		_ = k
		entrySize += {{tagSize 1 1}} /* TagSize(1, 64bit=1) */ + 8
		{{- else if eq .MapKey "sfixed64"}}
		_ = k
		entrySize += {{tagSize 1 1}} /* TagSize(1, 64bit=1) */ + 8
		{{- else if eq .MapKey "sint32"}}
		entrySize += {{tagSize 1 0}} /* TagSize(1, Varint=0) */ + (bits.Len64((uint64((uint32(k)<<1)^uint32(k>>31)))|1) + 6) / 7
		{{- else if eq .MapKey "sint64"}}
		entrySize += {{tagSize 1 0}} /* TagSize(1, Varint=0) */ + (bits.Len64(((uint64(k)<<1)^uint64(k>>63))|1) + 6) / 7
		{{- else}}
		entrySize += {{tagSize 1 (protoWireTypeInt .MapKey)}} /* TagSize(1, {{protoWireType .MapKey}}) */ + (bits.Len64((uint64(k))|1) + 6) / 7
		{{- end}}
		{{- if eq .MapVal "string"}}
		{
			vn := len(v)
			entrySize += {{tagSize 2 2}} /* TagSize(2, LenDelim=2) */ + (bits.Len64((uint64(vn))|1) + 6) / 7 + vn
		}
		{{- else if eq .MapVal "bytes"}}
		{
			vn := len(v)
			entrySize += {{tagSize 2 2}} /* TagSize(2, LenDelim=2) */ + (bits.Len64((uint64(vn))|1) + 6) / 7 + vn
		}
		{{- else if mapValIsMsg .MapVal}}
		{
			var sub int
			if v != nil {
				sub = v.ProtobufSize()
			}
			entrySize += {{tagSize 2 2}} /* TagSize(2, LenDelim=2) */ + (bits.Len64((uint64(sub))|1) + 6) / 7 + sub
		}
		{{- else if eq .MapVal "double"}}
		_ = v
		entrySize += {{tagSize 2 1}} /* TagSize(2, 64bit=1) */ + 8
		{{- else if eq .MapVal "float"}}
		_ = v
		entrySize += {{tagSize 2 5}} /* TagSize(2, 32bit=5) */ + 4
		{{- else if eq .MapVal "fixed32"}}
		_ = v
		entrySize += {{tagSize 2 5}} /* TagSize(2, 32bit=5) */ + 4
		{{- else if eq .MapVal "fixed64"}}
		_ = v
		entrySize += {{tagSize 2 1}} /* TagSize(2, 64bit=1) */ + 8
		{{- else if eq .MapVal "sfixed32"}}
		_ = v
		entrySize += {{tagSize 2 5}} /* TagSize(2, 32bit=5) */ + 4
		{{- else if eq .MapVal "sfixed64"}}
		_ = v
		entrySize += {{tagSize 2 1}} /* TagSize(2, 64bit=1) */ + 8
		{{- else if eq .MapVal "sint32"}}
		entrySize += {{tagSize 2 0}} /* TagSize(2, Varint=0) */ + (bits.Len64((uint64((uint32(v)<<1)^uint32(v>>31)))|1) + 6) / 7
		{{- else if eq .MapVal "sint64"}}
		entrySize += {{tagSize 2 0}} /* TagSize(2, Varint=0) */ + (bits.Len64(((uint64(v)<<1)^uint64(v>>63))|1) + 6) / 7
		{{- else if eq .MapVal "bool"}}
		_ = v
		entrySize += {{tagSize 2 0}} /* TagSize(2, Varint=0) */ + 1
		{{- else}}
		entrySize += {{tagSize 2 0}} /* TagSize(2, Varint=0) */ + (bits.Len64((uint64(v))|1) + 6) / 7
		{{- end}}
		size += {{tagSize .Number 2}} /* TagSize({{$goName}}{{.Name}}Tag, LenDelim=2) */ + (bits.Len64((uint64(entrySize))|1) + 6) / 7 + entrySize
	}
{{- else if .Repeated}}
{{- if isPackable .Type}}
	if len(m.{{.Name}}) > 0 {
		packed := 0
		for _, v := range m.{{.Name}} {
			{{- if eq .Type "sint32"}}
			packed += (bits.Len64((uint64((uint32(v) << 1) ^ uint32(v>>31)))|1) + 6) / 7
			{{- else if eq .Type "sint64"}}
			packed += (bits.Len64(((uint64(v) << 1) ^ uint64(v>>63))|1) + 6) / 7
			{{- else if eq .Type "fixed32"}}
			_ = v; packed += 4
			{{- else if eq .Type "fixed64"}}
			_ = v; packed += 8
			{{- else if eq .Type "sfixed32"}}
			_ = v; packed += 4
			{{- else if eq .Type "sfixed64"}}
			_ = v; packed += 8
			{{- else if eq .Type "float"}}
			_ = v; packed += 4
			{{- else if eq .Type "double"}}
			_ = v; packed += 8
			{{- else if eq .Type "bool"}}
			_ = v; packed += 1
			{{- else}}
			packed += (bits.Len64((uint64(v))|1) + 6) / 7
			{{- end}}
		}
		size += {{tagSize .Number 2}} /* TagSize({{$goName}}{{.Name}}Tag, LenDelim=2) */ + (bits.Len64((uint64(packed))|1) + 6) / 7 + packed
	}
{{- else if eq .Type "string"}}
	for _, v := range m.{{.Name}} {
		n := len(v)
		size += {{tagSize .Number 2}} /* TagSize({{$goName}}{{.Name}}Tag, LenDelim=2) */ + (bits.Len64((uint64(n))|1) + 6) / 7 + n
	}
{{- else if eq .Type "bytes"}}
	for _, v := range m.{{.Name}} {
		n := len(v)
		size += {{tagSize .Number 2}} /* TagSize({{$goName}}{{.Name}}Tag, LenDelim=2) */ + (bits.Len64((uint64(n))|1) + 6) / 7 + n
	}
{{- else}}
	for i := range m.{{.Name}} {
		// Empty elements are encoded too: the element count and positions are part of the data.
		sub := m.{{.Name}}[i].ProtobufSize()
		size += {{tagSize .Number 2}} /* TagSize({{$goName}}{{.Name}}Tag, LenDelim=2) */ + (bits.Len64((uint64(sub))|1) + 6) / 7 + sub
	}
{{- end}}
{{- else if .IsMsg}}
{{- if .IsRecursive}}
	if m.{{.Name}} != nil {
		// An empty message is encoded too: it is distinct from nil.
		sub := m.{{.Name}}.ProtobufSize()
		size += {{tagSize .Number 2}} /* TagSize({{$goName}}{{.Name}}Tag, LenDelim=2) */ + (bits.Len64((uint64(sub))|1) + 6) / 7 + sub
	}
{{- else}}
	{
		sub := m.{{.Name}}.ProtobufSize()
		if sub > 0 {
			size += {{tagSize .Number 2}} /* TagSize({{$goName}}{{.Name}}Tag, LenDelim=2) */ + (bits.Len64((uint64(sub))|1) + 6) / 7 + sub
		}
	}
{{- end}}
{{- else if .IsDecimal}}
	if !m.{{.Name}}.IsZero() {
		size += {{tagSize .Number 1}} /* TagSize({{$goName}}{{.Name}}Tag, 64bit=1) */ + 8
	}
{{- else if eq .Type "double"}}
	if m.{{.Name}} != 0 {
		size += {{tagSize .Number 1}} /* TagSize({{$goName}}{{.Name}}Tag, 64bit=1) */ + 8
	}
{{- else if eq .Type "float"}}
	if m.{{.Name}} != 0 {
		size += {{tagSize .Number 5}} /* TagSize({{$goName}}{{.Name}}Tag, 32bit=5) */ + 4
	}
{{- else if eq .Type "fixed32"}}
	if m.{{.Name}} != 0 {
		size += {{tagSize .Number 5}} /* TagSize({{$goName}}{{.Name}}Tag, 32bit=5) */ + 4
	}
{{- else if eq .Type "fixed64"}}
	if m.{{.Name}} != 0 {
		size += {{tagSize .Number 1}} /* TagSize({{$goName}}{{.Name}}Tag, 64bit=1) */ + 8
	}
{{- else if eq .Type "sfixed32"}}
	if m.{{.Name}} != 0 {
		size += {{tagSize .Number 5}} /* TagSize({{$goName}}{{.Name}}Tag, 32bit=5) */ + 4
	}
{{- else if eq .Type "sfixed64"}}
	if m.{{.Name}} != 0 {
		size += {{tagSize .Number 1}} /* TagSize({{$goName}}{{.Name}}Tag, 64bit=1) */ + 8
	}
{{- else if eq .Type "sint32"}}
	if m.{{.Name}} != 0 {
		size += {{tagSize .Number 0}} /* TagSize({{$goName}}{{.Name}}Tag, Varint=0) */ + (bits.Len64((uint64((uint32(m.{{.Name}})<<1)^uint32(m.{{.Name}}>>31)))|1) + 6) / 7
	}
{{- else if eq .Type "sint64"}}
	if m.{{.Name}} != 0 {
		size += {{tagSize .Number 0}} /* TagSize({{$goName}}{{.Name}}Tag, Varint=0) */ + (bits.Len64(((uint64(m.{{.Name}})<<1)^uint64(m.{{.Name}}>>63))|1) + 6) / 7
	}
{{- else if eq .Type "bool"}}
	if m.{{.Name}} {
		size += {{tagSize .Number 0}} /* TagSize({{$goName}}{{.Name}}Tag, Varint=0) */ + 1
	}
{{- else if eq .Type "string"}}
	if m.{{.Name}} != "" {
		n := len(m.{{.Name}})
		size += {{tagSize .Number 2}} /* TagSize({{$goName}}{{.Name}}Tag, LenDelim=2) */ + (bits.Len64((uint64(n))|1) + 6) / 7 + n
	}
{{- else if eq .Type "bytes"}}
	if len(m.{{.Name}}) > 0 {
		n := len(m.{{.Name}})
		size += {{tagSize .Number 2}} /* TagSize({{$goName}}{{.Name}}Tag, LenDelim=2) */ + (bits.Len64((uint64(n))|1) + 6) / 7 + n
	}
{{- else}}
	if m.{{.Name}} != 0 {
		size += {{tagSize .Number 0}} /* TagSize({{$goName}}{{.Name}}Tag, Varint=0) */ + (bits.Len64((uint64(m.{{.Name}}))|1) + 6) / 7
	}
{{- end}}
{{- end}}
	return size
}

func (m *{{$goName}}) ToProtobufByAppend(in []byte) []byte {
{{- range .ReverseFields}}
{{- if .Map}}
	for k, v := range m.{{.Name}} {
		entrySize := 0
		{{- if eq .MapKey "string"}}
		{
			kn := len(k)
			entrySize += {{tagSize 1 2}} /* TagSize(1, LenDelim=2) */ + (bits.Len64((uint64(kn))|1) + 6) / 7 + kn
		}
		{{- else if eq .MapKey "bool"}}
		{
			var bk uint64
			if k {
				bk = 1
			}
			entrySize += {{tagSize 1 0}} /* TagSize(1, Varint=0) */ + (bits.Len64((bk)|1) + 6) / 7
		}
		{{- else if eq .MapKey "fixed32"}}
		entrySize += {{tagSize 1 5}} /* TagSize(1, 32bit=5) */ + 4
		{{- else if eq .MapKey "sfixed32"}}
		entrySize += {{tagSize 1 5}} /* TagSize(1, 32bit=5) */ + 4
		{{- else if eq .MapKey "fixed64"}}
		entrySize += {{tagSize 1 1}} /* TagSize(1, 64bit=1) */ + 8
		{{- else if eq .MapKey "sfixed64"}}
		entrySize += {{tagSize 1 1}} /* TagSize(1, 64bit=1) */ + 8
		{{- else if eq .MapKey "sint32"}}
		entrySize += {{tagSize 1 0}} /* TagSize(1, Varint=0) */ + (bits.Len64((uint64((uint32(k)<<1)^uint32(k>>31)))|1) + 6) / 7
		{{- else if eq .MapKey "sint64"}}
		entrySize += {{tagSize 1 0}} /* TagSize(1, Varint=0) */ + (bits.Len64(((uint64(k)<<1)^uint64(k>>63))|1) + 6) / 7
		{{- else}}
		entrySize += {{tagSize 1 (protoWireTypeInt .MapKey)}} /* TagSize(1, {{protoWireType .MapKey}}) */ + (bits.Len64((uint64(k))|1) + 6) / 7
		{{- end}}
		{{- if eq .MapVal "string"}}
		{
			vn := len(v)
			entrySize += {{tagSize 2 2}} /* TagSize(2, LenDelim=2) */ + (bits.Len64((uint64(vn))|1) + 6) / 7 + vn
		}
		{{- else if eq .MapVal "bytes"}}
		{
			vn := len(v)
			entrySize += {{tagSize 2 2}} /* TagSize(2, LenDelim=2) */ + (bits.Len64((uint64(vn))|1) + 6) / 7 + vn
		}
		{{- else if (mapValIsMsg .MapVal)}}
		var valMsgSize int
		if v != nil {
			valMsgSize = v.ProtobufSize()
		}
		entrySize += {{tagSize 2 2}} /* TagSize(2, LenDelim=2) */ + (bits.Len64((uint64(valMsgSize))|1) + 6) / 7 + valMsgSize
		{{- else if eq .MapVal "double"}}
		entrySize += {{tagSize 2 1}} /* TagSize(2, 64bit=1) */ + 8
		{{- else if eq .MapVal "float"}}
		entrySize += {{tagSize 2 5}} /* TagSize(2, 32bit=5) */ + 4
		{{- else if eq .MapVal "fixed32"}}
		entrySize += {{tagSize 2 5}} /* TagSize(2, 32bit=5) */ + 4
		{{- else if eq .MapVal "fixed64"}}
		entrySize += {{tagSize 2 1}} /* TagSize(2, 64bit=1) */ + 8
		{{- else if eq .MapVal "sfixed32"}}
		entrySize += {{tagSize 2 5}} /* TagSize(2, 32bit=5) */ + 4
		{{- else if eq .MapVal "sfixed64"}}
		entrySize += {{tagSize 2 1}} /* TagSize(2, 64bit=1) */ + 8
		{{- else if eq .MapVal "sint32"}}
		entrySize += {{tagSize 2 0}} /* TagSize(2, Varint=0) */ + (bits.Len64((uint64((uint32(v)<<1)^uint32(v>>31)))|1) + 6) / 7
		{{- else if eq .MapVal "sint64"}}
		entrySize += {{tagSize 2 0}} /* TagSize(2, Varint=0) */ + (bits.Len64(((uint64(v)<<1)^uint64(v>>63))|1) + 6) / 7
		{{- else if eq .MapVal "bool"}}
		entrySize += {{tagSize 2 0}} /* TagSize(2, Varint=0) */ + 1
		{{- else}}
		entrySize += {{tagSize 2 0}} /* TagSize(2, Varint=0) */ + (bits.Len64((uint64(v))|1) + 6) / 7
		{{- end}}
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireTypeLenDelim)
		in = utils.AppendVarint(in, uint64(entrySize))
		in = utils.AppendTag(in, 1, {{protoWireType .MapKey}})
		{{- if eq .MapKey "string"}}
		in = utils.AppendVarint(in, uint64(len(k)))
		in = append(in, k...)
		{{- else if eq .MapKey "bool"}}
		if k {
			in = utils.AppendVarint(in, 1)
		} else {
			in = utils.AppendVarint(in, 0)
		}
		{{- else if eq .MapKey "fixed32"}}
		in = utils.AppendFixed32(in, k)
		{{- else if eq .MapKey "sfixed32"}}
		in = utils.AppendFixed32(in, uint32(k))
		{{- else if eq .MapKey "fixed64"}}
		in = utils.AppendFixed64(in, k)
		{{- else if eq .MapKey "sfixed64"}}
		in = utils.AppendFixed64(in, uint64(k))
		{{- else if eq .MapKey "sint32"}}
		in = utils.AppendSint32(in, k)
		{{- else if eq .MapKey "sint64"}}
		in = utils.AppendSint64(in, k)
		{{- else}}
		in = utils.AppendVarint(in, uint64(k))
		{{- end}}
		{{- if (mapValIsMsg .MapVal)}}
		in = utils.AppendTag(in, 2, utils.WireTypeLenDelim)
		{{- else}}
		in = utils.AppendTag(in, 2, {{protoWireType .MapVal}})
		{{- end}}
		{{- if eq .MapVal "string"}}
		in = utils.AppendVarint(in, uint64(len(v)))
		in = append(in, v...)
		{{- else if eq .MapVal "bytes"}}
		in = utils.AppendLenDelim(in, v)
		{{- else if (mapValIsMsg .MapVal)}}
		in = utils.AppendVarint(in, uint64(valMsgSize))
		if v != nil {
			in = v.ToProtobuf(in)
		}
		{{- else if eq .MapVal "double"}}
		in = utils.AppendFixed64(in, math.Float64bits(v))
		{{- else if eq .MapVal "float"}}
		in = utils.AppendFixed32(in, math.Float32bits(v))
		{{- else if eq .MapVal "fixed32"}}
		in = utils.AppendFixed32(in, uint32(v))
		{{- else if eq .MapVal "fixed64"}}
		in = utils.AppendFixed64(in, uint64(v))
		{{- else if eq .MapVal "sfixed32"}}
		in = utils.AppendFixed32(in, uint32(v))
		{{- else if eq .MapVal "sfixed64"}}
		in = utils.AppendFixed64(in, uint64(v))
		{{- else if eq .MapVal "sint32"}}
		in = utils.AppendSint32(in, v)
		{{- else if eq .MapVal "sint64"}}
		in = utils.AppendSint64(in, v)
		{{- else if eq .MapVal "bool"}}
		if v {
			in = utils.AppendVarint(in, 1)
		} else {
			in = utils.AppendVarint(in, 0)
		}
		{{- else}}
		in = utils.AppendVarint(in, uint64(v))
		{{- end}}
	}
{{- else if .Repeated}}
{{- if isPackable .Type}}
	if len(m.{{.Name}}) > 0 {
		packedSize := 0
		for _, v := range m.{{.Name}} {
			{{- if eq .Type "sint32"}}
			packedSize += (bits.Len64((uint64((uint32(v) << 1) ^ uint32(v>>31)))|1) + 6) / 7
			{{- else if eq .Type "sint64"}}
			packedSize += (bits.Len64(((uint64(v) << 1) ^ uint64(v>>63))|1) + 6) / 7
			{{- else if eq .Type "fixed32"}}
			_ = v; packedSize += 4
			{{- else if eq .Type "fixed64"}}
			_ = v; packedSize += 8
			{{- else if eq .Type "sfixed32"}}
			_ = v; packedSize += 4
			{{- else if eq .Type "sfixed64"}}
			_ = v; packedSize += 8
			{{- else if eq .Type "float"}}
			_ = v; packedSize += 4
			{{- else if eq .Type "double"}}
			_ = v; packedSize += 8
			{{- else if eq .Type "bool"}}
			_ = v; packedSize += 1
			{{- else}}
			packedSize += (bits.Len64((uint64(v))|1) + 6) / 7
			{{- end}}
		}
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireTypeLenDelim)
		in = utils.AppendVarint(in, uint64(packedSize))
		for _, v := range m.{{.Name}} {
			{{- if eq .Type "sint32"}}
			in = utils.AppendSint32(in, v)
			{{- else if eq .Type "sint64"}}
			in = utils.AppendSint64(in, v)
			{{- else if eq .Type "fixed32"}}
			in = utils.AppendFixed32(in, uint32(v))
			{{- else if eq .Type "fixed64"}}
			in = utils.AppendFixed64(in, uint64(v))
			{{- else if eq .Type "sfixed32"}}
			in = utils.AppendFixed32(in, uint32(v))
			{{- else if eq .Type "sfixed64"}}
			in = utils.AppendFixed64(in, uint64(v))
			{{- else if eq .Type "float"}}
			in = utils.AppendFixed32(in, math.Float32bits(v))
			{{- else if eq .Type "double"}}
			in = utils.AppendFixed64(in, math.Float64bits(v))
			{{- else if eq .Type "bool"}}
			if v {
				in = append(in, 1)
			} else {
				in = append(in, 0)
			}
			{{- else}}
			in = utils.AppendVarint(in, uint64(v))
			{{- end}}
		}
	}
{{- else if eq .Type "string"}}
	for _, v := range m.{{.Name}} {
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireTypeLenDelim)
		in = utils.AppendLenDelim(in, unsafe.Slice(unsafe.StringData(v), len(v)))
	}
{{- else if eq .Type "bytes"}}
	for _, v := range m.{{.Name}} {
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireTypeLenDelim)
		in = utils.AppendLenDelim(in, v)
	}
{{- else}}
	for i := range m.{{.Name}} {
		// Empty elements are encoded too: the element count and positions are part of the data.
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireTypeLenDelim)
		in = utils.AppendVarint(in, uint64(m.{{.Name}}[i].ProtobufSize()))
		in = m.{{.Name}}[i].ToProtobuf(in)
	}
{{- end}}
{{- else if .IsMsg}}
{{- if .IsRecursive}}
	if m.{{.Name}} != nil {
		// An empty message is encoded too: it is distinct from nil.
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireTypeLenDelim)
		in = utils.AppendVarint(in, uint64(m.{{.Name}}.ProtobufSize()))
		in = m.{{.Name}}.ToProtobuf(in)
	}
{{- else}}
	{
		sub := m.{{.Name}}.ProtobufSize()
		if sub > 0 {
			in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireTypeLenDelim)
			in = utils.AppendVarint(in, uint64(sub))
			in = m.{{.Name}}.ToProtobuf(in)
		}
	}
{{- end}}
{{- else if .IsDecimal}}
	if !m.{{.Name}}.IsZero() {
		_df{{.Name}}, _ := m.{{.Name}}.Round({{.DecimalRound}}).Float64()
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireType64bit)
		in = utils.AppendFixed64(in, math.Float64bits(_df{{.Name}}))
	}
{{- else if eq .Type "double"}}
	if m.{{.Name}} != 0 {
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireType64bit)
		in = utils.AppendFixed64(in, math.Float64bits(m.{{.Name}}))
	}
{{- else if eq .Type "float"}}
	if m.{{.Name}} != 0 {
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireType32bit)
		in = utils.AppendFixed32(in, math.Float32bits(m.{{.Name}}))
	}
{{- else if eq .Type "fixed32"}}
	if m.{{.Name}} != 0 {
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireType32bit)
		in = utils.AppendFixed32(in, m.{{.Name}})
	}
{{- else if eq .Type "fixed64"}}
	if m.{{.Name}} != 0 {
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireType64bit)
		in = utils.AppendFixed64(in, m.{{.Name}})
	}
{{- else if eq .Type "sfixed32"}}
	if m.{{.Name}} != 0 {
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireType32bit)
		in = utils.AppendFixed32(in, uint32(m.{{.Name}}))
	}
{{- else if eq .Type "sfixed64"}}
	if m.{{.Name}} != 0 {
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireType64bit)
		in = utils.AppendFixed64(in, uint64(m.{{.Name}}))
	}
{{- else if eq .Type "sint32"}}
	if m.{{.Name}} != 0 {
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireTypeVarint)
		in = utils.AppendSint32(in, m.{{.Name}})
	}
{{- else if eq .Type "sint64"}}
	if m.{{.Name}} != 0 {
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireTypeVarint)
		in = utils.AppendSint64(in, m.{{.Name}})
	}
{{- else if eq .Type "bool"}}
	if m.{{.Name}} {
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireTypeVarint)
		in = append(in, 1)
	}
{{- else if eq .Type "string"}}
	if m.{{.Name}} != "" {
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireTypeLenDelim)
		in = utils.AppendLenDelim(in, unsafe.Slice(unsafe.StringData(m.{{.Name}}), len(m.{{.Name}})))
	}
{{- else if eq .Type "bytes"}}
	if len(m.{{.Name}}) > 0 {
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireTypeLenDelim)
		in = utils.AppendLenDelim(in, m.{{.Name}})
	}
{{- else}}
	if m.{{.Name}} != 0 {
		in = utils.AppendTag(in, {{$goName}}{{.Name}}Tag, utils.WireTypeVarint)
		in = utils.AppendVarint(in, uint64(m.{{.Name}}))
	}
{{- end}}
{{- end}}
	return in
}

func (m *{{$goName}}) ToProtobuf(dst []byte) []byte {
{{- if not (hasMapsOrMsgs .Fields)}}
	if m == nil {
		return dst
	}
	if cap(dst) == 0 {
		// No caller buffer: allocate the exact size once instead of growing repeatedly.
		if size := m.ProtobufSize(); size > 0 {
			dst = make([]byte, 0, size)
		}
	}
{{- end}}
	return m.ToProtobufByAppend(dst)
}
{{end}}
{{end}}
