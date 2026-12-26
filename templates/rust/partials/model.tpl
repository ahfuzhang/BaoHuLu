{{- /*
  Rust 模板的局部模型：只在模板内计算 Rust 的命名、类型和 codec 标记类型，核心不知道任何 Rust 规则。

  每个字段在生成代码里只对应一次运行库（crate baohulu）的泛型 helper 调用，
  字段的类型差异全部体现在 codec 标记类型（codec::Int32、codec::Str、codec::Msg<T> ...）上，
  由编译器单态化、内联；模板不按类型展开解析逻辑。
*/ -}}

{{- /* proto 标量 -> Rust 类型、codec 标记、wire type。Reader 是 Readonly 类型里的存储类型。
  Max 是 protobuf 值的最大字节数（与运行库 Scalar::MAX_LEN 相同），用于在生成时求出一组标量字段的最大长度。 */ -}}
{{define "fn/rsScalars"}}{{return (dict
  "double"   (dict "Codec" "codec::Double"   "Type" "f64"     "Reader" "f64"            "Wire" 1 "Max" 8 "Kind" "scalar")
  "float"    (dict "Codec" "codec::Float"    "Type" "f32"     "Reader" "f32"            "Wire" 5 "Max" 4 "Kind" "scalar")
  "int32"    (dict "Codec" "codec::Int32"    "Type" "i32"     "Reader" "i32"            "Wire" 0 "Max" 10 "Kind" "scalar")
  "int64"    (dict "Codec" "codec::Int64"    "Type" "i64"     "Reader" "i64"            "Wire" 0 "Max" 10 "Kind" "scalar")
  "uint32"   (dict "Codec" "codec::UInt32"   "Type" "u32"     "Reader" "u32"            "Wire" 0 "Max" 5 "Kind" "scalar")
  "uint64"   (dict "Codec" "codec::UInt64"   "Type" "u64"     "Reader" "u64"            "Wire" 0 "Max" 10 "Kind" "scalar")
  "sint32"   (dict "Codec" "codec::SInt32"   "Type" "i32"     "Reader" "i32"            "Wire" 0 "Max" 5 "Kind" "scalar")
  "sint64"   (dict "Codec" "codec::SInt64"   "Type" "i64"     "Reader" "i64"            "Wire" 0 "Max" 10 "Kind" "scalar")
  "fixed32"  (dict "Codec" "codec::Fixed32"  "Type" "u32"     "Reader" "u32"            "Wire" 5 "Max" 4 "Kind" "scalar")
  "fixed64"  (dict "Codec" "codec::Fixed64"  "Type" "u64"     "Reader" "u64"            "Wire" 1 "Max" 8 "Kind" "scalar")
  "sfixed32" (dict "Codec" "codec::SFixed32" "Type" "i32"     "Reader" "i32"            "Wire" 5 "Max" 4 "Kind" "scalar")
  "sfixed64" (dict "Codec" "codec::SFixed64" "Type" "i64"     "Reader" "i64"            "Wire" 1 "Max" 8 "Kind" "scalar")
  "bool"     (dict "Codec" "codec::Bool"     "Type" "bool"    "Reader" "bool"           "Wire" 0 "Max" 1 "Kind" "scalar")
  "string"   (dict "Codec" "codec::Str"      "Type" "String"  "Reader" "Cow<'a, str>"   "Wire" 2 "Kind" "string")
  "bytes"    (dict "Codec" "codec::Bytes"    "Type" "Vec<u8>" "Reader" "Cow<'a, [u8]>"  "Wire" 2 "Kind" "bytes")
)}}{{end}}

{{- /* Rust 关键字：字段名用 r#name；self/Self/super/crate 不能作 raw identifier，加下划线后缀。 */ -}}
{{define "fn/rsKeywords"}}{{return (split "as break const continue crate else enum extern false fn for if impl in let loop match mod move mut pub ref return self Self static struct super trait true type unsafe use where while async await dyn abstract become box do final macro override priv typeof unsized virtual yield try gen union" " ")}}{{end}}

{{define "fn/rsIdent"}}
{{- $name := index .Args 0 -}}{{- $result := $name -}}
{{- range rsKeywords -}}{{- if eq . $name -}}
{{- if eq $name "self" "Self" "super" "crate" -}}{{- $result = concat $name "_" -}}{{- else -}}{{- $result = concat "r#" $name -}}{{- end -}}
{{- end -}}{{- end -}}{{return $result}}{{end}}

{{- /* 生成代码中直接使用的名字：消息/枚举不能与它们同名，否则会与导入或 prelude 冲突。 */ -}}
{{define "fn/rsReservedTypeNames"}}{{return (split "codec json pb Cow Map Writer String Vec Option Box Some None Ok Err Result Default PartialEq Clone Debug Copy Eq Hash PhantomData Self" " ")}}{{end}}

