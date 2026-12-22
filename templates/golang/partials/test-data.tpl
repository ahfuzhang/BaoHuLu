{{define "fn/sampleScalarFallback"}}{{- if index .Args 0 -}}{{printf "%s(1)" (index .Args 0)}}{{- else -}}1{{- end -}}{{end}}
{{define "fn/benchSliceFallback"}}{{- $field := index .Args 0 -}}{{- if $field.IsMsg -}}{{printf "for i := 0; i < 101; i++ {\n\t\t\ts[i] = benchBuild%s()\n\t\t}" (elemType $field.GoType)}}{{- else -}}{{"for i := 0; i < 101; i++ {\n\t\t\ts[i] = 1\n\t\t}"}}{{- end -}}{{end}}
{{define "fn/mapKeyZeroLit"}}{{- $field := index .Args 0 -}}{{- if eq $field.MapKey "string" -}}""{{- else if eq $field.MapKey "bool" -}}false{{- else -}}{{mapKeyGoType $field.MapKey}}(0){{- end -}}{{end}}
{{define "fn/msgValMapGoType"}}{{- $field := index .Args 0 -}}map[{{mapKeyGoType $field.MapKey}}]*{{$field.MapVal}}{{end}}
{{define "fn/mapWriterGoType"}}{{- $field := index .Args 0 -}}{{- if $field.MapValIsMsg -}}{{msgValMapGoType $field}}{{- else -}}{{$field.GoType}}{{- end -}}{{end}}
{{define "fn/sampleKey"}}{{- $type := index .Args 0 -}}{{- if eq $type "string" -}}"k"{{- else if eq $type "bool" -}}true{{- else -}}{{sampleScalar $type ""}}{{- end -}}{{end}}
{{define "fn/sampleLit"}}
{{- $field := index .Args 0 -}}
{{- if $field.Map -}}{{- $key := sampleKey $field.MapKey -}}
{{- if $field.MapValIsMsg -}}{{- if $field.ElemIsRecursive -}}nil{{- else -}}
{{printf "(func() map[%s]*%s { v := makeSample%s(); return map[%s]*%s{%s: &v} }())" (mapKeyGoType $field.MapKey) $field.MapVal $field.MapVal (mapKeyGoType $field.MapKey) $field.MapVal $key}}
{{- end -}}{{- else -}}{{printf "%s{%s: %s}" $field.GoType $key (sampleScalar $field.MapVal $field.MapVal)}}{{- end -}}
{{- else if $field.Repeated -}}{{- if and $field.IsMsg $field.ElemIsRecursive -}}nil{{- else if $field.IsMsg -}}{{printf "%s{makeSample%s()}" $field.GoType (elemType $field.GoType)}}{{- else -}}{{printf "%s{%s}" $field.GoType (sampleScalar $field.Type (elemType $field.GoType))}}{{- end -}}
{{- else if $field.IsMsg -}}{{- if $field.IsRecursive -}}nil{{- else if $field.InCycle -}}{{printf "makeSample%sBase()" $field.GoType}}{{- else -}}{{printf "makeSample%s()" $field.GoType}}{{- end -}}
{{- else if $field.IsDecimal -}}decimal.MustParse("1.12345"){{- else -}}{{sampleScalar $field.Type $field.GoType}}{{- end -}}
{{end}}
{{define "fn/sampleLitFull"}}
{{- $field := index .Args 0 -}}
{{- if and $field.IsMsg $field.IsRecursive -}}{{printf "(func() *%s { v := makeSample%sBase(); return &v }())" $field.GoType $field.GoType}}
{{- else if and $field.Map $field.MapValIsMsg $field.ElemIsRecursive -}}
{{- if eq $field.MapKey "bool" -}}nil{{- else -}}{{printf "(func() map[%s]*%s { v := makeSample%sBase(); return map[%s]*%s{%s: &v} }())" (mapKeyGoType $field.MapKey) $field.MapVal $field.MapVal (mapKeyGoType $field.MapKey) $field.MapVal (sampleKey $field.MapKey)}}{{- end -}}
{{- else if and $field.Repeated $field.IsMsg $field.ElemIsRecursive -}}{{printf "%s{makeSample%sBase()}" $field.GoType (elemType $field.GoType)}}
{{- else if and $field.IsMsg $field.InCycle -}}{{printf "makeSample%s()" $field.GoType}}
{{- else -}}nil{{- end -}}
{{end}}
{{define "fn/benchMapFill"}}
{{- $field := index .Args 0 -}}{{- $type := mapKeyGoType $field.MapKey -}}
{{- if $field.MapValIsMsg -}}
{{- if eq $field.MapKey "string" -}}{{printf "for i := 0; i < 101; i++ {\n\t\t\tv := benchBuild%s()\n\t\t\tm[strconv.Itoa(i)] = &v\n\t\t}" $field.MapVal}}
{{- else if eq $field.MapKey "bool" -}}{{printf "v1 := benchBuild%s()\n\t\tm[false] = &v1\n\t\tv2 := benchBuild%s()\n\t\tm[true] = &v2" $field.MapVal $field.MapVal}}
{{- else -}}{{printf "for i := %s(0); i < 101; i++ {\n\t\t\tv := benchBuild%s()\n\t\t\tm[i] = &v\n\t\t}" $type $field.MapVal}}{{- end -}}
{{- else -}}{{- $literal := benchScalarMapValLit $field.MapVal -}}
{{- if eq $field.MapKey "string" -}}{{printf "for i := 0; i < 101; i++ {\n\t\t\tm[strconv.Itoa(i)] = %s\n\t\t}" $literal}}
{{- else if eq $field.MapKey "bool" -}}{{printf "m[false] = %s\n\t\tm[true] = %s" $literal $literal}}
{{- else -}}{{printf "for i := %s(0); i < 101; i++ {\n\t\t\tm[i] = %s\n\t\t}" $type $literal}}{{- end -}}{{- end -}}
{{end}}
{{define "fn/benchMapFillRecursive"}}
{{- $field := index .Args 0 -}}{{- $key := printf "%s(0)" (mapKeyGoType $field.MapKey) -}}
{{- if eq $field.MapKey "string" -}}{{- $key = "strconv.Itoa(0)" -}}{{- else if eq $field.MapKey "bool" -}}{{- $key = "0" -}}{{- end -}}
{{printf "v := benchBuild%sBase()\n\t\tm[%s] = &v" $field.MapVal $key}}
{{end}}
{{define "fn/benchSliceFillRecursive"}}{{printf "s[0] = benchBuild%sBase()" (elemType (index .Args 0).GoType)}}{{end}}
{{define "fn/boundaryLits"}}
{{- $type := index .Args 0 -}}{{- $result := list -}}
{{- if eq $type "int32" "sint32" "sfixed32" -}}{{- $result = list (dict "Label" "max" "Lit" "int32(math.MaxInt32)") (dict "Label" "min" "Lit" "int32(math.MinInt32)") -}}
{{- else if eq $type "uint32" "fixed32" -}}{{- $result = list (dict "Label" "max" "Lit" "uint32(math.MaxUint32)") -}}
{{- else if eq $type "int64" "sint64" "sfixed64" -}}{{- $result = list (dict "Label" "max" "Lit" "int64(math.MaxInt64)") (dict "Label" "min" "Lit" "int64(math.MinInt64)") -}}
{{- else if eq $type "uint64" "fixed64" -}}{{- $result = list (dict "Label" "max" "Lit" "uint64(math.MaxUint64)") -}}
{{- else if eq $type "float" -}}{{- $result = list (dict "Label" "max" "Lit" "float32(math.MaxFloat32)") (dict "Label" "neg_max" "Lit" "float32(-math.MaxFloat32)") (dict "Label" "smallest" "Lit" "float32(math.SmallestNonzeroFloat32)") -}}
{{- else if eq $type "double" -}}{{- $result = list (dict "Label" "max" "Lit" "math.MaxFloat64") (dict "Label" "neg_max" "Lit" "-math.MaxFloat64") (dict "Label" "smallest" "Lit" "math.SmallestNonzeroFloat64") -}}
{{- end -}}{{return $result}}
{{end}}
{{define "fn/numericBoundaryCases"}}
{{- $result := list -}}{{- range $field := index .Args 0 -}}
{{- if and (not $field.Map) (not $field.Repeated) (not $field.IsMsg) (not $field.IsRawBuf) (not $field.IsDecimal) -}}
{{- range boundaryLits $field.Type -}}{{- $result = append $result (dict "Label" (concat $field.Name "_" .Label) "FieldName" $field.Name "Lit" .Lit) -}}{{- end -}}
{{- end -}}{{- end -}}{{return $result}}
{{end}}
{{define "fn/hasNumericBoundaryFields"}}{{return (gt (len (numericBoundaryCases (index .Args 0))) 0)}}{{end}}
{{/* Go expression that is true when two values of one scalar type differ. Args: type, isDecimal, left, right. */ -}}
{{define "fn/scalarDiffers"}}
{{- $type := index .Args 0 -}}{{- $left := index .Args 2 -}}{{- $right := index .Args 3 -}}
{{- if index .Args 1 -}}{{printf "%s.Cmp(%s) != 0" $left $right}}
{{- else if eq $type "bytes" -}}{{printf "!bytes.Equal(%s, %s)" $left $right}}
{{- else if eq $type "double" "float" -}}{{printf "%s != %s && !(math.IsNaN(float64(%s)) && math.IsNaN(float64(%s)))" $left $right $left $right}}
{{- else -}}{{printf "%s != %s" $left $right}}{{- end -}}
{{end}}
{{/* Values of one scalar type that codecs tend to get wrong. Args: proto type, Go type. */ -}}
{{define "fn/edgeLits"}}
{{- $type := index .Args 0 -}}{{- $goType := index .Args 1 -}}{{- $result := list -}}
{{- if eq $type "string" -}}{{- $result = list "\"\"" "\" lead\"" "\"trail \"" "\"a: b\"" "\"# c\"" "\"x #y\"" "\"- x\"" "\"null\"" "\"{}[],\"" "\"'single' \\\"double\\\" back\\\\slash\"" "\"line1\\nline2\\r\\ttab\"" "\"\\x01\\b\\f\\u2028\"" "\"中文 😀\"" "\"&a=b%20+c;/?\"" -}}
{{- else if eq $type "bytes" -}}{{- $result = list "[]byte{}" "[]byte{0}" "[]byte{0xfb, 0xef, 0xbe}" "[]byte{0xff}" "[]byte(\"text\")" -}}
{{- else if eq $type "bool" -}}{{- $result = list "false" "true" -}}
{{- else if eq $type "float" -}}{{- $result = list "0" "-1.5" "0.1" "math.MaxFloat32" "-math.MaxFloat32" "math.SmallestNonzeroFloat32" "float32(math.NaN())" "float32(math.Inf(1))" "float32(math.Inf(-1))" -}}
{{- else if eq $type "double" -}}{{- $result = list "0" "-1.5" "0.1" "math.MaxFloat64" "-math.MaxFloat64" "math.SmallestNonzeroFloat64" "math.NaN()" "math.Inf(1)" "math.Inf(-1)" -}}
{{- else if eq $type "int32" "sint32" "sfixed32" -}}{{- $result = list "0" "42" "-1" "math.MaxInt32" "math.MinInt32" -}}
{{- else if eq $type "int64" "sint64" "sfixed64" -}}{{- $result = list "0" "42" "-1" "1 << 53" "math.MaxInt64" "math.MinInt64" -}}
{{- else if eq $type "uint32" "fixed32" -}}{{- $result = list "0" "42" "math.MaxUint32" -}}
{{- else if eq $type "uint64" "fixed64" -}}{{- $result = list "0" "42" "1 << 53" "math.MaxUint64" -}}
{{- else -}}{{- $result = list "0" "1" "-1" "math.MaxInt32" -}}{{- end -}}{{return $result}}
{{end}}
{{define "fn/edgeSlice"}}{{- $goType := index .Args 1 -}}[]{{$goType}}{ {{- range $i, $lit := edgeLits (index .Args 0) $goType}}{{if $i}}, {{end}}{{$lit}}{{end -}} }{{end}}
{{/* Expression that turns an integer expression into a map key. Args: key type, integer expression. */ -}}
{{define "fn/indexKey"}}{{- $type := index .Args 0 -}}{{- $index := index .Args 1 -}}{{- if eq $type "string" -}}strconv.Itoa({{$index}}){{- else if eq $type "bool" -}}{{$index}}%2 == 1{{- else -}}{{mapKeyGoType $type}}({{$index}}){{- end -}}{{end}}
