{{- /*
  Protobuf 解码（FromProtobuf.go.tpl）的安全加固子模板。

  背景：解码的输入来自网络，必须假设它是被恶意构造的。这里集中放置解码模板共用的
  限制值和代码片段，保证所有 message 的行为一致。工具函数（dependencies/golang/utils）
  保持简单、不加检查；所有防护都在生成代码里完成，并尽量放在循环外、一次判断完成。
*/ -}}

{{- /*
  pbMaxDepth：嵌套 message 的最大深度。

  每嵌套一层，解码函数就递归一层（每层约 1.7 KB 栈）。不限制深度时，约 3.6 MB 的
  Next{Next{...}} 就能把 goroutine 栈撑到 1 GB 上限，触发 "fatal error: stack overflow"，
  这个错误无法被 recover()，整个进程直接退出。

  取 100：与 Google.Protobuf(C#) 和 protobuf C++ 的默认值相同，正常业务数据远达不到；
  C# 模板使用同一个值，避免同一份数据在一种语言能解、另一种语言报错。
*/ -}}
{{define "fn/pbMaxDepth"}}100{{end}}

{{- /*
  pbMaxPrealloc：元素较小的 repeated / map（string/bytes、标量 map）一次预分配的元素个数上限，
  沿用原来的固定预分配值 64；之后由 append / map 正常扩容，所以预分配量不会比原来大。
*/ -}}
{{define "fn/pbMaxPrealloc"}}64{{end}}

{{- /*
  pbCountProbe：元素较小（string/bytes、标量 map）的字段只探测这么多个元素。
  连续出现这么多个就按“大集合”处理，像原来一样预分配 pbMaxPrealloc 个；
  最坏情况下预分配量是真实元素数的 4 倍（16 → 64），探测开销每个集合最多 16 步。
  元素是 message 的字段（单个 message 可达几百字节）不探测也不封顶，精确计数后一次分配到位：
  相对解码一个 message 的开销，计数可以忽略；而翻倍扩容会让总分配量变成约 3 倍。
*/ -}}
{{define "fn/pbCountProbe"}}16{{end}}

{{- /*
  pbCountRun：统计“从当前位置起，紧邻的同一字段的元素个数”（含刚读完的这一条），结果放在 _n，
  .Limit 不为空时最多数到 .Limit 个；.Probe 为 true 时，数满 .Limit 个就把 _n 设为 pbMaxPrealloc。

  参数：dict "Field" 字段描述 "Limit" 上限（空字符串表示不封顶）"Probe" 是否探测模式。
  用法：在 repeated（string/bytes/message）或 map 字段的 case 中，读完当前这一条之后
  （此时 in 指向下一个 tag）、需要分配时才调用。

  为什么需要：原来遇到第一条元素就固定预分配（slice 64 个、map 64 项、map 值数组 16 个），
  攻击者每 2~3 字节就能换来几 KB 的分配，嵌套后放大约 1000 倍（1 MB 输入分配约 1 GB）。
  按真实出现的个数分配后，分配量与输入里真实存在的元素数成正比，且永远不超过原来的预分配量。

  开销：只在需要分配时执行；长度只占 1 字节（元素 < 128 字节）时直接跳过，不调用函数，
  更长的元素交给 ConsumeBytes。遇到其他字段、数据不完整时只是停止计数，错误由后面的正式解码报告。
  循环条件保证 len(_p) > tag 长度，所以访问 _p[tag 长度] 和传给 ConsumeBytes 的切片都不会越界。
*/ -}}
{{define "pbCountRun"}}{{$tb := tagBytes .Field.Number 2}}{{$tl := len $tb}}				_n := 1
				for _p := in; {{if .Limit}}_n < {{.Limit}} && {{end}}len(_p) > {{$tl}}{{range $i, $b := $tb}} && _p[{{$i}}] == {{printf "0x%02x" $b}}{{end}}; _n++ {
					if _l := int(_p[{{$tl}}]); _l < 0x80 && _l < len(_p)-{{$tl}} {
						_p = _p[{{add $tl 1}}+_l:]
						continue
					}
					var _e error
					if _, _p, _e = utils.ConsumeBytes(_p[{{$tl}}:]); _e != nil {
						break
					}
				}
{{- if .Probe}}
				if _n == {{.Limit}} {
					_n = {{pbMaxPrealloc}} // 连续 {{.Limit}} 个以上：按大集合处理，与原来一样预分配 {{pbMaxPrealloc}} 个
				}
{{- end}}
{{- end}}

{{- /*
  pbFixedSize / pbFixedRead：定长字段（fixed32/fixed64/sfixed32/sfixed64/float/double）的内联读取。

  utils.ReadFixed32/ReadFixed64 的内联开销（99）超过 Go 的预算（80），每读一个定长字段都是一次真正的函数调用。
  生成代码里直接写“检查长度 + binary.LittleEndian.Uint32/Uint64 + 切片前移”，编译器在 len 检查之后能证明
  不会越界，最终只有一条 load 指令，没有函数调用，也没有额外的边界检查。

  用法（调用方必须先检查长度，否则会越界 panic）：
      if len(in) < {{pbFixedSize .Type}} { return io.ErrUnexpectedEOF }
      r.X = {{pbFixedRead .Type "in"}}
      in = in[{{pbFixedSize .Type}}:]
*/ -}}
{{define "fn/pbFixedSize"}}{{- $t := index .Args 0 -}}{{- if eq $t "double" "fixed64" "sfixed64" -}}{{return 8}}{{- else if eq $t "float" "fixed32" "sfixed32" -}}{{return 4}}{{- else -}}{{return 0}}{{- end -}}{{end}}
{{define "fn/pbFixedRead"}}{{- $t := index .Args 0 -}}{{- $b := index .Args 1 -}}
{{- if eq $t "double" -}}math.Float64frombits(binary.LittleEndian.Uint64({{$b}}))
{{- else if eq $t "float" -}}math.Float32frombits(binary.LittleEndian.Uint32({{$b}}))
{{- else if eq $t "fixed64" -}}binary.LittleEndian.Uint64({{$b}})
{{- else if eq $t "fixed32" -}}binary.LittleEndian.Uint32({{$b}})
{{- else if eq $t "sfixed64" -}}int64(binary.LittleEndian.Uint64({{$b}}))
{{- else if eq $t "sfixed32" -}}int32(binary.LittleEndian.Uint32({{$b}}))
{{- end -}}{{end}}