{{- /* 一个类型引用（字段值或 map 的值）的描述。 */ -}}
{{define "fn/rsValue"}}
{{- $ref := index .Args 0 -}}{{- $field := index .Args 1 -}}
{{- if eq $ref.Kind "scalar" -}}{{return (get rsScalars $ref.RawName)}}
{{- else if eq $ref.Kind "enum" -}}
{{- $name := $ref.Enum.Name -}}
{{- return (dict "Codec" (printf "codec::Enum<%s>" $name) "DecCodec" (printf "codec::Enum<%s>" $name) "Type" $name "Reader" $name "Wire" 0 "Max" 10 "Kind" "enum") -}}
{{- else if eq $ref.Kind "message" -}}
{{- $name := $ref.Message.Name -}}
{{- return (dict "Codec" (printf "codec::Msg<%s>" $name) "DecCodec" (printf "codec::Msg<Readonly%s<'a>>" $name) "Type" $name "Reader" (printf "Readonly%s<'a>" $name) "ReaderName" (concat "Readonly" $name) "Wire" 2 "Kind" "message" "MessageID" $ref.Message.ID) -}}
{{- else -}}{{fail (printf "%s: the Rust templates do not support imported type %s" $field.Location $ref.RawName)}}
{{- end -}}{{end}}

{{define "fn/rsField"}}
{{- $field := index .Args 0 -}}{{- $message := index .Args 1 -}}{{- $pooled := index .Args 2 -}}
{{- $name := $field.Name -}}{{- $json := $field.Name -}}
{{- range $field.Annotations -}}
{{- if eq .Name "varname" -}}{{- $name = .Value -}}{{- else if eq .Name "jsonname" -}}{{- $json = .Value -}}{{- end -}}
{{- end -}}
{{- if or (not (matches "^[ -~]*$" $json)) (contains $json "\"") (contains $json "\\") -}}{{fail (printf "%s: JSON name %q must be printable ASCII without quotes or backslashes" $field.Location $json)}}{{- end -}}
{{- $ident := rsIdent (snakeCase $name) -}}
{{- if not (matches "^(r#)?[a-z_][a-z0-9_]*$" $ident) -}}{{fail (printf "%s: invalid Rust field name %s" $field.Location $ident)}}{{- end -}}
{{- if $field.DecimalRound -}}{{fail (printf "%s: @decimal is not supported by the Rust templates" $field.Location)}}{{- end -}}
{{- $value := rsValue $field.Type $field -}}
{{- $label := "single" -}}{{- if $field.Map -}}{{- $label = "map" -}}{{- else if $field.Repeated -}}{{- $label = "repeated" -}}{{- end -}}
{{- $key := dict -}}
{{- if $field.Map -}}{{- $key = rsValue $field.MapKey $field -}}{{- end -}}
{{- $isMsg := eq $value.Kind "message" -}}
{{- $inCycle := and $isMsg (reachable .Analysis.Dependencies $field.Type.SymbolID $message.ID) -}}
{{- $boxed := and (eq $label "single") $isMsg (or $inCycle $field.Recursive) -}}
{{- $pool := false -}}
{{- if $boxed -}}{{- $pool = true -}}
{{- else if and (ne $label "single") $isMsg -}}{{- $pool = or (get $pooled $value.MessageID) (not (has $pooled $value.MessageID)) -}}{{- end -}}
{{- $writer := $value.Type -}}{{- $reader := $value.Reader -}}{{- $poolType := "" -}}
{{- if eq $label "map" -}}
{{- $writer = printf "Map<%s, %s>" $key.Type $value.Type -}}{{- $reader = printf "Map<%s, %s>" $key.Reader $value.Reader -}}
{{- else if eq $label "repeated" -}}
{{- $writer = printf "Vec<%s>" $value.Type -}}{{- $reader = printf "Vec<%s>" $value.Reader -}}
{{- else if $boxed -}}
{{- $writer = printf "Option<Box<%s>>" $value.Type -}}{{- $reader = printf "Option<Box<%s>>" $value.Reader -}}
{{- end -}}
{{- if $boxed -}}{{- $poolType = printf "Option<Box<%s>>" $value.Reader -}}{{- else if $pool -}}{{- $poolType = printf "Vec<%s>" $value.Reader -}}{{- end -}}
{{- $decCodec := or (get $value "DecCodec") $value.Codec -}}
{{- $tag := add (mul $field.Number 8) $value.Wire -}}
{{- $packable := and (eq $label "repeated") (eq $value.Kind "scalar" "enum") -}}
{{- return (dict
  "Name" $ident "PoolName" (printf "_%s_pool" (trimPrefix $ident "r#")) "ProtoName" $field.Name "Number" $field.Number "JsonName" $json
  "JsonKey" (printf ",\\\"%s\\\":" $json)
  "Label" $label "Kind" $value.Kind "Value" $value "Key" $key
  "Codec" $value.Codec "DecCodec" $decCodec
  "Writer" $writer "Reader" $reader "PoolType" $poolType "Boxed" $boxed "Pooled" (and $pool (not $boxed))
  "Tag" $tag "PackedTag" (add (mul $field.Number 8) 2) "Packable" $packable
  "Comments" $field.Comments "InCycle" $inCycle "TypeRef" $field.Type "KeyRef" $field.MapKey) -}}
{{end}}

