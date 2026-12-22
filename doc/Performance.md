English | [中文](./Performance_cn.md)


#### Macos + arm64, M2, golang
* 16 KB JSON
  - goos: darwin
  - goarch: arm64
  - cpu: Apple M2
  - go version go1.26.1
  - Serialized JSON length is 16763 bytes, covering all 19 protobuf data types and all allowed map key types (except bool keys)

| Benchmark | BaoHuLu | encoding/json | bytedance/sonic |
| ---- | ---- | ---- | ---- |
| json encode | 265.08 MB/s<br/>0 allocs/op | 71.41 MB/s(BaoHuLu 3.71x faster)<br/>2245 allocs/op | 72.17 MB/s(BaoHuLu 3.67x faster)<br/>2245 allocs/op |
| json decode | 213.58 MB/s<br/>0 allocs/op | 46.41 MB/s(BaoHuLu 4.60x faster)<br/>1562 allocs/op | 44.61 MB/s(BaoHuLu 4.79x faster)<br/>1562 allocs/op |

| Benchmark | BaoHuLu | google protobuf | github.com/planetscale/vtprotobuf |
| ---- | ---- | ---- | ---- |
| protobuf encode | 665.17 MB/s<br/>0 allocs/op | 157.25 MB/s(BaoHuLu 4.23x faster)<br/>4445 allocs/op | 654.29 MB/s(BaoHuLu 1.66% faster)<br/>1 allocs/op |
| protobuf decode | 383.77 MB/s<br/>0 allocs/op | 108.34 MB/s(BaoHuLu 3.54x faster)<br/>2649 allocs/op | 428.57 MB/s(BaoHuLu 10.45% slower)<br/>326 allocs/op |

* 232-byte JSON, value types only, no reference types

| Benchmark | BaoHuLu | encoding/json | bytedance/sonic |
| ---- | ---- | ---- | ---- |
| json encode | 1908.69 MB/s<br/>0 allocs/op | 513.88 MB/s(BaoHuLu 3.71x faster)<br/>2 allocs/op | 515.77 MB/s(BaoHuLu 3.70x faster)<br/>2 allocs/op |
| json decode | 561.07 MB/s<br/>0 allocs/op | 99.13 MB/s(BaoHuLu 5.66x faster)<br/>2 allocs/op | 103.88 MB/s(BaoHuLu 5.40x faster)<br/>2 allocs/op |

| Benchmark | BaoHuLu | google protobuf | github.com/planetscale/vtprotobuf |
| ---- | ---- | ---- | ---- |
| protobuf encode | 1505.78 MB/s<br/>0 allocs/op | 364.38 MB/s(BaoHuLu 4.13x faster)<br/>1 allocs/op | 1815.16 MB/s(BaoHuLu 17.04% slower)<br/>1 allocs/op<br/>MarshalToVT:<br/>2575.42 MB/s(BaoHuLu 41.53% slower)<br/> 0 allocs/op |
| protobuf decode | 837.66 MB/s<br/>0 allocs/op | 507.02 MB/s(BaoHuLu 65.2% faster)<br/>0 allocs/op | 1305.27 MB/s(BaoHuLu 35.82% slower)<br/>0 allocs/op |

#### Macos + arm64, M2, csharp

* DotNet SDK 10.0.101, 16 KB JSON

```
BenchmarkDotNet v0.14.0, macOS 26.4.1 (25E253) [Darwin 25.4.0]
Apple M2, 1 CPU, 8 logical and 8 physical cores
.NET SDK 10.0.101
  [Host]     : .NET 10.0.1 (10.0.125.57005), Arm64 RyuJIT AdvSIMD
  DefaultJob : .NET 10.0.1 (10.0.125.57005), Arm64 RyuJIT AdvSIMD
```

| Benchmark | BaoHuLu | System.Text.Json.Serialize/Deserialize |
| ---- | ---- | ---- |
| json encode | 635.5 MB/s<br/>392 B Allocated | 607.8 MB/s(BaoHuLu 4.56% faster)<br/>50288 B Allocated |
| json decode | 339.8 MB/s<br/>33.02 KB Allocated | 270.8 MB/s(BaoHuLu 25.48% faster)<br/>163.64 KB Allocated |

| Benchmark | BaoHuLu | Grpc.Tools |
| ---- | ---- | ---- |
| protobuf encode | 1025.0 MB/s<br/> 0 Allocated | 756.7 MB/s(BaoHuLu 35.46% faster)<br/> 25504 B Allocated |
| protobuf decode | 997.1 MB/s<br/> 33.02 KB Allocated | 424.3 MB/s(BaoHuLu 35.0% faster)<br/> 203.92 KB Allocated |

* 232-byte JSON, value types only, no reference types

| Benchmark | BaoHuLu | System.Text.Json.Serialize/Deserialize |
| ---- | ---- | ---- |
| json encode | 795.1 MB/s<br/>0 B Allocated | 707.2 MB/s(BaoHuLu 12.43% faster)<br/>0 B Allocated |
| json decode | 474.5 MB/s<br/>0 B Allocated | 472.7 MB/s(BaoHuLu 0.38% faster)<br/>96 B Allocated |

| Benchmark | BaoHuLu | Grpc.Tools |
| ---- | ---- | ---- |
| protobuf encode | 845.0 MB/s<br/> 0 Allocated | 788.2 MB/s(BaoHuLu 7.2% faster)<br/> 152 B Allocated |
| protobuf decode | 885.9 MB/s<br/> 0 B Allocated | 618.1 MB/s(BaoHuLu 43.33% faster)<br/> 272 B Allocated |

