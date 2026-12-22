English | [中文](./Benchmark_golang_cn.md)


## Macos + arm64

* JSON length: 16763 bytes

```text
go test -run=^$ -bench='.*AllTypes.*' -v
goos: darwin
goarch: arm64
pkg: github.com/ahfuzhang/BaoHuLu/examples/Demo
cpu: Apple M2
BenchmarkToJSON_AllTypes_Generated
BenchmarkToJSON_AllTypes_Generated-8               22024             63238 ns/op         265.08 MB/s           0 B/op          0 allocs/op
BenchmarkToJSON_AllTypes_EncodingJSON
BenchmarkToJSON_AllTypes_EncodingJSON-8             5550            234743 ns/op          71.41 MB/s       78011 B/op       2245 allocs/op
BenchmarkToJSON_AllTypes_Sonic
BenchmarkToJSON_AllTypes_Sonic-8                    5589            232264 ns/op          72.17 MB/s       78011 B/op       2245 allocs/op
BenchmarkFromJSON_AllTypes_Generated
BenchmarkFromJSON_AllTypes_Generated-8             15949             78486 ns/op         213.58 MB/s          30 B/op          0 allocs/op
BenchmarkFromJSON_AllTypes_EncodingJSON
BenchmarkFromJSON_AllTypes_EncodingJSON-8           3400            361209 ns/op          46.41 MB/s       74584 B/op       1562 allocs/op
BenchmarkFromJSON_AllTypes_Sonic
BenchmarkFromJSON_AllTypes_Sonic-8                  3028            375791 ns/op          44.61 MB/s       74584 B/op       1562 allocs/op
BenchmarkToProtobuf_AllTypes
BenchmarkToProtobuf_AllTypes-8                     40082             27310 ns/op         665.17 MB/s           0 B/op          0 allocs/op
BenchmarkFromProtobuf_AllTypes
BenchmarkFromProtobuf_AllTypes-8                   24741             47336 ns/op         383.77 MB/s           1 B/op          0 allocs/op
```

# 2026-05-05

## macos + arm64 + golang

```
go test -run=^$ -bench='.*AllTypes.*' -v  -benchtime=60s
goos: darwin
goarch: arm64
pkg: github.com/ahfuzhang/BaoHuLu/examples/Demo
cpu: Apple M2
BenchmarkToJSON_AllTypes_Generated
BenchmarkToJSON_AllTypes_Generated-8              487318            145568 ns/op         841.09 MB/s           0 B/op          0 allocs/op
BenchmarkToJSON_AllTypes_EncodingJSON
BenchmarkToJSON_AllTypes_EncodingJSON-8           115636            620130 ns/op         197.43 MB/s      318262 B/op       7039 allocs/op
BenchmarkToJSON_AllTypes_Sonic
BenchmarkToJSON_AllTypes_Sonic-8                  219277            334594 ns/op         365.92 MB/s      127262 B/op         40 allocs/op
BenchmarkFromJSON_AllTypes_Generated
BenchmarkFromJSON_AllTypes_Generated-8            197461            379330 ns/op         322.77 MB/s      174370 B/op        313 allocs/op
BenchmarkFromJSON_AllTypes_EncodingJSON
BenchmarkFromJSON_AllTypes_EncodingJSON-8          47475           1488364 ns/op          82.26 MB/s      284642 B/op       5598 allocs/op
BenchmarkFromJSON_AllTypes_Sonic
BenchmarkFromJSON_AllTypes_Sonic-8                251452            304255 ns/op         402.41 MB/s      275450 B/op        778 allocs/op
BenchmarkToProtobuf_AllTypes
BenchmarkToProtobuf_AllTypes-8                    709494            105106 ns/op         714.43 MB/s           0 B/op          0 allocs/op
BenchmarkFromProtobuf_AllTypes
BenchmarkFromProtobuf_AllTypes-8                  400658            184964 ns/op         405.98 MB/s      174097 B/op        311 allocs/op
BenchmarkToProtobufVT_AllTypes
BenchmarkToProtobufVT_AllTypes-8                  691990            104545 ns/op         718.26 MB/s           0 B/op          0 allocs/op
BenchmarkFromProtobufVT_AllTypes
BenchmarkFromProtobufVT_AllTypes-8                446850            154568 ns/op       485.81 MB/s       144513 B/op        601 allocs/op

After optimization:
BenchmarkFromProtobufVT_AllTypes-8                517660            138442 ns/op         542.40 MB/s      174353 B/op        313 allocs/op

BenchmarkProtobufSizeVT_AllTypes
BenchmarkProtobufSizeVT_AllTypes-8               2524764             26708 ns/op      2811.56 MB/s            0 B/op          0 allocs/op
PASS
ok      github.com/ahfuzhang/BaoHuLu/examples/Demo      863.311s

go test -run=^$ -bench='.*AllTypes.*' -v -benchtime=60s
goos: darwin
goarch: arm64
pkg: github.com/ahfuzhang/BaoHuLu/build/buf/golang/vtprotobuf
cpu: Apple M2
BenchmarkMarshalVT_AllTypes
BenchmarkMarshalVT_AllTypes-8             695641            105851 ns/op         709.40 MB/s       81920 B/op          1 allocs/op
BenchmarkUnmarshalVT_AllTypes
BenchmarkUnmarshalVT_AllTypes-8           396976            177052 ns/op         424.12 MB/s      234050 B/op       1591 allocs/op
PASS
ok      github.com/ahfuzhang/BaoHuLu/build/buf/golang/vtprotobuf        147.354s

```

# 2026-05-10

## Complex types

### JSON Performance

