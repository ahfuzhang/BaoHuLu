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
