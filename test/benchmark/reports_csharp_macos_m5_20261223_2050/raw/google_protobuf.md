```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean          | Error         | StdDev        | Gen0     | Gen1    | Gen2    | Allocated |
|------------------------------- |--------------:|--------------:|--------------:|---------:|--------:|--------:|----------:|
| AllTypes_JSONEncode            | 503,616.13 ns | 21,107.074 ns | 28,177.339 ns |  58.3333 |       - |       - |  503560 B |
| ValueTypes_JSONEncode          |     851.78 ns |      6.417 ns |      8.996 ns |   0.0675 |       - |       - |     584 B |
| AllTypes_JSONDecode            | 924,225.69 ns | 26,648.561 ns | 39,886.314 ns | 265.6250 | 93.7500 |       - | 2576868 B |
| ValueTypes_JSONDecode          |   1,411.11 ns |     32.341 ns |     45.337 ns |   0.7548 |  0.0056 |       - |    6360 B |
| AllTypes_ProtobufEncode        | 130,563.45 ns |  7,739.590 ns | 11,344.591 ns |        - |       - |       - |    2288 B |
| ValueTypes_ProtobufEncode      |      18.38 ns |      1.400 ns |      2.008 ns |        - |       - |       - |         - |
| AllTypes_ProtobufDecode        | 182,159.40 ns |  2,447.760 ns |  3,350.522 ns |  80.9659 | 29.8295 |       - |  810288 B |
| ValueTypes_ProtobufDecode      |      38.93 ns |      1.485 ns |      2.129 ns |   0.0123 |       - |       - |     104 B |
| AllTypes_ProtobufEncodeToArray | 131,176.34 ns |  3,597.537 ns |  4,924.349 ns |   9.5766 |       - |       - |   83096 B |
| AllTypes_JSONEncodeToString    | 482,726.59 ns | 10,774.591 ns | 15,104.473 ns | 135.4167 | 89.5833 | 89.5833 | 1108988 B |