| Operation | BaoHuLu | encoding/json | bytedance/sonic |
|:----------|:-------:|:-------------:|:---------------:|
| json encode | 797.14 MB/s<br>0 B/op | 196.69 MB/s<br>318306 B/op<br><span style="color:red">+305.3%</span> | 381.06 MB/s<br>127281 B/op<br><span style="color:red">+109.2%</span> |
| json decode | 341.59 MB/s<br>174353 B/op | 83.80 MB/s<br>285073 B/op<br><span style="color:red">+307.6%</span> | 441.95 MB/s<br>275997 B/op<br><span style="color:green">-22.7%</span> |

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 761.21 MB/s<br>0 B/op | 799.61 MB/s<br>0 B/op<br><span style="color:green">-4.8%</span> |
| pb decode | 552.99 MB/s<br>174353 B/op | 418.86 MB/s<br>174097 B/op<br><span style="color:red">+32.0%</span> |

## Simple types

### JSON Performance

| Operation | BaoHuLu | encoding/json | bytedance/sonic |
|:----------|:-------:|:-------------:|:---------------:|
| json encode | 1.81 GB/s<br>0 B/op | 485.76 MB/s<br>352 B/op<br><span style="color:red">+273.3%</span> | 427.58 MB/s<br>374 B/op<br><span style="color:red">+324.1%</span> |
| json decode | 548.61 MB/s<br>0 B/op | 99.27 MB/s<br>328 B/op<br><span style="color:red">+452.7%</span> | 396.74 MB/s<br>571 B/op<br><span style="color:red">+38.3%</span> |

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 1.83 GB/s<br>0 B/op | 1.15 GB/s<br>0 B/op<br><span style="color:red">+59.8%</span> |
| pb decode | 1.13 GB/s<br>0 B/op | 693.28 MB/s<br>0 B/op<br><span style="color:red">+63.6%</span> |

## AllTypes, optimized caching of self-referencing objects

### JSON Performance

| Operation | BaoHuLu | encoding/json | bytedance/sonic |
|:----------|:-------:|:-------------:|:---------------:|
| json encode | 809.99 MB/s<br>0 B/op | 193.94 MB/s<br>318397 B/op<br><span style="color:red">+317.6%</span> | 361.65 MB/s<br>127442 B/op<br><span style="color:red">+124.0%</span> |
| json decode | 411.54 MB/s<br>59680 B/op | 83.26 MB/s<br>285058 B/op<br><span style="color:red">+394.3%</span> | 438.22 MB/s<br>277483 B/op<br><span style="color:green">-6.1%</span> |

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 744.06 MB/s<br>0 B/op | 789.26 MB/s<br>0 B/op<br><span style="color:green">-5.7%</span> |
| pb decode | 708.27 MB/s<br>86968 B/op | 510.56 MB/s<br>86840 B/op<br><span style="color:red">+38.7%</span> |

# 2026-05-11

```
GOEXPERIMENT=jsonv2 go test -run=^$ -bench='.*AllTypes.*' -v  -benchtime=60s
goos: darwin
goarch: arm64
pkg: github.com/ahfuzhang/BaoHuLu/examples/Demo
cpu: Apple M2
BenchmarkToJSON_AllTypes_Generated
BenchmarkToJSON_AllTypes_Generated-8              480729            148988 ns/op         821.78 MB/s           0 B/op          0 allocs/op
BenchmarkToJSON_AllTypes_EncodingJSON
BenchmarkToJSON_AllTypes_EncodingJSON-8            92494            774092 ns/op         158.17 MB/s      411042 B/op       3260 allocs/op
BenchmarkToJSON_AllTypes_Sonic
BenchmarkToJSON_AllTypes_Sonic-8                  223558            321565 ns/op         380.75 MB/s      127172 B/op         40 allocs/op
BenchmarkToJSON_AllTypes_EncodingJSONv2
BenchmarkToJSON_AllTypes_EncodingJSONv2-8         201386            386256 ns/op         316.98 MB/s      124377 B/op         77 allocs/op
BenchmarkFromJSON_AllTypes_Generated
BenchmarkFromJSON_AllTypes_Generated-8            193580            314195 ns/op         389.68 MB/s       59698 B/op         59 allocs/op
BenchmarkFromJSON_AllTypes_EncodingJSON
BenchmarkFromJSON_AllTypes_EncodingJSON-8          78952            917291 ns/op         133.47 MB/s      226292 B/op       1363 allocs/op
BenchmarkFromJSON_AllTypes_Sonic
BenchmarkFromJSON_AllTypes_Sonic-8                261181            277900 ns/op         440.57 MB/s      275452 B/op        778 allocs/op
BenchmarkFromJSON_AllTypes_EncodingJSONv2
BenchmarkFromJSON_AllTypes_EncodingJSONv2-8        96312            757191 ns/op         161.70 MB/s      226290 B/op       1360 allocs/op
BenchmarkToProtobuf_AllTypes
BenchmarkToProtobuf_AllTypes-8                    756259             96790 ns/op         775.81 MB/s           0 B/op          0 allocs/op
BenchmarkFromProtobuf_AllTypes
BenchmarkFromProtobuf_AllTypes-8                  480618            150222 ns/op         499.87 MB/s       86841 B/op        155 allocs/op
BenchmarkToProtobufVT_AllTypes
BenchmarkToProtobufVT_AllTypes-8                  731880            100051 ns/op         750.53 MB/s           0 B/op          0 allocs/op
BenchmarkFromProtobufVT_AllTypes
BenchmarkFromProtobufVT_AllTypes-8                668502            111442 ns/op         673.81 MB/s       86968 B/op        156 allocs/op
BenchmarkProtobufSizeVT_AllTypes
BenchmarkProtobufSizeVT_AllTypes-8               2688649             26674 ns/op        2815.16 MB/s           0 B/op          0 allocs/op
PASS
ok      github.com/ahfuzhang/BaoHuLu/examples/Demo      1008.093s
```

# 2026-05-11 14:30 Regression, ToJSON

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 746.12 MB/s<br>0 allocs/op | 143.13 MB/s<br>3260 allocs/op<br><span style="color:red">+421.3%</span> | 299.89 MB/s<br>77 allocs/op<br><span style="color:red">+148.8%</span> | 368.06 MB/s<br>40 allocs/op<br><span style="color:red">+102.7%</span> |
| json decode | 402.44 MB/s<br>59 allocs/op | 132.31 MB/s<br>1360 allocs/op<br><span style="color:red">+204.2%</span> | 159.26 MB/s<br>1360 allocs/op<br><span style="color:red">+152.7%</span> | 443.73 MB/s<br>779 allocs/op<br><span style="color:green">-9.3%</span> |

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 755.80 MB/s<br>0 allocs/op | 786.21 MB/s<br>0 allocs/op<br><span style="color:green">-3.9%</span> |
| pb decode | 710.09 MB/s<br>156 allocs/op | 504.12 MB/s<br>155 allocs/op<br><span style="color:red">+40.9%</span> |

