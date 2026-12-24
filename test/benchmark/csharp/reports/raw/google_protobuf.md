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
| AllTypes_JSONEncode            | 465,835.69 ns |  4,535.659 ns |  6,358.361 ns | 464,880.13 ns |  58.5938 |       - |       - |  503560 B |
| ValueTypes_JSONEncode          |     871.39 ns |     27.730 ns |     39.769 ns |     855.60 ns |   0.0686 |       - |       - |     584 B |
| AllTypes_JSONDecode            | 951,488.28 ns | 39,140.584 ns | 54,869.637 ns | 923,767.00 ns | 265.6250 | 93.7500 |       - | 2576868 B |
| ValueTypes_JSONDecode          |   1,391.38 ns |     16.700 ns |     24.479 ns |   1,382.99 ns |   0.7587 |  0.0055 |       - |    6360 B |
| AllTypes_ProtobufEncode        | 126,500.88 ns |  1,035.586 ns |  1,382.478 ns | 126,621.38 ns |        - |       - |       - |    2288 B |
| ValueTypes_ProtobufEncode      |      17.85 ns |      0.179 ns |      0.232 ns |      17.90 ns |        - |       - |       - |         - |
| AllTypes_ProtobufDecode        | 187,146.53 ns |  7,050.292 ns | 10,111.318 ns | 180,551.11 ns |  78.1250 | 28.1250 |       - |  810288 B |
| ValueTypes_ProtobufDecode      |      37.35 ns |      0.644 ns |      0.838 ns |      36.99 ns |   0.0124 |       - |       - |     104 B |
| AllTypes_ProtobufEncodeToArray | 128,061.88 ns |  1,750.273 ns |  2,510.189 ns | 127,292.84 ns |   9.5000 |       - |       - |   83096 B |
| AllTypes_JSONEncodeToString    | 448,281.59 ns | 23,612.894 ns | 33,101.983 ns | 425,107.12 ns | 135.1351 | 89.5270 | 89.5270 | 1108988 B |
