```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error       | StdDev      | Median       | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|------------:|------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 131,709.4 ns |   950.23 ns | 1,300.69 ns | 132,031.2 ns | 41.2480 | 41.2480 | 41.2480 |  141893 B |
| ValueTypes_JSONEncode      |     147.6 ns |     2.12 ns |     3.17 ns |     147.6 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 200,099.9 ns | 3,351.62 ns | 4,474.32 ns | 203,280.4 ns | 63.6735 | 22.8571 |       - |  538152 B |
| ValueTypes_JSONDecode      |     254.2 ns |     1.57 ns |     2.30 ns |     255.0 ns |  0.0109 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 138,888.7 ns |   474.87 ns |   633.94 ns | 138,772.9 ns | 79.9112 | 79.9112 | 79.9112 |  270222 B |