# 2026-05-11 15:00, ToJSON, reverted to the previous implementation

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 799.95 MB/s<br>0 allocs/op | 148.91 MB/s<br>3260 allocs/op<br><span style="color:red">+437.2%</span> | 342.45 MB/s<br>77 allocs/op<br><span style="color:red">+133.6%</span> | 377.76 MB/s<br>40 allocs/op<br><span style="color:red">+111.8%</span> |
| json decode | 410.88 MB/s<br>59 allocs/op | 136.00 MB/s<br>1359 allocs/op<br><span style="color:red">+202.1%</span> | 165.25 MB/s<br>1359 allocs/op<br><span style="color:red">+148.6%</span> | 450.30 MB/s<br>779 allocs/op<br><span style="color:green">-8.8%</span> |

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 770.90 MB/s<br>0 allocs/op | 798.64 MB/s<br>0 allocs/op<br><span style="color:green">-3.5%</span> |
| pb decode | 722.04 MB/s<br>156 allocs/op | 512.73 MB/s<br>155 allocs/op<br><span style="color:red">+40.8%</span> |

# 2026-05-11 15:00, optimized FromJSON (slight performance drop)

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 821.47 MB/s<br>0 allocs/op | 157.05 MB/s<br>3260 allocs/op<br><span style="color:red">+423.1%</span> | 343.35 MB/s<br>77 allocs/op<br><span style="color:red">+139.3%</span> | 380.31 MB/s<br>40 allocs/op<br><span style="color:red">+116.0%</span> |
| json decode | 407.00 MB/s<br>59 allocs/op | 135.63 MB/s<br>1362 allocs/op<br><span style="color:red">+200.1%</span> | 164.66 MB/s<br>1362 allocs/op<br><span style="color:red">+147.2%</span> | 450.65 MB/s<br>779 allocs/op<br><span style="color:green">-9.7%</span> |

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 772.13 MB/s<br>0 allocs/op | 796.72 MB/s<br>0 allocs/op<br><span style="color:green">-3.1%</span> |
| pb decode | 726.75 MB/s<br>156 allocs/op | 503.09 MB/s<br>155 allocs/op<br><span style="color:red">+44.5%</span> |

# 2026-05-11 16:00,  performance of simple value types

## Round 1

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.88 GB/s<br>0 allocs/op | 344.68 MB/s<br>3 allocs/op<br><span style="color:red">+445.9%</span> | 352.95 MB/s<br>3 allocs/op<br><span style="color:red">+433.1%</span> | 432.80 MB/s<br>3 allocs/op<br><span style="color:red">+334.8%</span> |
| json decode | 530.36 MB/s<br>0 allocs/op | 173.36 MB/s<br>1 allocs/op<br><span style="color:red">+205.9%</span> | 222.42 MB/s<br>1 allocs/op<br><span style="color:red">+138.4%</span> | 403.26 MB/s<br>4 allocs/op<br><span style="color:red">+31.5%</span> |

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 1.85 GB/s<br>0 allocs/op | 1.20 GB/s<br>0 allocs/op<br><span style="color:red">+53.6%</span> |
| pb decode | 1.16 GB/s<br>0 allocs/op | 717.28 MB/s<br>0 allocs/op<br><span style="color:red">+61.7%</span> |


## Value types, round 2

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.87 GB/s<br>0 allocs/op | 341.66 MB/s<br>3 allocs/op<br><span style="color:red">+447.7%</span> | 349.07 MB/s<br>3 allocs/op<br><span style="color:red">+436.1%</span> | 436.32 MB/s<br>3 allocs/op<br><span style="color:red">+328.9%</span> |
| json decode | 528.71 MB/s<br>0 allocs/op | 180.05 MB/s<br>1 allocs/op<br><span style="color:red">+193.6%</span> | 229.81 MB/s<br>1 allocs/op<br><span style="color:red">+130.1%</span> | 407.03 MB/s<br>4 allocs/op<br><span style="color:red">+29.9%</span> |

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 1.86 GB/s<br>0 allocs/op | 1.21 GB/s<br>0 allocs/op<br><span style="color:red">+53.5%</span> |
| pb decode | 1.16 GB/s<br>0 allocs/op | 721.14 MB/s<br>0 allocs/op<br><span style="color:red">+60.6%</span> |


# 2026-05-12， linux, amd64, intel 4.5GHz

## all types, 64kb

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.42 GB/s<br>0 allocs/op | 166.81 MB/s<br>3260 allocs/op<br><span style="color:red">+752.6%</span> | 392.02 MB/s<br>77 allocs/op<br><span style="color:red">+262.8%</span> | 1.15 GB/s<br>40 allocs/op<br><span style="color:red">+23.2%</span> |
| json decode | 502.32 MB/s<br>59 allocs/op | 161.21 MB/s<br>1360 allocs/op<br><span style="color:red">+211.6%</span> | 184.86 MB/s<br>1360 allocs/op<br><span style="color:red">+171.7%</span> | 430.73 MB/s<br>1060 allocs/op<br><span style="color:red">+16.6%</span> |

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 927.50 MB/s<br>0 allocs/op | 1.12 GB/s<br>0 allocs/op<br><span style="color:green">-17.0%</span> |
| pb decode | 700.54 MB/s<br>156 allocs/op | 551.38 MB/s<br>155 allocs/op<br><span style="color:red">+27.1%</span> |

