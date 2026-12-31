```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error       | StdDev      | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|------------:|------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 133,349.2 ns |   994.60 ns | 1,488.67 ns |       - |       - |       - |    2120 B |
| ValueTypes_JSONEncode      |     129.1 ns |     1.90 ns |     2.84 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 169,780.2 ns |   504.35 ns |   739.27 ns | 61.0583 | 21.7096 |       - |  527424 B |
| ValueTypes_JSONDecode      |     156.6 ns |     0.76 ns |     1.12 ns |  0.0112 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 146,771.2 ns | 1,229.21 ns | 1,801.76 ns | 39.7661 | 39.7661 | 39.7661 |  130437 B |