{{- /* 整个 proto 文件的模型（memo 缓存）。按依赖顺序计算，先得到被引用 message 的 needsPool。 */ -}}
{{define "fn/rsSchemaModel"}}
{{- validateRust -}}
{{- $pooled := dict -}}{{- $messages := dict -}}
{{- range .Analysis.DependencyOrder -}}{{- if .Generate -}}
{{- $message := . -}}{{- $fields := list -}}{{- $needsPool := false -}}
{{- range .ActiveFields -}}
{{- $field := rsField . $message $pooled -}}{{- $fields = append $fields $field -}}
{{- if or (ne $field.Label "single") $field.Boxed (and (eq $field.Kind "message") (get $pooled $field.Value.MessageID)) -}}{{- $needsPool = true -}}{{- end -}}
{{- end -}}
{{- set $pooled .ID $needsPool -}}
{{- $leaf := true -}}{{- range $fields -}}{{- if or (ne .Label "single") (eq .Kind "message") -}}{{- $leaf = false -}}{{- end -}}{{- end -}}
{{- set $messages .ID (dict "Name" .Name "ReaderName" (concat "Readonly" .Name) "Fields" $fields "ByNumber" (sortBy $fields "Number") "PbGroups" (rsPbGroups (sortBy $fields "Number")) "Comments" .Comments "AsMap" .AsMap "AsArray" .AsArray "Module" (snakeCase .Name) "Leaf" $leaf) -}}
{{- end -}}{{- end -}}
{{- return (dict "Messages" $messages "Pooled" $pooled) -}}
{{end}}

{{- /*
  Protobuf 编码的字段分组（按字段号顺序）：连续 2 个及以上的标量/enum 单值字段合成一组（最多 16 个），
  生成 `let mut s = pb::scalars::<Max>(w);`：整组只做一次容量检查，Max 为各字段 tag 字节数与值的最大字节数之和；
  组内每个字段先判断有值再 `s.put`。其它字段（以及落单的标量字段）各自一组。
*/ -}}
{{define "fn/rsPbGroups"}}
{{- $groups := list -}}{{- $run := list -}}
{{- range index .Args 0 -}}
{{- if and (eq .Label "single") (eq .Kind "scalar" "enum") (not .Boxed) -}}
{{- $run = append $run . -}}
{{- if eq (len $run) 16 -}}{{- $groups = append $groups (rsScalarGroup $run) -}}{{- $run = list -}}{{- end -}}
{{- else -}}
{{- if $run -}}{{- $groups = append $groups (rsScalarGroup $run) -}}{{- $run = list -}}{{- end -}}
{{- $groups = append $groups (dict "Field" .) -}}
{{- end -}}
{{- end -}}
{{- if $run -}}{{- $groups = append $groups (rsScalarGroup $run) -}}{{- end -}}
{{- return $groups -}}
{{end}}

{{define "fn/rsScalarGroup"}}
{{- $run := index .Args 0 -}}
{{- if eq (len $run) 1 -}}{{return (dict "Field" (index $run 0))}}
{{- else -}}
{{- $max := 0 -}}
{{- range $run -}}{{- $max = add $max (add (rsTagLen .Tag) .Value.Max) -}}{{- end -}}
{{- return (dict "Run" $run "Max" $max "First" (index $run 0).Number "Last" (index $run (sub (len $run) 1)).Number) -}}
{{- end -}}
{{end}}

{{- /* tag（字段号 << 3 | wire type）的 varint 字节数。 */ -}}
{{define "fn/rsTagLen"}}
{{- $tag := index .Args 0 -}}
{{- if lt $tag 128 -}}{{return 1}}{{- else if lt $tag 16384 -}}{{return 2}}{{- else if lt $tag 2097152 -}}{{return 3}}{{- else if lt $tag 268435456 -}}{{return 4}}{{- else -}}{{return 5}}{{- end -}}
{{end}}