## value types, 260 bytes

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 3.02 GB/s<br>0 allocs/op | 408.92 MB/s<br>3 allocs/op<br><span style="color:red">+638.4%</span> | 384.85 MB/s<br>3 allocs/op<br><span style="color:red">+684.6%</span> | 1.18 GB/s<br>3 allocs/op<br><span style="color:red">+156.5%</span> |
| json decode | 852.70 MB/s<br>0 allocs/op | 268.93 MB/s<br>1 allocs/op<br><span style="color:red">+217.1%</span> | 325.87 MB/s<br>1 allocs/op<br><span style="color:red">+161.7%</span> | 630.11 MB/s<br>3 allocs/op<br><span style="color:red">+35.3%</span> |

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 1.98 GB/s<br>0 allocs/op | 1.70 GB/s<br>0 allocs/op<br><span style="color:red">+16.6%</span> |
| pb decode | 1.99 GB/s<br>0 allocs/op | 1.25 GB/s<br>0 allocs/op<br><span style="color:red">+58.6%</span> |

# 2026-05-12， macos, arm64

## 4 consecutive string fields that need escaping cause poor ToJSON() performance

GOEXPERIMENT=jsonv2 go test -v -run 'Test_CommonException_with_compare' ./...
=== RUN   Test_CommonException_with_compare

=== CommonException Performance Comparison (each benchmark runs ≥ 30 s) ===

json encode:  [ToJSON] 462.96 MB/s, 0 allocs/op | [encoding/json] 803.62 MB/s, 3 allocs/op, 42.4% slower than encoding/json | [encoding/json/v2] 782.12 MB/s, 3 allocs/op, 40.8% slower than encoding/json/v2 | [bytedance/sonic] 1.37 GB/s, 3 allocs/op, 66.2% slower than bytedance/sonic
json decode:  [FromJSON] 1.77 GB/s, 0 allocs/op | [encoding/json] 331.73 MB/s, 4 allocs/op, 435.0% faster than encoding/json | [encoding/json/v2] 455.04 MB/s, 4 allocs/op, 290.0% faster than encoding/json/v2 | [bytedance/sonic] 1.05 GB/s, 7 allocs/op, 69.7% faster than bytedance/sonic
pb encode:    [ToProtobuf] 14.22 GB/s, 0 allocs/op
pb decode:    [FromProtobuf] 12.69 GB/s, 0 allocs/op

---

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 462.96 MB/s<br>0 allocs/op | 803.62 MB/s<br>3 allocs/op<br><span style="color:green">-42.4%</span> | 782.12 MB/s<br>3 allocs/op<br><span style="color:green">-40.8%</span> | 1.37 GB/s<br>3 allocs/op<br><span style="color:green">-66.2%</span> |
| json decode | 1.77 GB/s<br>0 allocs/op | 331.73 MB/s<br>4 allocs/op<br><span style="color:red">+435.0%</span> | 455.04 MB/s<br>4 allocs/op<br><span style="color:red">+290.0%</span> | 1.05 GB/s<br>7 allocs/op<br><span style="color:red">+69.7%</span> |


## Optimized the performance of JSON string escaping

GOEXPERIMENT=jsonv2 go test -v -run 'Test_CommonException_with_compare'
=== RUN   Test_CommonException_with_compare

=== CommonException Performance Comparison (each benchmark runs ≥ 30 s) ===

json encode:  [ToJSON] 999.50 MB/s, 0 allocs/op | [encoding/json] 808.42 MB/s, 3 allocs/op, 23.6% faster than encoding/json | [encoding/json/v2] 796.40 MB/s, 3 allocs/op, 25.5% faster than encoding/json/v2 | [bytedance/sonic] 1.29 GB/s, 3 allocs/op, 22.3% slower than bytedance/sonic
json decode:  [FromJSON] 1.81 GB/s, 0 allocs/op | [encoding/json] 328.21 MB/s, 4 allocs/op, 451.8% faster than encoding/json | [encoding/json/v2] 456.90 MB/s, 4 allocs/op, 296.4% faster than encoding/json/v2 | [bytedance/sonic] 1.04 GB/s, 7 allocs/op, 74.3% faster than bytedance/sonic
pb encode:    [ToProtobuf] 14.17 GB/s, 0 allocs/op
pb decode:    [FromProtobuf] 12.75 GB/s, 0 allocs/op

---

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 999.50 MB/s<br>0 allocs/op | 808.42 MB/s<br>3 allocs/op<br><span style="color:red">+23.6%</span> | 796.40 MB/s<br>3 allocs/op<br><span style="color:red">+25.5%</span> | 1.29 GB/s<br>3 allocs/op<br><span style="color:green">-22.3%</span> |
| json decode | 1.81 GB/s<br>0 allocs/op | 328.21 MB/s<br>4 allocs/op<br><span style="color:red">+451.8%</span> | 456.90 MB/s<br>4 allocs/op<br><span style="color:red">+296.4%</span> | 1.04 GB/s<br>7 allocs/op<br><span style="color:red">+74.3%</span> |

# 2026-05-13

## JSON string serialization, macos, arm64, m2

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.32 GB/s<br>0 allocs/op | 792.26 MB/s<br>3 allocs/op<br><span style="color:red">+66.0%</span> | 604.65 MB/s<br>3 allocs/op<br><span style="color:red">+117.5%</span> | 1.32 GB/s<br>3 allocs/op<br><span style="color:green">-0.3%</span> |
| json decode | 1.79 GB/s<br>0 allocs/op | 329.96 MB/s<br>4 allocs/op<br><span style="color:red">+443.6%</span> | 454.44 MB/s<br>4 allocs/op<br><span style="color:red">+294.7%</span> | 1.07 GB/s<br>7 allocs/op<br><span style="color:red">+68.3%</span> |

