```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean          | Error         | StdDev        | Median        | Gen0     | Gen1    | Gen2    | Allocated |
|------------------------------- |--------------:|--------------:|--------------:|--------------:|---------:|--------:|--------:|----------:|
| AllTypes_JSONEncode            | 441,041.49 ns |  5,420.727 ns |  8,113.489 ns | 438,898.88 ns |  59.1216 |       - |       - |  503560 B |
| ValueTypes_JSONEncode          |     778.67 ns |      1.509 ns |      2.165 ns |     779.14 ns |   0.0696 |       - |       - |     584 B |
| AllTypes_JSONDecode            | 859,649.67 ns | 12,459.893 ns | 17,869.608 ns | 855,675.61 ns | 262.5000 | 87.5000 |       - | 2576870 B |
| ValueTypes_JSONDecode          |   1,296.98 ns |      5.287 ns |      7.914 ns |   1,296.92 ns |   0.7595 |  0.0052 |       - |    6360 B |
| AllTypes_ProtobufEncode        | 115,751.16 ns |  1,609.099 ns |  2,408.424 ns | 114,277.38 ns |        - |       - |       - |    2288 B |
| ValueTypes_ProtobufEncode      |      15.58 ns |      0.289 ns |      0.424 ns |      15.80 ns |        - |       - |       - |         - |
| AllTypes_ProtobufDecode        | 172,666.70 ns |  4,953.343 ns |  7,103.937 ns | 169,520.88 ns |  79.5455 | 28.4091 |       - |  810288 B |
| ValueTypes_ProtobufDecode      |      36.59 ns |      0.315 ns |      0.471 ns |      36.68 ns |   0.0124 |       - |       - |     104 B |
| AllTypes_ProtobufEncodeToArray | 120,805.37 ns |  2,679.668 ns |  4,010.802 ns | 118,292.85 ns |   9.7948 |       - |       - |   83096 B |
| AllTypes_JSONEncodeToString    | 430,222.46 ns | 15,306.193 ns | 22,435.621 ns | 420,747.11 ns | 135.1351 | 89.5270 | 89.5270 | 1108988 B |
