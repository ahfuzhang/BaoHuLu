```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean          | Error        | StdDev        | Median        | Gen0     | Gen1     | Gen2    | Allocated |
|------------------------------- |--------------:|-------------:|--------------:|--------------:|---------:|---------:|--------:|----------:|
| AllTypes_JSONEncode            | 476,599.75 ns | 3,802.034 ns |  5,690.706 ns | 476,977.83 ns |  58.8235 |        - |       - |  503560 B |
| ValueTypes_JSONEncode          |     797.73 ns |     8.090 ns |     11.602 ns |     792.63 ns |   0.0683 |        - |       - |     584 B |
| AllTypes_JSONDecode            | 863,662.88 ns | 3,687.895 ns |  5,519.868 ns | 864,652.41 ns | 250.0000 | 109.3750 |       - | 2576868 B |
| ValueTypes_JSONDecode          |   1,327.97 ns |     5.476 ns |      8.197 ns |   1,328.96 ns |   0.7558 |   0.0053 |       - |    6360 B |
| AllTypes_ProtobufEncode        | 114,677.85 ns |   771.853 ns |  1,155.273 ns | 114,542.46 ns |        - |        - |       - |    2288 B |
| ValueTypes_ProtobufEncode      |      16.40 ns |     0.249 ns |      0.350 ns |      16.46 ns |        - |        - |       - |         - |
| AllTypes_ProtobufDecode        | 170,915.34 ns | 6,029.221 ns |  8,646.929 ns | 166,207.26 ns |  79.5455 |  28.4091 |       - |  810288 B |
| ValueTypes_ProtobufDecode      |      37.15 ns |     0.236 ns |      0.353 ns |      37.30 ns |   0.0123 |        - |       - |     104 B |
| AllTypes_ProtobufEncodeToArray | 115,266.45 ns |   647.514 ns |    969.168 ns | 115,541.09 ns |   9.7222 |        - |       - |   83096 B |
| AllTypes_JSONEncodeToString    | 439,211.23 ns | 6,944.146 ns | 10,393.672 ns | 435,850.08 ns | 135.4167 |  90.2778 | 90.2778 | 1108989 B |