## Value types, macos, arm64, m2

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.78 GB/s<br>0 allocs/op | 327.56 MB/s<br>3 allocs/op<br><span style="color:red">+443.0%</span> | 347.53 MB/s<br>3 allocs/op<br><span style="color:red">+411.8%</span> | 426.88 MB/s<br>3 allocs/op<br><span style="color:red">+316.6%</span> |
| json decode | 527.36 MB/s<br>0 allocs/op | 179.10 MB/s<br>1 allocs/op<br><span style="color:red">+194.5%</span> | 224.78 MB/s<br>1 allocs/op<br><span style="color:red">+134.6%</span> | 386.88 MB/s<br>4 allocs/op<br><span style="color:red">+36.3%</span> |

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 1.74 GB/s<br>0 allocs/op | 1.20 GB/s<br>0 allocs/op<br><span style="color:red">+45.9%</span> |
| pb decode | 1.15 GB/s<br>0 allocs/op | 710.93 MB/s<br>0 allocs/op<br><span style="color:red">+61.6%</span> |

# 2026-05-22, golang, macos + arm64

## all types

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.03 GB/s<br>0 allocs/op | 155.65 MB/s<br>3260 allocs/op<br><span style="color:red">+561.7%</span> | 336.72 MB/s<br>77 allocs/op<br><span style="color:red">+205.9%</span> | 368.38 MB/s<br>40 allocs/op<br><span style="color:red">+179.6%</span> |
| json decode | 368.31 MB/s<br>59 allocs/op | 133.80 MB/s<br>1360 allocs/op<br><span style="color:red">+175.3%</span> | 155.80 MB/s<br>1360 allocs/op<br><span style="color:red">+136.4%</span> | 424.64 MB/s<br>779 allocs/op<br><span style="color:green">-13.3%</span> |

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 761.93 MB/s<br>0 allocs/op | 791.00 MB/s<br>0 allocs/op<br><span style="color:green">-3.7%</span> |
| pb decode | 686.41 MB/s<br>156 allocs/op | 511.12 MB/s<br>155 allocs/op<br><span style="color:red">+34.3%</span> |

## Performance optimization for pb decode

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 955.35 MB/s<br>0 allocs/op | 153.65 MB/s<br>3260 allocs/op<br><span style="color:red">+521.8%</span> | 334.03 MB/s<br>77 allocs/op<br><span style="color:red">+186.0%</span> | 381.30 MB/s<br>40 allocs/op<br><span style="color:red">+150.5%</span> |
| json decode | 380.97 MB/s<br>59 allocs/op | 131.82 MB/s<br>1361 allocs/op<br><span style="color:red">+189.0%</span> | 160.11 MB/s<br>1361 allocs/op<br><span style="color:red">+137.9%</span> | 445.22 MB/s<br>779 allocs/op<br><span style="color:green">-14.4%</span> |

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 621.25 MB/s<br>0 allocs/op | 769.42 MB/s<br>0 allocs/op<br><span style="color:green">-19.3%</span> |
| pb decode | 729.48 MB/s<br>156 allocs/op | 497.50 MB/s<br>155 allocs/op<br><span style="color:red">+46.6%</span> |

# 2026-05-22, linux, amd64

## all types

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.67 GB/s<br>0 allocs/op | 162.98 MB/s<br>3260 allocs/op<br><span style="color:red">+925.6%</span> | 378.00 MB/s<br>77 allocs/op<br><span style="color:red">+342.2%</span> | 1.16 GB/s<br>40 allocs/op<br><span style="color:red">+44.1%</span> |
| json decode | 462.46 MB/s<br>59 allocs/op | 153.79 MB/s<br>1354 allocs/op<br><span style="color:red">+200.7%</span> | 178.97 MB/s<br>1354 allocs/op<br><span style="color:red">+158.4%</span> | 421.32 MB/s<br>1060 allocs/op<br><span style="color:red">+9.8%</span> |

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 955.78 MB/s<br>0 allocs/op | 1.11 GB/s<br>0 allocs/op<br><span style="color:green">-14.2%</span> |
| pb decode | 721.25 MB/s<br>156 allocs/op | 527.13 MB/s<br>155 allocs/op<br><span style="color:red">+36.8%</span> |

* Benchmark data from 05-12

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 927.50 MB/s<br>0 allocs/op | 1.12 GB/s<br>0 allocs/op<br><span style="color:green">-17.0%</span> |
| pb decode | 700.54 MB/s<br>156 allocs/op | 551.38 MB/s<br>155 allocs/op<br><span style="color:red">+27.1%</span> |

* Optimized writing in network byte order (looks like a regression)

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 932.24 MB/s<br>0 allocs/op | 1.09 GB/s<br>0 allocs/op<br><span style="color:green">-14.8%</span> |
| pb decode | 727.65 MB/s<br>156 allocs/op | 534.09 MB/s<br>155 allocs/op<br><span style="color:red">+36.2%</span> |


* Optimized the 64-bit network byte order functions (looks like a regression)

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 991.18 MB/s<br>0 allocs/op | 1.12 GB/s<br>0 allocs/op<br><span style="color:green">-11.2%</span> |
| pb decode | 719.39 MB/s<br>156 allocs/op | 519.41 MB/s<br>155 allocs/op<br><span style="color:red">+38.5%</span> |

* Modifying utils.EncodeVarint caused a regression

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 873.63 MB/s<br>0 allocs/op | 1.11 GB/s<br>0 allocs/op<br><span style="color:green">-21.5%</span> |
| pb decode | 731.17 MB/s<br>156 allocs/op | 557.95 MB/s<br>155 allocs/op<br><span style="color:red">+31.0%</span> |



## value types

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 3.06 GB/s<br>0 allocs/op | 420.06 MB/s<br>3 allocs/op<br><span style="color:red">+628.8%</span> | 392.93 MB/s<br>3 allocs/op<br><span style="color:red">+679.1%</span> | 1.21 GB/s<br>3 allocs/op<br><span style="color:red">+153.4%</span> |
| json decode | 869.74 MB/s<br>0 allocs/op | 270.02 MB/s<br>1 allocs/op<br><span style="color:red">+222.1%</span> | 308.67 MB/s<br>1 allocs/op<br><span style="color:red">+181.8%</span> | 623.59 MB/s<br>3 allocs/op<br><span style="color:red">+39.5%</span> |

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 1.99 GB/s<br>0 allocs/op | 1.67 GB/s<br>0 allocs/op<br><span style="color:red">+19.0%</span> |
| pb decode | 1.96 GB/s<br>0 allocs/op | 1.20 GB/s<br>0 allocs/op<br><span style="color:red">+63.2%</span> |

