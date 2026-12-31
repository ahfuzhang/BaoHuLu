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
| AllTypes_JSONEncode            | 448,803.57 ns | 12,679.473 ns | 18,978.039 ns | 443,033.48 ns |  58.8235 |       - |       - |  503560 B |
| ValueTypes_JSONEncode          |     776.15 ns |      4.610 ns |      6.462 ns |     778.19 ns |   0.0677 |       - |       - |     584 B |
| AllTypes_JSONDecode            | 880,539.18 ns | 30,682.186 ns | 43,012.143 ns | 856,303.87 ns | 262.5000 | 87.5000 |       - | 2576870 B |
| ValueTypes_JSONDecode          |   1,297.42 ns |      7.538 ns |     10.568 ns |   1,297.06 ns |   0.7602 |  0.0052 |       - |    6360 B |
| AllTypes_ProtobufEncode        | 115,820.06 ns |    525.678 ns |    770.533 ns | 116,222.40 ns |        - |       - |       - |    2288 B |
| ValueTypes_ProtobufEncode      |      16.12 ns |      0.189 ns |      0.276 ns |      16.03 ns |        - |       - |       - |         - |
| AllTypes_ProtobufDecode        | 170,417.44 ns |  6,340.167 ns |  9,489.665 ns | 167,415.34 ns |  81.9892 | 28.2258 |       - |  810288 B |
| ValueTypes_ProtobufDecode      |      36.42 ns |      0.519 ns |      0.761 ns |      36.49 ns |   0.0124 |       - |       - |     104 B |
| AllTypes_ProtobufEncodeToArray | 116,904.69 ns |    749.695 ns |  1,122.109 ns | 116,978.40 ns |   9.7948 |       - |       - |   83096 B |
| AllTypes_JSONEncodeToString    | 424,529.85 ns |  6,194.602 ns |  8,884.113 ns | 418,829.50 ns | 135.1351 | 89.5270 | 89.5270 | 1108988 B |
