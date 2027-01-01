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
| AllTypes_JSONEncode            | 452,487.45 ns | 11,349.175 ns | 16,986.912 ns | 455,747.66 ns |  58.8235 |       - |       - |  503560 B |
| ValueTypes_JSONEncode          |     785.59 ns |      4.604 ns |      6.891 ns |     783.66 ns |   0.0695 |       - |       - |     584 B |
| AllTypes_JSONDecode            | 855,456.82 ns |  1,450.880 ns |  2,080.809 ns | 855,465.11 ns | 262.5000 | 87.5000 |       - | 2576870 B |
| ValueTypes_JSONDecode          |   1,312.75 ns |      8.992 ns |     13.458 ns |   1,315.53 ns |   0.7571 |  0.0052 |       - |    6360 B |
| AllTypes_ProtobufEncode        | 114,287.36 ns |  1,327.459 ns |  1,903.803 ns | 113,780.26 ns |        - |       - |       - |    2288 B |
| ValueTypes_ProtobufEncode      |      16.23 ns |      0.084 ns |      0.126 ns |      16.25 ns |        - |       - |       - |         - |
| AllTypes_ProtobufDecode        | 164,756.96 ns |    710.363 ns |  1,018.781 ns | 164,639.56 ns |  79.5455 | 25.5682 |       - |  810288 B |
| ValueTypes_ProtobufDecode      |      36.39 ns |      0.206 ns |      0.295 ns |      36.37 ns |   0.0124 |       - |       - |     104 B |
| AllTypes_ProtobufEncodeToArray | 116,837.32 ns |    557.385 ns |    781.376 ns | 116,862.95 ns |   9.7948 |       - |       - |   83096 B |
| AllTypes_JSONEncodeToString    | 448,504.41 ns | 13,977.660 ns | 20,921.105 ns | 462,218.60 ns | 136.0294 | 90.0735 | 90.0735 | 1108989 B |