# 2026-05-22, v0.6.0, macos, arm64

## all types

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.04 GB/s<br>0 allocs/op | 157.10 MB/s<br>3260 allocs/op<br><span style="color:red">+562.1%</span> | 341.59 MB/s<br>77 allocs/op<br><span style="color:red">+204.5%</span> | 379.91 MB/s<br>40 allocs/op<br><span style="color:red">+173.8%</span> |
| json decode | 387.10 MB/s<br>59 allocs/op | 136.42 MB/s<br>1359 allocs/op<br><span style="color:red">+183.8%</span> | 163.45 MB/s<br>1359 allocs/op<br><span style="color:red">+136.8%</span> | 448.94 MB/s<br>779 allocs/op<br><span style="color:green">-13.8%</span> |

### Protobuf Performance

| Operation | BaoHuLu VT (baseline) | BaoHuLu |
|:----------|:---------------------:|:-------:|
| pb encode | 776.60 MB/s<br>0 allocs/op | 865.79 MB/s<br>0 allocs/op<br><span style="color:green">-10.3%</span> |
| pb decode | 697.10 MB/s<br>156 allocs/op | 478.19 MB/s<br>155 allocs/op<br><span style="color:red">+45.8%</span> |


# 2026-05-26， linux, amd64, intel 4.5GHz

## all types

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.78 GB/s<br>0 allocs/op | 163.98 MB/s<br>3260 allocs/op<br><span style="color:red">+985.1%</span> | 384.50 MB/s<br>77 allocs/op<br><span style="color:red">+362.8%</span> | 1.11 GB/s<br>40 allocs/op<br><span style="color:red">+60.8%</span> |
| json decode | 558.59 MB/s<br>52 allocs/op | 151.93 MB/s<br>1357 allocs/op<br><span style="color:red">+267.7%</span> | 185.23 MB/s<br>1357 allocs/op<br><span style="color:red">+201.6%</span> | 422.77 MB/s<br>1060 allocs/op<br><span style="color:red">+32.1%</span> |

### Protobuf Performance

| Operation | BaoHuLu |
|:----------|:-------:|
| pb encode | 1.38 GB/s<br>0 allocs/op |
| pb decode | 545.18 MB/s<br>155 allocs/op |

## value types

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 3.12 GB/s<br>0 allocs/op | 407.37 MB/s<br>3 allocs/op<br><span style="color:red">+665.3%</span> | 386.62 MB/s<br>3 allocs/op<br><span style="color:red">+706.4%</span> | 1.17 GB/s<br>3 allocs/op<br><span style="color:red">+165.5%</span> |
| json decode | 976.34 MB/s<br>0 allocs/op | 257.54 MB/s<br>1 allocs/op<br><span style="color:red">+279.1%</span> | 310.60 MB/s<br>1 allocs/op<br><span style="color:red">+214.3%</span> | 634.81 MB/s<br>3 allocs/op<br><span style="color:red">+53.8%</span> |

### Protobuf Performance

| Operation | BaoHuLu |
|:----------|:-------:|
| pb encode | 2.00 GB/s<br>0 allocs/op |
| pb decode | 1.21 GB/s<br>0 allocs/op |

## all types, optimized switch

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.73 GB/s<br>0 allocs/op | 161.43 MB/s<br>3260 allocs/op<br><span style="color:red">+969.3%</span> | 394.21 MB/s<br>77 allocs/op<br><span style="color:red">+337.9%</span> | 1.14 GB/s<br>40 allocs/op<br><span style="color:red">+50.9%</span> |
| json decode | 571.17 MB/s<br>52 allocs/op | 154.05 MB/s<br>1364 allocs/op<br><span style="color:red">+270.8%</span> | 181.04 MB/s<br>1364 allocs/op<br><span style="color:red">+215.5%</span> | 427.95 MB/s<br>1060 allocs/op<br><span style="color:red">+33.5%</span> |

### Protobuf Performance

| Operation | BaoHuLu |
|:----------|:-------:|
| pb encode | 1.33 GB/s<br>0 allocs/op |
| pb decode | 543.46 MB/s<br>155 allocs/op |

## value types, optimized switch

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 3.05 GB/s<br>0 allocs/op | 409.55 MB/s<br>3 allocs/op<br><span style="color:red">+644.4%</span> | 380.92 MB/s<br>3 allocs/op<br><span style="color:red">+700.4%</span> | 1.17 GB/s<br>3 allocs/op<br><span style="color:red">+161.0%</span> |
| json decode | 990.23 MB/s<br>0 allocs/op | 248.66 MB/s<br>1 allocs/op<br><span style="color:red">+298.2%</span> | 290.02 MB/s<br>1 allocs/op<br><span style="color:red">+241.4%</span> | 638.67 MB/s<br>3 allocs/op<br><span style="color:red">+55.0%</span> |

### Protobuf Performance

| Operation | BaoHuLu |
|:----------|:-------:|
| pb encode | 2.01 GB/s<br>0 allocs/op |
| pb decode | 1.24 GB/s<br>0 allocs/op |

# 2026-05-27, macos, arm64, M2

## all types

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.02 GB/s<br>0 allocs/op | 153.32 MB/s<br>3260 allocs/op<br><span style="color:red">+566.4%</span> | 327.08 MB/s<br>77 allocs/op<br><span style="color:red">+212.4%</span> | 353.75 MB/s<br>40 allocs/op<br><span style="color:red">+188.8%</span> |
| json decode | 442.29 MB/s<br>52 allocs/op | 133.59 MB/s<br>1363 allocs/op<br><span style="color:red">+231.1%</span> | 159.43 MB/s<br>1363 allocs/op<br><span style="color:red">+177.4%</span> | 428.36 MB/s<br>779 allocs/op<br><span style="color:red">+3.3%</span> |

### Protobuf Performance

