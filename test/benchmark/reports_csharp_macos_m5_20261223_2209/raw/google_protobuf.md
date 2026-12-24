```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean          | Error         | StdDev        | Median        | Gen0     | Gen1     | Gen2    | Allocated |
|------------------------------- |--------------:|--------------:|--------------:|--------------:|---------:|---------:|--------:|----------:|
| AllTypes_JSONEncode            | 472,861.10 ns | 16,369.195 ns | 22,406.341 ns | 458,955.95 ns |  58.4677 |        - |       - |  503560 B |
| ValueTypes_JSONEncode          |     874.17 ns |     10.922 ns |     15.664 ns |     874.12 ns |   0.0684 |        - |       - |     584 B |
| AllTypes_JSONDecode            | 913,219.78 ns |  6,967.937 ns |  9,768.075 ns | 909,729.17 ns | 263.8889 | 100.6944 |       - | 2576868 B |
| ValueTypes_JSONDecode          |   1,548.26 ns |    183.615 ns |    257.403 ns |   1,363.91 ns |   0.7559 |   0.0054 |       - |    6360 B |
| AllTypes_ProtobufEncode        | 123,330.60 ns |    686.134 ns |    892.168 ns | 123,470.51 ns |        - |        - |       - |    2288 B |
| ValueTypes_ProtobufEncode      |      16.59 ns |      0.601 ns |      0.802 ns |      16.08 ns |        - |        - |       - |         - |
| AllTypes_ProtobufDecode        | 179,372.21 ns |  1,809.273 ns |  2,652.010 ns | 177,973.96 ns |  76.3889 |  27.7778 |       - |  810288 B |
| ValueTypes_ProtobufDecode      |      36.86 ns |      0.902 ns |      1.235 ns |      36.23 ns |   0.0124 |        - |       - |     104 B |
| AllTypes_ProtobufEncodeToArray | 125,881.43 ns |    522.852 ns |    715.686 ns | 125,867.13 ns |   9.5000 |        - |       - |   83096 B |
| AllTypes_JSONEncodeToString    | 465,624.74 ns | 23,027.759 ns | 31,520.659 ns | 466,189.68 ns | 136.0294 |  90.0735 | 90.0735 | 1108989 B |
