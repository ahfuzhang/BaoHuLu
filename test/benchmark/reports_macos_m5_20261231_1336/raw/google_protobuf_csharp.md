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
| AllTypes_JSONEncode            | 562,403.68 ns | 51,985.883 ns | 74,556.606 ns | 518,509.16 ns |  58.4677 |       - |       - |  503560 B |
| ValueTypes_JSONEncode          |     862.09 ns |     16.776 ns |     23.518 ns |     857.40 ns |   0.0696 |       - |       - |     584 B |
| AllTypes_JSONDecode            | 960,233.67 ns | 42,075.737 ns | 61,674.074 ns | 947,460.28 ns | 250.0000 | 93.7500 |       - | 2576868 B |
| ValueTypes_JSONDecode          |   1,354.86 ns |      5.086 ns |      6.789 ns |   1,355.92 ns |   0.7561 |  0.0054 |       - |    6360 B |
| AllTypes_ProtobufEncode        | 126,114.28 ns |  1,763.361 ns |  2,471.986 ns | 125,709.01 ns |        - |       - |       - |    2288 B |
| ValueTypes_ProtobufEncode      |      17.39 ns |      0.792 ns |      1.161 ns |      17.30 ns |        - |       - |       - |         - |
| AllTypes_ProtobufDecode        | 179,506.80 ns |  2,242.326 ns |  3,215.878 ns | 178,643.28 ns |  84.3750 | 28.1250 |       - |  810288 B |
| ValueTypes_ProtobufDecode      |      37.41 ns |      0.189 ns |      0.265 ns |      37.37 ns |   0.0124 |       - |       - |     104 B |
| AllTypes_ProtobufEncodeToArray | 127,890.28 ns |  3,789.494 ns |  5,671.937 ns | 126,081.72 ns |   9.6899 |       - |       - |   83096 B |
| AllTypes_JSONEncodeToString    | 439,801.51 ns | 16,593.093 ns | 22,712.815 ns | 423,015.81 ns | 136.5132 | 90.4605 | 90.4605 | 1108989 B |