{{- /*
  pbTag / pbVarint：在生成阶段展开 tag 和 varint 的解码（仿照 vtprotobuf 的 UnmarshalVT），不调用 utils。

  utils.ConsumeTag / utils.ReadVarint 都超出 Go 的内联预算，每读一个 tag、一个 varint 都是一次函数调用，
  ValueTypes 这种只有标量的小 message 有约 60% 的时间花在这两个调用上。
  另外，字段多的 message 的 fromProtobuf 很容易超过 Go 的“大函数”阈值（约 5000 个节点），
  此后编译器只内联开销 ≤ 20 的函数，utils.ReadInt32 等也不再内联；在模板里直接展开，就不依赖编译器的内联决策。

  参数：dict "Buf" 缓冲区变量名 "I" 每行的缩进（若干 \t）；pbTag 另外需要 "Num" 字段号变量名、"Wt" wire type 变量名。
  前提：调用处必须已经保证 len(Buf) > 0（主循环 / map entry 循环的条件、tag 之后的长度检查都保证了这一点）。
  错误直接 return：截断返回 io.ErrUnexpectedEOF，超过 10 字节的 varint 返回 overflow 错误。
*/ -}}
{{define "pbTag"}}{{$i := .I}}{{$b := .Buf}}{{$i}}if _c := {{$b}}[0]; _c < 0x80 {
{{$i}}	{{.Num}}, {{.Wt}} = int(_c>>3), utils.WireType(_c&7)
{{$i}}	{{$b}} = {{$b}}[1:]
{{$i}}} else if len({{$b}}) > 1 && {{$b}}[1] < 0x80 {
{{$i}}	{{.Num}}, {{.Wt}} = int(_c&0x7f)>>3|int({{$b}}[1])<<4, utils.WireType(_c&7)
{{$i}}	{{$b}} = {{$b}}[2:]
{{$i}}} else {
{{$i}}	{{.Num}}, {{.Wt}}, {{$b}}, err = utils.ConsumeTag({{$b}}) // 字段号 >= 2048 或数据有误，很少见
{{$i}}}{{end}}

{{- /* pbVarint：把 Buf 开头的 varint 读到新变量 _v（uint64），并把 Buf 前移；之后由调用方用 pbVarintConv 转换类型。 */ -}}
{{define "pbVarint"}}{{$i := .I}}{{$b := .Buf}}{{$i}}_v := uint64({{$b}}[0])
{{$i}}if _v < 0x80 {
{{$i}}	{{$b}} = {{$b}}[1:]
{{$i}}} else {
{{$i}}	_v &= 0x7f
{{$i}}	_i := 1
{{$i}}	for _s := uint(7); ; _s += 7 {
{{$i}}		if _i >= len({{$b}}) {
{{$i}}			return io.ErrUnexpectedEOF
{{$i}}		}
{{$i}}		if _s >= 64 {
{{$i}}			return fmt.Errorf("proto: varint overflow")
{{$i}}		}
{{$i}}		_vb := {{$b}}[_i]
{{$i}}		_i++
{{$i}}		_v |= uint64(_vb&0x7f) << _s
{{$i}}		if _vb < 0x80 {
{{$i}}			break
{{$i}}		}
{{$i}}	}
{{$i}}	{{$b}} = {{$b}}[_i:]
{{$i}}}{{end}}

{{- /* pbIsVarint：标量类型是否按 varint 编码（不含 enum，enum 由调用方单独处理）。 */ -}}
{{define "fn/pbIsVarint"}}{{return (eq (index .Args 0) "int32" "int64" "uint32" "uint64" "sint32" "sint64" "bool")}}{{end}}

{{- /* pbVarintConv：把 uint64 变量（第二个参数）转换成标量类型（第一个参数）的值的表达式，zigzag 与 utils.ReadSint32/64 一致。 */ -}}
{{define "fn/pbVarintConv"}}{{- $t := index .Args 0 -}}{{- $v := index .Args 1 -}}
{{- if eq $t "int32" -}}int32({{$v}})
{{- else if eq $t "int64" -}}int64({{$v}})
{{- else if eq $t "uint32" -}}uint32({{$v}})
{{- else if eq $t "uint64" -}}{{$v}}
{{- else if eq $t "sint32" -}}int32(uint32({{$v}})>>1 ^ -(uint32({{$v}}) & 1))
{{- else if eq $t "sint64" -}}int64({{$v}}>>1 ^ -({{$v}} & 1))
{{- else if eq $t "bool" -}}{{$v}} != 0
{{- end -}}{{end}}