| Operation | BaoHuLu |
|:----------|:-------:|
| pb encode | 884.15 MB/s<br>0 allocs/op |
| pb decode | 571.28 MB/s<br>155 allocs/op |

## value types

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.85 GB/s<br>0 allocs/op | 318.99 MB/s<br>3 allocs/op<br><span style="color:red">+478.8%</span> | 338.31 MB/s<br>3 allocs/op<br><span style="color:red">+445.8%</span> | 418.46 MB/s<br>3 allocs/op<br><span style="color:red">+341.2%</span> |
| json decode | 575.45 MB/s<br>0 allocs/op | 178.93 MB/s<br>1 allocs/op<br><span style="color:red">+221.6%</span> | 217.11 MB/s<br>1 allocs/op<br><span style="color:red">+165.0%</span> | 385.65 MB/s<br>4 allocs/op<br><span style="color:red">+49.2%</span> |

### Protobuf Performance

| Operation | BaoHuLu |
|:----------|:-------:|
| pb encode | 1.51 GB/s<br>0 allocs/op |
| pb decode | 819.87 MB/s<br>0 allocs/op |

# 2026-05-29, linux, amd64, intel 4.5GHz

## all types

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.67 GB/s<br>0 allocs/op<br>13644 times/s | 162.23 MB/s<br>3261 allocs/op<br>1325 times/s<br><span style="color:red">+930.1%</span> | 390.28 MB/s<br>77 allocs/op<br>3186 times/s<br><span style="color:red">+328.2%</span> | 1.17 GB/s<br>40 allocs/op<br>9571 times/s<br><span style="color:red">+42.5%</span> |
| json decode | 528.60 MB/s<br>52 allocs/op<br>4316 times/s | 151.76 MB/s<br>1357 allocs/op<br>1239 times/s<br><span style="color:red">+248.3%</span> | 180.47 MB/s<br>1357 allocs/op<br>1473 times/s<br><span style="color:red">+192.9%</span> | 413.99 MB/s<br>1060 allocs/op<br>3380 times/s<br><span style="color:red">+27.7%</span> |

### Protobuf Performance

| Operation | BaoHuLu |
|:----------|:-------:|
| pb encode | 1.33 GB/s<br>0 allocs/op<br>17760 times/s |
| pb decode | 601.66 MB/s<br>155 allocs/op<br>8008 times/s |

## value types

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 2.97 GB/s<br>0 allocs/op<br>12811964 times/s | 410.60 MB/s<br>3 allocs/op<br>1769839 times/s<br><span style="color:red">+623.9%</span> | 384.06 MB/s<br>3 allocs/op<br>1655431 times/s<br><span style="color:red">+673.9%</span> | 1.17 GB/s<br>3 allocs/op<br>5050167 times/s<br><span style="color:red">+153.7%</span> |
| json decode | 961.32 MB/s<br>0 allocs/op<br>4143613 times/s | 230.17 MB/s<br>1 allocs/op<br>992102 times/s<br><span style="color:red">+317.7%</span> | 274.95 MB/s<br>1 allocs/op<br>1185116 times/s<br><span style="color:red">+249.6%</span> | 609.52 MB/s<br>3 allocs/op<br>2627234 times/s<br><span style="color:red">+57.7%</span> |

### Protobuf Performance

| Operation | BaoHuLu |
|:----------|:-------:|
| pb encode | 1.93 GB/s<br>0 allocs/op<br>32732309 times/s |
| pb decode | 1.42 GB/s<br>0 allocs/op<br>24087522 times/s |

## all types, optimized initial capacity of map and slice

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.72 GB/s<br>0 allocs/op<br>14079 times/s | 162.38 MB/s<br>3260 allocs/op<br>1326 times/s<br><span style="color:red">+962.0%</span> | 392.32 MB/s<br>77 allocs/op<br>3203 times/s<br><span style="color:red">+339.6%</span> | 1.15 GB/s<br>40 allocs/op<br>9416 times/s<br><span style="color:red">+49.5%</span> |
| json decode | 521.40 MB/s<br>52 allocs/op<br>4257 times/s | 155.00 MB/s<br>1357 allocs/op<br>1265 times/s<br><span style="color:red">+236.4%</span> | 184.76 MB/s<br>1357 allocs/op<br>1508 times/s<br><span style="color:red">+182.2%</span> | 416.61 MB/s<br>1060 allocs/op<br>3401 times/s<br><span style="color:red">+25.2%</span> |

### Protobuf Performance

| Operation | BaoHuLu |
|:----------|:-------:|
| pb encode | 1.34 GB/s<br>0 allocs/op<br>17781 times/s |
| pb decode | 777.39 MB/s<br>56 allocs/op<br>10347 times/s |

* before: 601.66 MB/s<br>155 allocs/op<br>8008 times/s
  - 29.21% improvement
  
# 2026-06-17, macos, arm64

## AllTypes

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.01 GB/s<br>0 allocs/op<br>7855 times/s | 148.43 MB/s<br>3878 allocs/op<br>1158 times/s<br><span style="color:red">+578.6%</span> | 328.03 MB/s<br>89 allocs/op<br>2558 times/s<br><span style="color:red">+207.1%</span> | 341.80 MB/s<br>46 allocs/op<br>2665 times/s<br><span style="color:red">+194.7%</span> |
| json decode | 377.59 MB/s<br>376 allocs/op<br>2945 times/s | 129.12 MB/s<br>1968 allocs/op<br>1007 times/s<br><span style="color:red">+192.4%</span> | 154.21 MB/s<br>1968 allocs/op<br>1203 times/s<br><span style="color:red">+144.8%</span> | 425.96 MB/s<br>1106 allocs/op<br>3322 times/s<br><span style="color:green">-11.4%</span> |

### Protobuf Performance

| Operation | BaoHuLu |
|:----------|:-------:|
| pb encode | 830.87 MB/s<br>0 allocs/op<br>10279 times/s |
| pb decode | 548.86 MB/s<br>77 allocs/op<br>6790 times/s |

