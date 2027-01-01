{{define "fn/hasAnyRecursiveField"}}{{- $found := false -}}{{- range $field := index .Args 0 -}}{{- if $field.InCycle -}}{{- $found = true -}}{{- end -}}{{- end -}}{{return $found}}{{end}}
{{define "fn/skipEncodingJSON"}}{{- $found := false -}}{{- range $field := index .Args 0 -}}{{- if or (and $field.Map (eq $field.MapKey "bool")) $field.IsMsg $field.MapValIsMsg $field.IsDecimal -}}{{- $found = true -}}{{- end -}}{{- end -}}{{return $found}}{{end}}
{{define "fn/hasMapsOrSlices"}}{{- $found := false -}}{{- range $field := index .Args 0 -}}{{- if or $field.Map $field.Repeated $field.IsMsg -}}{{- $found = true -}}{{- end -}}{{- end -}}{{return $found}}{{end}}
{{define "fn/hasMapsOrMsgs"}}{{- $found := false -}}{{- range $field := index .Args 0 -}}{{- if or $field.Map $field.IsMsg -}}{{- $found = true -}}{{- end -}}{{- end -}}{{return $found}}{{end}}
{{- /* Protobuf: a message whose fields are all fixed-size scalars (numbers, bool, enum, decimal; no string/bytes/repeated/map/message) has a maximum encoded size known at generation time. */ -}}
{{define "fn/isFixedScalarMsg"}}{{- $ok := gt (len (index .Args 0)) 0 -}}{{- range $field := index .Args 0 -}}{{- if or $field.Map $field.Repeated $field.IsMsg $field.IsRawBuf (eq $field.Type "string" "bytes") -}}{{- $ok = false -}}{{- end -}}{{- end -}}{{return $ok}}{{end}}
{{- /* JSON: a value-type message (object form, fields all numbers, bools or enums; no string/bytes/decimal/repeated/map/message) is decoded by the single-pass jsonscan reader. */ -}}
{{- /* The jsonscan statement that decodes one field, inside the generated decodeJSON (d is the *jsonscan.Decoder, r the message): one generic helper call per field. */ -}}
{{define "fn/jsonDecodeCall"}}{{- $f := index .Args 0 -}}
{{- $sc := jsonScalarClass $f.Type -}}{{- $scalar := "Int" -}}
{{- if eq $sc "string" -}}{{- $scalar = "String" -}}{{- else if eq $sc "bytes" -}}{{- $scalar = "Bytes" -}}{{- else if eq $sc "bool" -}}{{- $scalar = "Bool" -}}{{- else if eq $sc "float" -}}{{- $scalar = "Float" -}}{{- else if eq $sc "unsigned" "unsigned64" -}}{{- $scalar = "Uint" -}}{{- end -}}
{{- if $f.Map -}}
{{- $kc := jsonMapKeyClass $f.MapKey -}}{{- $kt := mapKeyGoType $f.MapKey -}}{{- $key := "jsonscan.KeyString" -}}
{{- if eq $kc "bool" -}}{{- $key = "jsonscan.KeyBool[bool]" -}}{{- else if eq $kc "signed32" "signed64" -}}{{- $key = printf "jsonscan.KeyInt[%s]" $kt -}}{{- else if eq $kc "unsigned32" "unsigned64" -}}{{- $key = printf "jsonscan.KeyUint[%s]" $kt -}}{{- end -}}
{{- if $f.MapValIsMsg -}}jsonscan.MapMsg(d, &r.{{$f.Name}}, &r._{{$f.Name}}Arr, {{$key}}, (*{{readonlyTypeName $f.MapVal}}).decodeJSON)
{{- else -}}
{{- $vc := jsonScalarClass $f.MapVal -}}{{- $vt := mapValGoType $f.MapVal -}}{{- $val := printf "jsonscan.IntVal[%s]" $vt -}}
{{- if eq $vc "string" -}}{{- $val = "jsonscan.StringVal" -}}{{- else if eq $vc "bytes" -}}{{- $val = "jsonscan.BytesVal" -}}{{- else if eq $vc "bool" -}}{{- $val = printf "jsonscan.BoolVal[%s]" $vt -}}{{- else if eq $vc "float" -}}{{- $val = printf "jsonscan.FloatVal[%s]" $vt -}}{{- else if eq $vc "unsigned" "unsigned64" -}}{{- $val = printf "jsonscan.UintVal[%s]" $vt -}}{{- end -}}
jsonscan.MapOf(d, &r.{{$f.Name}}, {{$key}}, {{$val}})
{{- end -}}
{{- else if $f.Repeated -}}
{{- if $f.IsMsg -}}jsonscan.RepeatedMsg(d, &r.{{$f.Name}}, (*{{elemType $f.ReaderType}}).decodeJSON)
{{- else -}}jsonscan.Repeated{{$scalar}}(d, &r.{{$f.Name}})
{{- end -}}
{{- else if $f.IsMsg -}}
{{- if $f.IsRecursive -}}jsonscan.MsgPtr(d, &r.{{$f.Name}}, &r._has{{$f.Name}}, (*{{$f.ReaderType}}).decodeJSON)
{{- else -}}jsonscan.Msg(d, &r.{{$f.Name}}, (*{{$f.ReaderType}}).decodeJSON)
{{- end -}}
{{- else if $f.IsDecimal -}}if c, ok := jsonscan.Scaled(d, {{$f.DecimalRound}}); ok {
				r.{{$f.Name}} = decimal.MustNew(c, {{$f.DecimalRound}})
			}
{{- else -}}jsonscan.{{$scalar}}(d, &r.{{$f.Name}})
{{- end -}}
{{end}}
{{define "fn/pbScalarWire"}}{{- $field := index .Args 0 -}}{{- $wire := 0 -}}{{- if or $field.IsDecimal (eq $field.Type "double" "fixed64" "sfixed64") -}}{{- $wire = 1 -}}{{- else if eq $field.Type "float" "fixed32" "sfixed32" -}}{{- $wire = 5 -}}{{- end -}}{{return $wire}}{{end}}
{{- /* Largest value size: fixed 8/4, bool 1, uint32/sint32 varint 5, other varints (int32 and enum are sign-extended to 64 bits) 10. */ -}}
{{define "fn/pbScalarMaxValueSize"}}{{- $field := index .Args 0 -}}{{- $size := 10 -}}{{- if or $field.IsDecimal (eq $field.Type "double" "fixed64" "sfixed64") -}}{{- $size = 8 -}}{{- else if eq $field.Type "float" "fixed32" "sfixed32" -}}{{- $size = 4 -}}{{- else if eq $field.Type "bool" -}}{{- $size = 1 -}}{{- else if eq $field.Type "uint32" "sint32" -}}{{- $size = 5 -}}{{- end -}}{{return $size}}{{end}}
{{define "fn/pbScalarMaxSize"}}{{- $size := 0 -}}{{- range $field := index .Args 0 -}}{{- $size = add $size (add (tagSize $field.Number (pbScalarWire $field)) (pbScalarMaxValueSize $field)) -}}{{- end -}}{{return $size}}{{end}}
{{define "fn/hasDecimalFields"}}{{- $found := false -}}{{- range $field := index .Args 0 -}}{{- if $field.IsDecimal -}}{{- $found = true -}}{{- end -}}{{- end -}}{{return $found}}{{end}}
{{define "fn/hasYamlFields"}}{{- $found := false -}}{{- range $field := index .Args 0 -}}{{- if ne $field.YamlName "" -}}{{- $found = true -}}{{- end -}}{{- end -}}{{return $found}}{{end}}
{{define "fn/hasStringOrBytesFields"}}{{- $found := false -}}{{- range $field := index .Args 0 -}}{{- if and (not $field.IsRawBuf) (or (and $field.Map (or (eq $field.MapKey "string") (eq $field.MapVal "string" "bytes") $field.MapValIsMsg)) (and (not $field.Map) (or (eq $field.Type "string" "bytes") $field.IsMsg))) -}}{{- $found = true -}}{{- end -}}{{- end -}}{{return $found}}{{end}}
{{define "fn/largeIntFields"}}{{- $result := list -}}{{- range $field := index .Args 0 -}}{{- if and (not $field.Map) (not $field.Repeated) (not $field.IsRawBuf) (isLargeIntType $field.Type) -}}{{- $result = append $result $field -}}{{- end -}}{{- end -}}{{return $result}}{{end}}
{{define "fn/floatFields"}}{{- $result := list -}}{{- range $field := index .Args 0 -}}{{- if and (not $field.Map) (not $field.Repeated) (not $field.IsMsg) (not $field.IsRawBuf) (not $field.IsDecimal) (eq $field.Type "float" "double") -}}{{- $result = append $result $field -}}{{- end -}}{{- end -}}{{return $result}}{{end}}
{{define "fn/decimalFields"}}{{- $result := list -}}{{- range $field := index .Args 0 -}}{{- if $field.IsDecimal -}}{{- $result = append $result $field -}}{{- end -}}{{- end -}}{{return $result}}{{end}}
{{define "fn/scalarStringFields"}}{{- $result := list -}}{{- range $field := index .Args 0 -}}{{- if and (not $field.Map) (not $field.Repeated) (not $field.IsMsg) (not $field.IsRawBuf) (eq $field.Type "string") -}}{{- $result = append $result $field -}}{{- end -}}{{- end -}}{{return $result}}{{end}}
{{define "fn/scalarBytesFields"}}{{- $result := list -}}{{- range $field := index .Args 0 -}}{{- if and (not $field.Map) (not $field.Repeated) (not $field.IsMsg) (not $field.IsRawBuf) (eq $field.Type "bytes") -}}{{- $result = append $result $field -}}{{- end -}}{{- end -}}{{return $result}}{{end}}
{{define "fn/repeatedStringFields"}}{{- $result := list -}}{{- range $field := index .Args 0 -}}{{- if and $field.Repeated (eq $field.Type "string") -}}{{- $result = append $result $field -}}{{- end -}}{{- end -}}{{return $result}}{{end}}
{{define "fn/repeatedBytesFields"}}{{- $result := list -}}{{- range $field := index .Args 0 -}}{{- if and $field.Repeated (eq $field.Type "bytes") -}}{{- $result = append $result $field -}}{{- end -}}{{- end -}}{{return $result}}{{end}}
{{define "fn/hasLargeIntFields"}}{{return (gt (len (largeIntFields (index .Args 0))) 0)}}{{end}}
{{define "fn/hasFloatFields"}}{{return (gt (len (floatFields (index .Args 0))) 0)}}{{end}}
{{define "fn/firstScalarField"}}{{- $result := dict -}}{{- range $field := index .Args 0 -}}{{- if and (not $result) (and (not $field.Map) (not $field.Repeated) (not $field.IsMsg) (not $field.IsRawBuf) (not $field.IsDecimal)) -}}{{- $result = $field -}}{{- end -}}{{- end -}}{{return $result}}{{end}}
{{define "fn/firstMsgField"}}{{- $result := dict -}}{{- range $field := index .Args 0 -}}{{- if and (not $result) (and $field.IsMsg (not $field.Repeated)) -}}{{- $result = $field -}}{{- end -}}{{- end -}}{{return $result}}{{end}}
{{define "fn/firstMapField"}}{{- $result := dict -}}{{- range $field := index .Args 0 -}}{{- if and (not $result) ($field.Map) -}}{{- $result = $field -}}{{- end -}}{{- end -}}{{return $result}}{{end}}
{{define "fn/firstRepeatedField"}}{{- $result := dict -}}{{- range $field := index .Args 0 -}}{{- if and (not $result) ($field.Repeated) -}}{{- $result = $field -}}{{- end -}}{{- end -}}{{return $result}}{{end}}
{{define "fn/firstBytesField"}}{{- $result := dict -}}{{- range $field := index .Args 0 -}}{{- if and (not $result) (and (not $field.Map) (not $field.Repeated) (not $field.IsRawBuf) (eq $field.Type "bytes")) -}}{{- $result = $field -}}{{- end -}}{{- end -}}{{return $result}}{{end}}
{{define "fn/firstStringKeyMapField"}}{{- $result := dict -}}{{- range $field := index .Args 0 -}}{{- if and (not $result) (and $field.Map (eq $field.MapKey "string")) -}}{{- $result = $field -}}{{- end -}}{{- end -}}{{return $result}}{{end}}
{{define "fn/firstNumericKeyMapField"}}{{- $result := dict -}}{{- range $field := index .Args 0 -}}{{- if and (not $result) (and $field.Map (not (eq $field.MapKey "string" "bool"))) -}}{{- $result = $field -}}{{- end -}}{{- end -}}{{return $result}}{{end}}
{{define "fn/firstMsgValMapField"}}{{- $result := dict -}}{{- range $field := index .Args 0 -}}{{- if and (not $result) (and $field.Map $field.MapValIsMsg) -}}{{- $result = $field -}}{{- end -}}{{- end -}}{{return $result}}{{end}}
{{define "fn/firstStringScalarField"}}{{- $result := dict -}}{{- range $field := index .Args 0 -}}{{- if and (not $result) (and (not $field.Map) (not $field.Repeated) (not $field.IsMsg) (not $field.IsRawBuf) (eq $field.Type "string")) -}}{{- $result = $field -}}{{- end -}}{{- end -}}{{return $result}}{{end}}
{{define "fn/needsDeepEqual"}}{{- $field := index .Args 0 -}}{{return (or $field.Map $field.Repeated $field.IsMsg)}}{{end}}
{{define "fn/excludeFromCompare"}}{{- $field := index .Args 0 -}}{{return (or $field.IsRawBuf (and $field.Map (eq $field.MapKey "bool")) (and (not $field.Map) (not $field.Repeated) (eq $field.Type "bytes")))}}{{end}}
{{define "fn/maxTagLen"}}{{- $name := index .Args 0 -}}{{- $width := 0 -}}{{- range index .Args 1 -}}{{- $size := add (add (len $name) (len .Name)) 3 -}}{{- if gt $size $width -}}{{- $width = $size -}}{{- end -}}{{- end -}}{{return $width}}{{end}}
{{define "fn/maxNameOfLen"}}{{return (add (maxTagLen (index .Args 0) (index .Args 1)) 3)}}{{end}}
{{define "fn/maxFieldNameLen"}}{{- $width := 0 -}}{{- range index .Args 0 -}}{{- if gt (len .Name) $width -}}{{- $width = len .Name -}}{{- end -}}{{- end -}}{{return $width}}{{end}}
{{define "fn/maxEnumValLen"}}{{- $width := 0 -}}{{- range index .Args 0 -}}{{- $size := len (enumValueGoName .Name) -}}{{- if gt $size $width -}}{{- $width = $size -}}{{- end -}}{{- end -}}{{return $width}}{{end}}
{{define "fn/writerFieldType"}}{{- $field := index .Args 0 -}}{{- if $field.IsDecimal -}}decimal.Decimal{{- else if and $field.Map $field.MapValIsMsg -}}map[{{mapKeyGoType $field.MapKey}}]*{{$field.MapVal}}{{- else if and $field.IsMsg $field.IsRecursive -}}*{{$field.GoType}}{{- else -}}{{$field.GoType}}{{- end -}}{{end}}
{{define "fn/readerFieldType"}}{{- $field := index .Args 0 -}}{{- if $field.IsRawBuf -}}int{{- else if $field.IsDecimal -}}decimal.Decimal{{- else if and $field.Map $field.MapValIsMsg -}}map[{{mapKeyGoType $field.MapKey}}]*Readonly{{$field.MapVal}}{{- else if and $field.IsMsg $field.IsRecursive -}}*{{$field.ReaderType}}{{- else -}}{{$field.ReaderType}}{{- end -}}{{end}}
{{define "fn/alignedLine"}}{{return (dict "Name" (index .Args 0) "TypeStr" (index .Args 1) "Comment" (list) "StructTag" "" "NameW" 0 "TypeW" 0)}}{{end}}
{{define "fn/alignFields"}}{{- $lines := index .Args 0 -}}{{- $group := list -}}{{- $groups := list -}}
{{- range $lines -}}{{- if .Comment -}}{{- $groups = append $groups $group -}}{{- $group = list -}}{{- end -}}{{- $group = append $group . -}}{{- end -}}
{{- $groups = append $groups $group -}}
{{- range $groups -}}{{- $width := 0 -}}{{- range . -}}{{- if gt (len .Name) $width -}}{{- $width = len .Name -}}{{- end -}}{{- end -}}
{{- $typeGroup := list -}}{{- $typeGroups := list -}}
{{- range . -}}{{- set . "NameW" $width -}}{{- if not .StructTag -}}{{- $typeGroups = append $typeGroups $typeGroup -}}{{- $typeGroup = list -}}{{- else -}}{{- $typeGroup = append $typeGroup . -}}{{- end -}}{{- end -}}
{{- $typeGroups = append $typeGroups $typeGroup -}}
{{- range $typeGroups -}}{{- $typeWidth := 0 -}}{{- range . -}}{{- if gt (len .TypeStr) $typeWidth -}}{{- $typeWidth = len .TypeStr -}}{{- end -}}{{- end -}}{{- range . -}}{{- set . "TypeW" $typeWidth -}}{{- end -}}{{- end -}}
{{- end -}}{{return $lines}}{{end}}
{{define "fn/writerAlignedFields"}}{{- $lines := list -}}{{- range index .Args 0 -}}{{- $line := alignedLine .Name (writerFieldType .) -}}{{- set $line "Comment" .Comment -}}{{- set $line "StructTag" .StructTag -}}{{- $lines = append $lines $line -}}{{- end -}}{{return (alignFields (append $lines (alignedLine "arena" "[]byte")))}}{{end}}
{{define "fn/readerAlignedFields"}}{{- $lines := list (alignedLine "strArena" "*jsonscan.Arena") -}}{{- range index .Args 0 -}}{{- if .IsRawBuf -}}{{- $lines = append $lines (alignedLine "rawBufferLen" "int") -}}{{- else -}}
{{- $line := alignedLine .Name (readerFieldType .) -}}{{- set $line "Comment" .Comment -}}{{- set $line "StructTag" .StructTag -}}{{- $lines = append $lines $line -}}
{{- if and .Map .MapValIsMsg -}}{{- $lines = append $lines (alignedLine (printf "_%sArr" .Name) (printf "[]Readonly%s" .MapVal)) -}}{{- end -}}
{{- if and .IsMsg .IsRecursive -}}{{- $lines = append $lines (alignedLine (concat "_has" .Name) "bool") -}}{{- end -}}{{- end -}}{{- end -}}{{return (alignFields $lines)}}{{end}}
{{define "fn/yamlKey"}}{{- $field := index .Args 0 -}}{{or $field.YamlName $field.JsonName}}{{end}}
{{define "fn/yamlKeyExpr"}}{{- if index .Args 0 -}}{{printf "_%s_%s_yamlKey" (index .Args 1) (index .Args 2).Name}}{{- else -}}{{printf "%q" (yamlKey (index .Args 2))}}{{- end -}}{{end}}
{{define "fn/yamlKeyAppendExpr"}}{{- if index .Args 0 -}}{{printf "_%s_%s_yamlKey+%q" (index .Args 1) (index .Args 2).Name (index .Args 3)}}{{- else -}}{{printf "%q" (concat (yamlKey (index .Args 2)) (index .Args 3))}}{{- end -}}{{end}}
{{define "fn/yamlCommentExpr"}}{{- $lines := index .Args 0 -}}{{- $index := index .Args 1 -}}{{- if and (lt $index (len $lines)) (gt (index $lines $index) 0) -}}{{printf "_yamlCommentLine%d" (index $lines $index)}}{{- else -}}{{printf "%q" (concat (index .Args 2) "\n")}}{{- end -}}{{end}}
{{define "fn/yamlInlineCommentExpr"}}{{- $field := index .Args 0 -}}{{- if gt $field.InlineCommentLineNum 0 -}}{{printf "_yamlInlineCommentLine%d" $field.InlineCommentLineNum}}{{- else -}}{{printf "%q" (concat $field.InlineComment "\n")}}{{- end -}}{{end}}
{{define "fn/hasAnyYamlComments"}}{{- $message := index .Args 0 -}}{{- $has := gt (len $message.CommentLineNums) 0 -}}{{- range $message.Fields -}}{{- if or .CommentLineNums (gt .InlineCommentLineNum 0) -}}{{- $has = true -}}{{- end -}}{{- end -}}{{return $has}}{{end}}
{{define "fn/writeTagBytes"}}{{- $number := index .Args 0 -}}{{- $wire := index .Args 1 -}}{{- $ind := "\t\t" -}}{{- if gt (len .Args) 2 -}}{{- $ind = index .Args 2 -}}{{- end -}}{{- $tag := add (mul $number 8) $wire -}}{{- $name := trimPrefix (wireName $wire) "utils.WireType" -}}
{{- if lt $tag 128 -}}i--{{"\n"}}{{$ind}}{{printf "dAtA[i] = %d /*field=%d, wireType=%s, (%d<<3)|%d (%d)*/" $tag $number $name $number $wire $tag}}
{{- else if lt $tag 16384 -}}{{- $low := add (mod $tag 128) 128 -}}{{- $high := div $tag 128 -}}i--{{"\n"}}{{$ind}}{{printf "dAtA[i] = %d /*field=%d, wireType=%s, (%d<<3)|%d=%d, byte[1]=%d>>7 (%d)*/" $high $number $name $number $wire $tag $tag $high}}{{"\n"}}{{$ind}}i--{{"\n"}}{{$ind}}{{printf "dAtA[i] = %d /*byte[0]=%d&0x7f|0x80 (%d)*/" $low $tag $low}}
{{- else -}}{{printf "i = utils.EncodeVarint(dAtA, i, %d) /*field=%d, wireType=%s, (%d<<3)|%d (%d)*/" $tag $number $name $number $wire $tag}}{{- end -}}{{end}}
{{/* fn/tagByteList renders the protobuf tag of (field number, wire type) as Go byte literals, e.g. "0xC2, 0x3E". */}}
{{define "fn/tagByteList"}}{{- range $i, $b := tagBytes (index .Args 0) (index .Args 1) -}}{{if $i}}, {{end}}{{printf "0x%02X" $b}}{{- end -}}{{end}}