### Linux + amd64, `Intel(R) Core(TM) Ultra 7 265KF(4.5GHz)`, golang 1.26.2

* 16 KB JSON
  - goos: linux
  - goarch: amd64
  - cpu: Intel(R) Core(TM) Ultra 7 265KF
  - go version 1.26.2
  - Serialized JSON length is 16763 bytes, covering all 19 protobuf data types and all allowed map key types (except bool keys)

| Benchmark | BaoHuLu | encoding/json | bytedance/sonic |
| ---- | ---- | ---- | ---- |
| json encode | 781.89 MB/s<br/>0 allocs/op | 100.07 MB/s(BaoHuLu 7.81x faster)<br/>2245 allocs/op | 783.09 MB/s(BaoHuLu 0.15% slower)<br/>14 allocs/op |
| json decode | 521.01 MB/s<br/>0 allocs/op | 75.95 MB/s(BaoHuLu 6.86x faster)<br/>1562 allocs/op | 273.18 MB/s(BaoHuLu 1.91x faster)<br/>241 allocs/op |

| Benchmark | BaoHuLu | google protobuf | github.com/planetscale/vtprotobuf | planetscale/vtprotobuf(MarshalToVT, memory reuse) |
| ---- | ---- | ---- | ---- | ---- |
| protobuf encode | 1327.84 MB/s<br/>0 allocs/op | 157.16 MB/s(BaoHuLu 8.45x faster)<br/>4445 allocs/op | 618.84 MB/s(BaoHuLu 2.15x faster)<br/>1 allocs/op | 868.54 MB/s(BaoHuLu 52.88% faster)<br/>0 allocs/op |
| protobuf decode | 1022.86 MB/s<br/>0 allocs/op | 116.40 MB/s(BaoHuLu 8.79x faster)<br/>2649 allocs/op | 385.58 MB/s(BaoHuLu 2.65x faster)<br/>326 allocs/op | - |

* 232-byte JSON, value types only, no reference types

| Benchmark | BaoHuLu | encoding/json | bytedance/sonic |
| ---- | ---- | ---- | ---- |
| json encode | 3280.19 MB/s<br/>0 allocs/op | 594.83 MB/s(BaoHuLu 5.51x faster)<br/>2 allocs/op | 1255.40 MB/s(BaoHuLu 2.61x faster)<br/>3 allocs/op |
| json decode | 860.12 MB/s<br/>0 allocs/op | 139.99 MB/s(BaoHuLu 6.14x faster)<br/>4 allocs/op | 684.78 MB/s(BaoHuLu 1.26x faster)<br/>2 allocs/op |

| Benchmark | BaoHuLu | google protobuf | github.com/planetscale/vtprotobuf | planetscale/vtprotobuf(MarshalToVT, memory reuse) |
| ---- | ---- | ---- | ---- | ---- |
| protobuf encode | 2396.52 MB/s<br/>0 allocs/op | 425.91 MB/s(BaoHuLu 5.63x faster)<br/>1 allocs/op | 1335.21 MB/s(BaoHuLu 79.49% faster)<br/>1 allocs/op | 3296.11 MB/s(BaoHuLu 27.29% slower)<br/>0 allocs/op |
| protobuf decode | 1490.63 MB/s<br/>0 allocs/op | 705.34 MB/s(BaoHuLu 2.11x faster)<br/>0 allocs/op | 2610.65 MB/s(BaoHuLu 42.90% slower)<br/>0 allocs/op | - |

### Linux + amd64, `Intel(R) Core(TM) Ultra 7 265KF(4.5GHz)`, DotNet 10.0.102

* 16 KB JSON

| Benchmark | BaoHuLu | System.Text.Json.Serialize/Deserialize |
| ---- | ---- | ---- |
| json encode | 987.2 MB/s<br/>392 B Allocated | 905.1 MB/s(BaoHuLu 9.07% faster)<br/>50256 B Allocated |
| json decode | 655.5 MB/s<br/>33.02 KB Allocated | 441.9 MB/s(BaoHuLu 48.34% faster)<br/>163.63 KB Allocated |

| Benchmark | BaoHuLu | Grpc.Tools |
| ---- | ---- | ---- |
| protobuf encode | 2293.5 MB/s<br/> 0 Allocated | 1458.0 MB/s(BaoHuLu 57.30% faster)<br/> 25504 B Allocated |
| protobuf decode | 1771.3 MB/s<br/> 33.02 KB Allocated | 686.4 MB/s(BaoHuLu 2.58x faster)<br/> 203.77 KB Allocated |

* 232-byte JSON, value types only, no reference types

| Benchmark | BaoHuLu | System.Text.Json.Serialize/Deserialize |
| ---- | ---- | ---- |
| json encode | 1305.2 MB/s<br/>0 B Allocated | 1030.0 MB/s(BaoHuLu 26.72% faster)<br/>584 B Allocated |
| json decode | 912.9 MB/s<br/>0 B Allocated | 770.2 MB/s(BaoHuLu 18.53% faster)<br/>96 B Allocated |

| Benchmark | BaoHuLu | Grpc.Tools |
| ---- | ---- | ---- |
| protobuf encode | 2315.5 MB/s<br/> 0 Allocated | 1761.4 MB/s(BaoHuLu 31.46% faster)<br/> 152 B Allocated |
| protobuf decode | 2365.7 MB/s<br/> 0 B Allocated | 976.8 MB/s(BaoHuLu 2.42x faster)<br/> 272 B Allocated |