{{- /*
  字段“有值”的条件表达式：ToJSON / ToProtobuf 在生成代码里先判断，再调用运行库 helper 写入。
  数值 != 0（浮点 != 0.0）、bool 为 true、枚举 .0 != 0、string/bytes/repeated/map 非空。
  Box 的 message 用 `if let Some`，内联 message 不使用该条件。
*/ -}}
{{define "fn/rsIsSet"}}
{{- $f := index .Args 0 -}}{{- $v := printf "self.%s" $f.Name -}}
{{- if and (eq $f.Label "single") (eq $f.Kind "enum") -}}{{return (printf "%s.0 != 0" $v)}}
{{- else if and (eq $f.Label "single") (eq $f.Kind "scalar") -}}
{{- if eq $f.Value.Type "bool" -}}{{return $v}}
{{- else if eq $f.Value.Type "f64" "f32" -}}{{return (printf "%s != 0.0" $v)}}
{{- else -}}{{return (printf "%s != 0" $v)}}
{{- end -}}
{{- else -}}{{return (printf "!%s.is_empty()" $v)}}
{{- end -}}
{{end}}

{{define "fn/rsModel"}}
{{- $shared := memo "rsSchemaModel" -}}
{{- $result := dict "Msg" (dict) "Enum" .Enum "File" .File -}}
{{- if .Message -}}{{- set $result "Msg" (get $shared.Messages .Message.ID) -}}{{- end -}}
{{- return $result -}}
{{end}}

{{define "fn/rsDocComment"}}{{- $indent := index .Args 1 -}}{{- range index .Args 0 -}}{{printf "%s///%s\n" $indent .}}{{- end -}}{{end}}

{{define "fn/validateRust"}}
{{- $reserved := rsReservedTypeNames -}}{{- $keywords := rsKeywords -}}
{{- $types := dict -}}{{- $modules := dict -}}
{{- range .Schema.Enums -}}{{- if .Values -}}
{{- $name := .Name -}}
{{- range $reserved -}}{{- if eq . $name -}}{{fail (printf "enum name %s is reserved by the Rust templates" $name)}}{{- end -}}{{- end -}}
{{- range $keywords -}}{{- if eq . $name -}}{{fail (printf "enum name %s is a Rust keyword" $name)}}{{- end -}}{{- end -}}
{{- if has $types $name -}}{{fail (printf "duplicate Rust type %s" $name)}}{{- end -}}{{- set $types $name true -}}
{{- if has $modules (snakeCase $name) -}}{{fail (printf "type %s maps to an already used Rust module name %s" $name (snakeCase $name))}}{{- end -}}{{- set $modules (snakeCase $name) true -}}
{{- $values := dict -}}
{{- range .Values -}}{{- if has $values .Name -}}{{fail (printf "%s: duplicate enum value %s" .Location .Name)}}{{- end -}}{{- set $values .Name true -}}
{{- if not (matches "^[A-Za-z_][A-Za-z0-9_]*$" .Name) -}}{{fail (printf "%s: invalid Rust constant name %s" .Location .Name)}}{{- end -}}{{- end -}}
{{- end -}}{{- end -}}
{{- range .Schema.Messages -}}{{- if .Generate -}}{{- $message := . -}}
{{- range list .Name (concat "Readonly" .Name) -}}{{- $name := . -}}
{{- range $reserved -}}{{- if eq . $name -}}{{fail (printf "message name %s is reserved by the Rust templates" $name)}}{{- end -}}{{- end -}}
{{- range $keywords -}}{{- if eq . $name -}}{{fail (printf "message name %s is a Rust keyword" $name)}}{{- end -}}{{- end -}}
{{- if has $types $name -}}{{fail (printf "duplicate Rust type %s" $name)}}{{- end -}}{{- set $types $name true -}}
{{- end -}}
{{- if has $modules (snakeCase .Name) -}}{{fail (printf "type %s maps to an already used Rust module name %s" .Name (snakeCase .Name))}}{{- end -}}{{- set $modules (snakeCase .Name) true -}}
{{- $names := dict -}}
{{- range .ActiveFields -}}
{{- $name := .Name -}}{{- range .Annotations -}}{{- if eq .Name "varname" -}}{{- $name = .Value -}}{{- end -}}{{- end -}}
{{- $ident := rsIdent (snakeCase $name) -}}
{{- if has $names $ident -}}{{fail (printf "%s: duplicate Rust field name %s" .Location $ident)}}{{- end -}}{{- set $names $ident true -}}
{{- if hasPrefix $ident "_" -}}{{fail (printf "%s: Rust field names starting with _ are reserved: %s" .Location $ident)}}{{- end -}}
{{- end -}}
{{- if and .AsMap (or (ne (len .ActiveFields) 1) (not (index .ActiveFields 0).Map)) -}}{{fail (printf "%s: @AsMap needs exactly one map field" .Location)}}{{- end -}}
{{- if and .AsArray (or (ne (len .ActiveFields) 1) (not (index .ActiveFields 0).Repeated) (index .ActiveFields 0).Map) -}}{{fail (printf "%s: @AsArray needs exactly one repeated field" .Location)}}{{- end -}}
{{- end -}}{{- end -}}
{{end}}
