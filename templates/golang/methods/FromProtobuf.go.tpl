{{with model . -}}
{{/* Protobuf decoding: FromProtobuf and FromProtobufWithArena. */ -}}
{{/*
  安全加固说明（输入按“可能被恶意构造”处理，防护全部在生成代码中完成，utils 保持简单）：
  1. 截断数据：tag 后面没有值时，utils 的读函数会因读 b[0] 而 panic。每读完一个 tag 就检查一次剩余长度，
     并与 ConsumeTag 的错误判断合并成一个分支，热路径上不增加判断。
  2. 嵌套深度：每个 message 入口检查一次 depth，超过 pbMaxDepth 立即返回错误，防止栈溢出（fatal error，无法 recover）。
  3. 内存放大：取消固定预分配，改为按真实出现的元素个数分配（见 partials/protobuf.tpl 的 pbCountRun）。
  4. wire type：map entry 的 key/value 按“字段号 + wire type”匹配；repeated 标量同时支持 packed 与非 packed 编码，
     其他 wire type 直接报错，避免把整数当长度、把长度当整数的类型混淆。
  5. 定长字段（fixed32/fixed64/sfixed32/sfixed64/float/double，以及整数字段的 32bit/64bit 兼容分支）：
     不调用 utils.ReadFixed32/64（超出内联预算，每个字段一次函数调用），而是先检查剩余长度，
     不足时返回 io.ErrUnexpectedEOF，再用 binary.LittleEndian.Uint32/Uint64 直接读取（见 partials/protobuf.tpl 的 pbFixedRead）。
  6. tag 与 varint 字段（int32/int64/uint32/uint64/sint32/sint64/bool/enum）：仿照 vtprotobuf 的 UnmarshalVT，
     在生成阶段展开解码代码，不调用 utils.ConsumeTag / utils.ReadVarint 等函数（见 partials/protobuf.tpl 的 pbTag、pbVarint）。
     只有字段号 >= 2048 的 tag 仍走 utils.ConsumeTag；string/bytes/message 等长度前缀字段仍使用 utils。
*/ -}}
{{template "partials/header.go.tpl" .}}

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"

	"github.com/ahfuzhang/BaoHuLu/dependencies/golang/fastjson"
	"github.com/ahfuzhang/BaoHuLu/dependencies/golang/utils"
{{- if hasDecimalFields .Msg.Fields}}
	"github.com/govalues/decimal"
{{- end}}
)

// Keep field-dependent imports valid for every message shape.
var (
	_ = binary.LittleEndian
	_ = fmt.Errorf
	_ = io.ErrUnexpectedEOF
	_ = math.Float32bits
	_ = fastjson.NewArena
	_ = utils.AppendVarint
{{- if hasDecimalFields .Msg.Fields}}
	_ = decimal.Decimal{}
{{- end}}
)
{{with .Msg}}
{{- $goName := .GoName}}
{{- $hasNested := false}}
{{- range .Fields}}{{if or .IsMsg .MapValIsMsg}}{{$hasNested = true}}{{end}}{{end}}
// FromProtobuf decodes protobuf binary data. The input is treated as untrusted:
// truncated data, invalid wire types and nesting deeper than {{pbMaxDepth}} levels return an error.
func (r *Readonly{{$goName}}) FromProtobuf(in []byte) error {
	return r.fromProtobuf(in, 0)
}

// FromProtobufWithArena is FromProtobuf with a caller-provided arena for strings and bytes.
func (r *Readonly{{$goName}}) FromProtobufWithArena(in []byte, arena *fastjson.Arena) error {
	r.strArena = arena
	return r.fromProtobuf(in, 0)
}

// fromProtobufWithArena 用于解码嵌套 message：复用父对象的 arena，并把嵌套深度传下去。
func (r *Readonly{{$goName}}) fromProtobufWithArena(in []byte, arena *fastjson.Arena, depth int) error {
	r.strArena = arena
	return r.fromProtobuf(in, depth)
}

