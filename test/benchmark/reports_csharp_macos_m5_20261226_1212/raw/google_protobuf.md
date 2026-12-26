```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean          | Error         | StdDev        | Median        | Gen0     | Gen1    | Gen2    | Allocated |
|------------------------------- |--------------:|--------------:|--------------:|--------------:|---------:|--------:|--------:|----------:|
| AllTypes_JSONEncode            | 494,631.58 ns | 17,108.419 ns | 23,983.616 ns | 509,697.92 ns |  58.8235 |       - |       - |  503560 B |
| ValueTypes_JSONEncode          |     854.67 ns |      4.811 ns |      6.585 ns |     851.56 ns |   0.0676 |       - |       - |     584 B |
| AllTypes_JSONDecode            | 898,209.84 ns |  3,618.054 ns |  5,188.905 ns | 897,202.77 ns | 267.3611 | 97.2222 |       - | 2576869 B |
| ValueTypes_JSONDecode          |   1,367.70 ns |      7.442 ns |     10.432 ns |   1,371.83 ns |   0.7590 |  0.0055 |       - |    6360 B |
| AllTypes_ProtobufEncode        | 124,062.98 ns |  1,245.243 ns |  1,662.363 ns | 123,127.67 ns |        - |       - |       - |    2288 B |
| ValueTypes_ProtobufEncode      |      17.15 ns |      0.558 ns |      0.782 ns |      17.53 ns |        - |       - |       - |         - |
| AllTypes_ProtobufDecode        | 177,229.38 ns |    650.674 ns |    933.177 ns | 176,935.38 ns |  78.1250 | 28.1250 |       - |  810288 B |
| ValueTypes_ProtobufDecode      |      36.76 ns |      0.461 ns |      0.646 ns |      36.48 ns |   0.0123 |       - |       - |     104 B |
| AllTypes_ProtobufEncodeToArray | 126,939.29 ns |  2,510.323 ns |  3,519.122 ns | 127,934.31 ns |   9.6545 |       - |       - |   83096 B |
| AllTypes_JSONEncodeToString    | 423,039.66 ns |  8,452.361 ns | 11,569.688 ns | 417,508.93 ns | 136.5132 | 90.4605 | 90.4605 | 1108989 B |