## ValueTypes

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.86 GB/s<br>0 allocs/op<br>8006982 times/s | 338.02 MB/s<br>3 allocs/op<br>1457002 times/s<br><span style="color:red">+449.6%</span> | 334.05 MB/s<br>3 allocs/op<br>1439852 times/s<br><span style="color:red">+456.1%</span> | 415.43 MB/s<br>3 allocs/op<br>1790625 times/s<br><span style="color:red">+347.2%</span> |
| json decode | 566.39 MB/s<br>0 allocs/op<br>2441347 times/s | 181.00 MB/s<br>1 allocs/op<br>780155 times/s<br><span style="color:red">+212.9%</span> | 219.29 MB/s<br>1 allocs/op<br>945234 times/s<br><span style="color:red">+158.3%</span> | 390.84 MB/s<br>4 allocs/op<br>1684648 times/s<br><span style="color:red">+44.9%</span> |

### Protobuf Performance

| Operation | BaoHuLu |
|:----------|:-------:|
| pb encode | 1.50 GB/s<br>0 allocs/op<br>25400815 times/s |
| pb decode | 817.56 MB/s<br>0 allocs/op<br>13856948 times/s |

# 2026-06-18, macos, arm64

## AllTypes

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 966.77 MB/s<br>0 allocs/op<br>7539 times/s | 146.13 MB/s<br>3878 allocs/op<br>1140 times/s<br><span style="color:red">+561.6%</span> | 315.47 MB/s<br>89 allocs/op<br>2460 times/s<br><span style="color:red">+206.5%</span> | 341.88 MB/s<br>46 allocs/op<br>2666 times/s<br><span style="color:red">+182.8%</span> |
| json decode | 409.16 MB/s<br>62 allocs/op<br>3191 times/s | 126.13 MB/s<br>1961 allocs/op<br>984 times/s<br><span style="color:red">+224.4%</span> | 153.20 MB/s<br>1961 allocs/op<br>1195 times/s<br><span style="color:red">+167.1%</span> | 425.72 MB/s<br>1106 allocs/op<br>3320 times/s<br><span style="color:green">-3.9%</span> |

### Protobuf Performance

| Operation | BaoHuLu |
|:----------|:-------:|
| pb encode | 826.31 MB/s<br>0 allocs/op<br>10222 times/s |
| pb decode | 596.86 MB/s<br>66 allocs/op<br>7384 times/s |

## ValueTypes

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.89 GB/s<br>0 allocs/op<br>8153138 times/s | 343.52 MB/s<br>3 allocs/op<br>1480698 times/s<br><span style="color:red">+450.6%</span> | 334.28 MB/s<br>3 allocs/op<br>1440883 times/s<br><span style="color:red">+465.8%</span> | 426.95 MB/s<br>3 allocs/op<br>1840285 times/s<br><span style="color:red">+343.0%</span> |
| json decode | 577.07 MB/s<br>0 allocs/op<br>2487367 times/s | 173.87 MB/s<br>1 allocs/op<br>749444 times/s<br><span style="color:red">+231.9%</span> | 211.08 MB/s<br>1 allocs/op<br>909835 times/s<br><span style="color:red">+173.4%</span> | 382.86 MB/s<br>4 allocs/op<br>1650278 times/s<br><span style="color:red">+50.7%</span> |

### Protobuf Performance

| Operation | BaoHuLu |
|:----------|:-------:|
| pb encode | 1.52 GB/s<br>0 allocs/op<br>25728175 times/s |
| pb decode | 788.86 MB/s<br>0 allocs/op<br>13370589 times/s |

# 2026-06-18, linux, amd64

## AllTypes

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 1.68 GB/s<br>0 allocs/op<br>13068 times/s | 159.83 MB/s<br>3878 allocs/op<br>1246 times/s<br><span style="color:red">+948.4%</span> | 378.38 MB/s<br>89 allocs/op<br>2951 times/s<br><span style="color:red">+342.9%</span> | 1.06 GB/s<br>46 allocs/op<br>8231 times/s<br><span style="color:red">+58.7%</span> |
| json decode | 466.12 MB/s<br>62 allocs/op<br>3635 times/s | 144.73 MB/s<br>1974 allocs/op<br>1129 times/s<br><span style="color:red">+222.1%</span> | 169.63 MB/s<br>1974 allocs/op<br>1323 times/s<br><span style="color:red">+174.8%</span> | 386.88 MB/s<br>1429 allocs/op<br>3017 times/s<br><span style="color:red">+20.5%</span> |

### Protobuf Performance

| Operation | BaoHuLu |
|:----------|:-------:|
| pb encode | 1.24 GB/s<br>0 allocs/op<br>15368 times/s |
| pb decode | 606.00 MB/s<br>66 allocs/op<br>7497 times/s |

## ValueTypes

### JSON Performance

| Operation | BaoHuLu | encoding/json | encoding/json/v2 | bytedance/sonic |
|:----------|:-------:|:-------------:|:----------------:|:---------------:|
| json encode | 3.05 GB/s<br>0 allocs/op<br>13157380 times/s | 408.61 MB/s<br>3 allocs/op<br>1761243 times/s<br><span style="color:red">+647.1%</span> | 378.19 MB/s<br>3 allocs/op<br>1630148 times/s<br><span style="color:red">+707.1%</span> | 1.18 GB/s<br>3 allocs/op<br>5096373 times/s<br><span style="color:red">+158.2%</span> |
| json decode | 964.24 MB/s<br>0 allocs/op<br>4156190 times/s | 244.31 MB/s<br>1 allocs/op<br>1053077 times/s<br><span style="color:red">+294.7%</span> | 284.24 MB/s<br>1 allocs/op<br>1225168 times/s<br><span style="color:red">+239.2%</span> | 630.14 MB/s<br>3 allocs/op<br>2716123 times/s<br><span style="color:red">+53.0%</span> |

### Protobuf Performance

| Operation | BaoHuLu |
|:----------|:-------:|
| pb encode | 1.95 GB/s<br>0 allocs/op<br>33098481 times/s |
| pb decode | 1.38 GB/s<br>0 allocs/op<br>23325147 times/s |


