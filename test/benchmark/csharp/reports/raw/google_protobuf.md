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
| AllTypes_JSONEncode            | 498,424.49 ns | 19,790.506 ns | 27,743.528 ns | 513,999.39 ns |  58.8235 |       - |       - |  503560 B |
| ValueTypes_JSONEncode          |     854.14 ns |      7.726 ns |     11.081 ns |     851.44 ns |   0.0686 |       - |       - |     584 B |
| AllTypes_JSONDecode            | 941,268.68 ns | 14,794.022 ns | 22,142.997 ns | 933,548.18 ns | 262.5000 | 87.5000 |       - | 2576870 B |
| ValueTypes_JSONDecode          |   1,381.35 ns |     18.652 ns |     26.750 ns |   1,374.82 ns |   0.7559 |  0.0054 |       - |    6360 B |
| AllTypes_ProtobufEncode        | 124,209.63 ns |  3,161.583 ns |  4,110.952 ns | 124,036.42 ns |        - |       - |       - |    2288 B |
| ValueTypes_ProtobufEncode      |      17.86 ns |      0.225 ns |      0.315 ns |      17.82 ns |        - |       - |       - |         - |
| AllTypes_ProtobufDecode        | 182,786.26 ns |  1,588.344 ns |  2,226.637 ns | 182,056.17 ns |  81.1782 | 33.7644 |       - |  810288 B |
| ValueTypes_ProtobufDecode      |      38.35 ns |      1.084 ns |      1.622 ns |      38.02 ns |   0.0124 |       - |       - |     104 B |
| AllTypes_ProtobufEncodeToArray | 130,481.25 ns |  2,783.188 ns |  3,901.641 ns | 129,883.29 ns |   9.7336 |       - |       - |   83096 B |
| AllTypes_JSONEncodeToString    | 475,060.22 ns |  5,940.463 ns |  7,930.349 ns | 474,645.60 ns | 134.4697 | 89.0152 | 89.0152 | 1108988 B |