func (r *Readonly{{$goName}}) fromProtobuf(in []byte, depth int) error {
{{- if $hasNested}}
	// [安全加固] 嵌套深度限制：在入口检查一次，不进入循环。
	// 不限制时，几 MB 的 Next{Next{...}} 就能把 goroutine 栈撑到 1 GB 上限，
	// 触发 "fatal error: stack overflow"，recover() 也接不住，整个进程退出。
	if depth > {{pbMaxDepth}} {
		return fmt.Errorf("proto: exceeded maximum nesting depth (%d)", {{pbMaxDepth}})
	}
{{- else}}
	_ = depth // 本 message 不含嵌套 message，不会继续递归；深度由上层检查。
{{- end}}
	r.rawBufferLen = len(in)
{{- if hasStringOrBytesFields .Fields}}
	if r.strArena == nil {
		r.strArena = fastjson.NewArena(r.rawBufferLen)
	}
{{- end}}
	var err error
	for len(in) > 0 {
		var fieldNum int
		var wt utils.WireType
{{template "pbTag" (dict "Buf" "in" "Num" "fieldNum" "Wt" "wt" "I" "\t\t")}}
		// [安全加固] tag 后面必须还有值：任何 wire type 的值都至少 1 字节（group 不支持，会在 SkipField 报错）。
		// 不检查时，像 []byte{0x18} 这样只有 tag 的输入会让 utils 的读函数访问 b[0] 而 panic。
		// ConsumeTag 出错时返回的 rest 一定为空，所以这一个分支同时处理了它的错误，热路径上没有多出判断。
		if len(in) == 0 {
			if err == nil {
				err = io.ErrUnexpectedEOF
			}
			return err
		}
		switch fieldNum {
{{- range .Fields}}
		case {{$goName}}{{.Name}}Tag: // {{.Name}}
			{{- if not (or (and .Repeated (isPackable .Type)) (eq .Type "int32") (eq .Type "uint32") (eq .Type "sint32") (eq .Type "int64") (eq .Type "uint64") (eq .Type "sint64"))}}
			if {{if or .Map .Repeated .IsMsg (eq .Type "string") (eq .Type "bytes")}}wt != utils.WireTypeLenDelim{{else if or (eq .Type "double") (eq .Type "fixed64") (eq .Type "sfixed64")}}wt != utils.WireType64bit{{else if or (eq .Type "float") (eq .Type "fixed32") (eq .Type "sfixed32")}}wt != utils.WireType32bit{{else}}wt != utils.WireTypeVarint{{end}} {
				return fmt.Errorf("proto: wrong wireType = %d for field {{.Name}}", wt)
			}
			{{- end}}
{{- if .Map}}
			{{- $keyWT := protoWireTypeInt .MapKey}}
			{{- $valWT := 2}}
			{{- if not (mapValIsMsg .MapVal)}}{{$valWT = protoWireTypeInt .MapVal}}{{end}}
			var entryData []byte
			entryData, in, err = utils.ConsumeBytes(in)
			if err != nil {
				return err
			}
			{{- if mapValIsMsg .MapVal}}
			if r.{{.Name}} == nil || len(r._{{.Name}}Arr) == cap(r._{{.Name}}Arr) {
				// [安全加固] 不再固定预分配（原来 map 64 项、值数组 16 个 message）：按紧邻的 entry 个数精确分配，
				// 分配量不超过输入中真实存在的 entry 数，杜绝“几字节换几 KB”的内存放大。
{{template "pbCountRun" (dict "Field" . "Limit" "" "Probe" false)}}
				if r.{{.Name}} == nil {
					r.{{.Name}} = make(map[{{mapKeyGoType .MapKey}}]*{{readonlyTypeName .MapVal}}, _n)
				}
				if len(r._{{.Name}}Arr) == cap(r._{{.Name}}Arr) {
					// 至少翻倍：字段被拆成多段出现时，总复制量仍是 O(n)，map 指向的旧数组残留也不超过 1 倍。
					r._{{.Name}}Arr = append(make([]{{readonlyTypeName .MapVal}}, 0, len(r._{{.Name}}Arr)+max(_n, len(r._{{.Name}}Arr))), r._{{.Name}}Arr...)
				}
			}
			r._{{.Name}}Arr = r._{{.Name}}Arr[:len(r._{{.Name}}Arr)+1]
			_mValIdx := len(r._{{.Name}}Arr) - 1
			var mKey {{mapKeyGoType .MapKey}}
			{{- else}}
			if r.{{.Name}} == nil {
				// [安全加固] 不再固定预分配 64 项：紧邻的 entry 不足 {{pbCountProbe}} 个时按实际个数分配，否则与原来一样预分配 {{pbMaxPrealloc}} 项，
				// 预分配量最多是真实 entry 数的 4 倍。
{{template "pbCountRun" (dict "Field" . "Limit" (pbCountProbe) "Probe" true)}}
				r.{{.Name}} = make({{.ReaderType}}, _n)
			}
			var mKey {{mapKeyGoType .MapKey}}
			var mVal {{mapValGoType .MapVal}}
			{{- end}}
			for len(entryData) > 0 {
				var efn int
				var ewt utils.WireType
{{template "pbTag" (dict "Buf" "entryData" "Num" "efn" "Wt" "ewt" "I" "\t\t\t\t")}}
				// [安全加固] 同主循环：tag 后必须还有值，并合并处理 ConsumeTag 的错误。
				if len(entryData) == 0 {
					if err == nil {
						err = io.ErrUnexpectedEOF
					}
					return err
				}
				// [安全加固] 按“字段号 + wire type”一起匹配，wire type 不符的 key/value 当作未知字段跳过（与 protobuf-go 一致），
				// 不会再把 varint 当长度、把长度当整数读。合并在同一个 switch 里，没有额外分支。
				// efn 来自 tag 解码，不超过 2^61-1，左移 3 位不会回绕成 8..23 之间的值，不会误匹配。
				switch efn<<3 | int(ewt) {
				case 1<<3 | {{$keyWT}}: // key
					{{- if pbFixedSize .MapKey}}
					if len(entryData) < {{pbFixedSize .MapKey}} {
						err = io.ErrUnexpectedEOF
						break
					}
					mKey = {{pbFixedRead .MapKey "entryData"}}
					entryData = entryData[{{pbFixedSize .MapKey}}:]
					{{- else if pbIsVarint .MapKey}}
{{template "pbVarint" (dict "Buf" "entryData" "I" "\t\t\t\t\t")}}
					mKey = {{pbVarintConv .MapKey "_v"}}
					{{- else}}
					mKey, entryData, err = {{readFunc .MapKey}}(entryData)
					{{- end}}
					{{- if eq .MapKey "string"}}
					mKey = r.strArena.PutString(mKey) // The string must be copied; otherwise, Reset() may cause the string content to be set to \0.
					{{- end}}
				case 2<<3 | {{$valWT}}: // value
					{{- if mapValIsMsg .MapVal}}
					var _subBytes []byte
					_subBytes, entryData, err = utils.ConsumeBytes(entryData)
					if err != nil {
						break
					}
					err = r._{{.Name}}Arr[_mValIdx].fromProtobufWithArena(_subBytes, r.strArena, depth+1) // reuse parent message's arena
					{{- else if mapValIsEnum .MapVal}}
{{template "pbVarint" (dict "Buf" "entryData" "I" "\t\t\t\t\t")}}
					mVal = {{mapValGoType .MapVal}}(int32(_v))
					{{- else if pbIsVarint .MapVal}}
{{template "pbVarint" (dict "Buf" "entryData" "I" "\t\t\t\t\t")}}
					mVal = {{pbVarintConv .MapVal "_v"}}
					{{- else if pbFixedSize .MapVal}}
					if len(entryData) < {{pbFixedSize .MapVal}} {
						err = io.ErrUnexpectedEOF
						break
					}
					mVal = {{pbFixedRead .MapVal "entryData"}}
					entryData = entryData[{{pbFixedSize .MapVal}}:]
					{{- else}}
					mVal, entryData, err = {{readFunc .MapVal}}(entryData)
					{{- if eq .MapVal "string"}}
					mVal = r.strArena.PutString(mVal) // The string must be copied; otherwise, Reset() may cause the string content to be set to \0.
					{{- else if eq .MapVal "bytes"}}
					mVal = r.strArena.PutBytes(mVal) // The string must be copied; otherwise, Reset() may cause the string content to be set to \0.
					{{- end}}
					{{- end}}
				default:
					// [安全加固] 字段号必须在 1..2^29-1 之间（protobuf 规范，protobuf-go 同样拒绝）；只在未知字段分支检查。
					if efn < 1 || efn > 536870911 {
						err = fmt.Errorf("proto: invalid field number %d in map entry", efn)
						break
					}
					entryData, err = utils.SkipField(ewt, entryData)
				}
				if err != nil {
					return err
				}
			}
			{{- if mapValIsMsg .MapVal}}
			r.{{.Name}}[mKey] = &r._{{.Name}}Arr[_mValIdx]
			{{- else}}
			r.{{.Name}}[mKey] = mVal
			{{- end}}
{{- else if .Repeated}}
{{- if isPackable .Type}}
			{{- $elemWT := protoWireTypeInt .Type}}
			// [安全加固] repeated 标量有两种合法编码：packed（LEN）和逐个元素（元素自身的 wire type）。
			// 原来不检查 wire type，非 packed 的 [3,4] 会被静默解成 [144,4]；其他 wire type 直接报错。
			if wt == utils.WireTypeLenDelim {
				var packedData []byte
				packedData, in, err = utils.ConsumeBytes(in)
				if err != nil {
					return err
				}
				{{- if eq $elemWT 5}}
				// [安全加固] 定长 4 字节：长度不是 4 的整数倍就是坏数据，一开始就拒绝；元素个数可以精确算出。
				if len(packedData)&3 != 0 {
					return fmt.Errorf("proto: packed field {{.Name}} has length %d, not a multiple of 4", len(packedData))
				}
				_n := len(packedData) >> 2
				{{- else if eq $elemWT 1}}
				// [安全加固] 定长 8 字节：长度不是 8 的整数倍就是坏数据，一开始就拒绝；元素个数可以精确算出。
				if len(packedData)&7 != 0 {
					return fmt.Errorf("proto: packed field {{.Name}} has length %d, not a multiple of 8", len(packedData))
				}
				_n := len(packedData) >> 3
				{{- else}}
				// [安全加固] varint：元素个数 = 结束字节（最高位为 0）的个数，与 protobuf-go 的做法相同。
				// 先数出个数一次分配到位，分配量不超过真实元素数（取代原来固定预分配 64 个）。
				_n := 0
				for _, _b := range packedData {
					if _b < 0x80 {
						_n++
					}
				}
				{{- end}}
				if cap(r.{{.Name}})-len(r.{{.Name}}) < _n {
					r.{{.Name}} = append(make({{.ReaderType}}, 0, len(r.{{.Name}})+max(_n, len(r.{{.Name}}))), r.{{.Name}}...)
				}
				{{- if pbFixedSize .Type}}
				// 长度已校验为 {{pbFixedSize .Type}} 的整数倍，循环条件同时保证读取不越界。
				for len(packedData) >= {{pbFixedSize .Type}} {
					r.{{.Name}} = append(r.{{.Name}}, {{pbFixedRead .Type "packedData"}})
					packedData = packedData[{{pbFixedSize .Type}}:]
				}
				{{- else}}
				for len(packedData) > 0 {
{{template "pbVarint" (dict "Buf" "packedData" "I" "\t\t\t\t\t")}}
					pv := {{pbVarintConv .Type "_v"}} // 先赋值再 append：放在调用参数里时 gofmt 的空格规则不同
					r.{{.Name}} = append(r.{{.Name}}, pv)
				}
				{{- end}}
			} else if wt == {{protoWireType .Type}} {
				{{- if pbFixedSize .Type}}
				if len(in) < {{pbFixedSize .Type}} {
					return io.ErrUnexpectedEOF
				}
				r.{{.Name}} = append(r.{{.Name}}, {{pbFixedRead .Type "in"}})
				in = in[{{pbFixedSize .Type}}:]
				{{- else}}
{{template "pbVarint" (dict "Buf" "in" "I" "\t\t\t\t")}}
				pv := {{pbVarintConv .Type "_v"}}
				r.{{.Name}} = append(r.{{.Name}}, pv)
				{{- end}}
			} else {
				return fmt.Errorf("proto: wrong wireType = %d for field {{.Name}}", wt)
			}
{{- else if eq .Type "string"}}
			var sv string
			sv, in, err = utils.ReadString(in)
			if err != nil {
				return err
			}
			sv = r.strArena.PutString(sv) // The string must be copied; otherwise, Reset() may cause the string content to be set to \0.
			if len(r.{{.Name}}) == cap(r.{{.Name}}) {
				// [安全加固] 不再固定预分配 64 个：紧邻的元素不足 {{pbCountProbe}} 个时按实际个数分配，否则与原来一样预分配 {{pbMaxPrealloc}} 个，之后翻倍。
{{template "pbCountRun" (dict "Field" . "Limit" (pbCountProbe) "Probe" true)}}
				r.{{.Name}} = append(make({{.ReaderType}}, 0, len(r.{{.Name}})+max(_n, len(r.{{.Name}}))), r.{{.Name}}...)
			}
			r.{{.Name}} = append(r.{{.Name}}, sv)
{{- else if eq .Type "bytes"}}
			var bv []byte
			bv, in, err = utils.ReadBytes(in)
			if err != nil {
				return err
			}
			bv = r.strArena.PutBytes(bv) // The string must be copied; otherwise, Reset() may cause the string content to be set to \0.
			if len(r.{{.Name}}) == cap(r.{{.Name}}) {
				// [安全加固] 不再固定预分配 64 个：紧邻的元素不足 {{pbCountProbe}} 个时按实际个数分配，否则与原来一样预分配 {{pbMaxPrealloc}} 个，之后翻倍。
{{template "pbCountRun" (dict "Field" . "Limit" (pbCountProbe) "Probe" true)}}
				r.{{.Name}} = append(make({{.ReaderType}}, 0, len(r.{{.Name}})+max(_n, len(r.{{.Name}}))), r.{{.Name}}...)
			}
			r.{{.Name}} = append(r.{{.Name}}, bv)
{{- else}}
			var subData []byte
			subData, in, err = utils.ConsumeBytes(in)
			if err != nil {
				return err
			}
			if len(r.{{.Name}}) == cap(r.{{.Name}}) {
				// [安全加固] 不再固定预分配 64 个 message：按紧邻的元素个数精确扩容（至少翻倍），分配量不超过真实元素数的 2 倍。
{{template "pbCountRun" (dict "Field" . "Limit" "" "Probe" false)}}
				r.{{.Name}} = append(make({{.ReaderType}}, 0, len(r.{{.Name}})+max(_n, len(r.{{.Name}}))), r.{{.Name}}...)
			}
			var elem {{readerElemType .}}
			if err = elem.fromProtobufWithArena(subData, r.strArena, depth+1); err != nil {
				return err
			}
			r.{{.Name}} = append(r.{{.Name}}, elem)
{{- end}}
{{- else if .IsMsg}}
			var subData []byte
			subData, in, err = utils.ConsumeBytes(in)
			if err != nil {
				return err
			}
{{- if .IsRecursive}}
			if r.{{.Name}} == nil {
				r.{{.Name}} = &{{.ReaderType}}{}
			}
			r._has{{.Name}} = true
{{- end}}
			if err = r.{{.Name}}.fromProtobufWithArena(subData, r.strArena, depth+1); err != nil {
				return err
			}
{{- else if .IsDecimal}}
			if len(in) < 8 {
				return io.ErrUnexpectedEOF
			}
			_rawDouble{{.Name}} := {{pbFixedRead "double" "in"}}
			in = in[8:]
			r.{{.Name}} = decimal.MustNew(int64(math.Round(_rawDouble{{.Name}}*math.Pow10({{.DecimalRound}}))), {{.DecimalRound}})
{{- else if pbFixedSize .Type}}
			if len(in) < {{pbFixedSize .Type}} {
				return io.ErrUnexpectedEOF
			}
			r.{{.Name}} = {{pbFixedRead .Type "in"}}
			in = in[{{pbFixedSize .Type}}:]
{{- else if eq .Type "sint32"}}
			if wt == utils.WireTypeVarint {
{{template "pbVarint" (dict "Buf" "in" "I" "\t\t\t\t")}}
				r.{{.Name}} = {{pbVarintConv "sint32" "_v"}}
			} else if wt == utils.WireType32bit {
				// This is only compatibility decoding logic; there is no risk.
				// Note: the RewriteDatatype feature may make the binary format incompatible with code generated by other tools, so the data cannot be decoded
				if len(in) < 4 {
					return io.ErrUnexpectedEOF
				}
				r.{{.Name}} = int32(binary.LittleEndian.Uint32(in))
				in = in[4:]
			} else {
				return fmt.Errorf("proto: wrong wireType = %d for field {{.Name}}", wt)
			}
{{- else if eq .Type "sint64"}}
			if wt == utils.WireTypeVarint {
{{template "pbVarint" (dict "Buf" "in" "I" "\t\t\t\t")}}
				r.{{.Name}} = {{pbVarintConv "sint64" "_v"}}
			} else if wt == utils.WireType64bit {
				if len(in) < 8 {
					return io.ErrUnexpectedEOF
				}
				r.{{.Name}} = int64(binary.LittleEndian.Uint64(in))
				in = in[8:]
			} else {
				return fmt.Errorf("proto: wrong wireType = %d for field {{.Name}}", wt)
			}
{{- else if eq .Type "int32"}}
			if wt == utils.WireTypeVarint {
{{template "pbVarint" (dict "Buf" "in" "I" "\t\t\t\t")}}
				r.{{.Name}} = {{pbVarintConv "int32" "_v"}}
			} else if wt == utils.WireType32bit {
				if len(in) < 4 {
					return io.ErrUnexpectedEOF
				}
				r.{{.Name}} = int32(binary.LittleEndian.Uint32(in))
				in = in[4:]
			} else {
				return fmt.Errorf("proto: wrong wireType = %d for field {{.Name}}", wt)
			}
{{- else if eq .Type "int64"}}
			if wt == utils.WireTypeVarint {
{{template "pbVarint" (dict "Buf" "in" "I" "\t\t\t\t")}}
				r.{{.Name}} = {{pbVarintConv "int64" "_v"}}
			} else if wt == utils.WireType64bit {
				if len(in) < 8 {
					return io.ErrUnexpectedEOF
				}
				r.{{.Name}} = int64(binary.LittleEndian.Uint64(in))
				in = in[8:]
			} else {
				return fmt.Errorf("proto: wrong wireType = %d for field {{.Name}}", wt)
			}
{{- else if eq .Type "uint32"}}
			if wt == utils.WireTypeVarint {
{{template "pbVarint" (dict "Buf" "in" "I" "\t\t\t\t")}}
				r.{{.Name}} = {{pbVarintConv "uint32" "_v"}}
			} else if wt == utils.WireType32bit {
				if len(in) < 4 {
					return io.ErrUnexpectedEOF
				}
				r.{{.Name}} = binary.LittleEndian.Uint32(in)
				in = in[4:]
			} else {
				return fmt.Errorf("proto: wrong wireType = %d for field {{.Name}}", wt)
			}
{{- else if eq .Type "uint64"}}
			if wt == utils.WireTypeVarint {
{{template "pbVarint" (dict "Buf" "in" "I" "\t\t\t\t")}}
				r.{{.Name}} = {{pbVarintConv "uint64" "_v"}}
			} else if wt == utils.WireType64bit {
				if len(in) < 8 {
					return io.ErrUnexpectedEOF
				}
				r.{{.Name}} = binary.LittleEndian.Uint64(in)
				in = in[8:]
			} else {
				return fmt.Errorf("proto: wrong wireType = %d for field {{.Name}}", wt)
			}
{{- else if eq .Type "bool"}}
{{template "pbVarint" (dict "Buf" "in" "I" "\t\t\t")}}
			r.{{.Name}} = _v != 0
{{- else if eq .Type "string"}}
			r.{{.Name}}, in, err = utils.ReadString(in)
			if err != nil {
				return err
			}
			r.{{.Name}} = r.strArena.PutString(r.{{.Name}}) // The string must be copied; otherwise, Reset() may cause the string content to be set to \0.
{{- else if eq .Type "bytes"}}
			r.{{.Name}}, in, err = utils.ReadBytes(in)
			if err != nil {
				return err
			}
			r.{{.Name}} = r.strArena.PutBytes(r.{{.Name}}) // The string must be copied; otherwise, Reset() may cause the string content to be set to \0.
{{- else}}
{{template "pbVarint" (dict "Buf" "in" "I" "\t\t\t")}}
			r.{{.Name}} = {{.ReaderType}}(int32(_v))
{{- end}}
{{- end}}
		default:
			// [安全加固] 字段号必须在 1..2^29-1 之间（protobuf 规范，protobuf-go 同样拒绝）。
			// 只在未知字段分支检查，已知字段不经过这里，没有额外开销。
			if fieldNum < 1 || fieldNum > 536870911 {
				return fmt.Errorf("proto: invalid field number %d", fieldNum)
			}
			var err2 error
			in, err2 = utils.SkipField(wt, in)
			if err2 != nil {
				return err2
			}
		}
	}
	return nil
}
{{end -}}
{{end -}}
