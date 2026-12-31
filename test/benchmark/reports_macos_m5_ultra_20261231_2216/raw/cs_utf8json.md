```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error       | StdDev       | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 133,014.2 ns |   788.31 ns |  1,079.05 ns | 41.5114 | 41.5114 | 41.5114 |  141894 B |
| ValueTypes_JSONEncode      |     149.7 ns |     1.50 ns |      2.24 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 206,008.2 ns | 9,659.70 ns | 14,458.19 ns | 63.5559 | 22.5261 |       - |  538152 B |
| ValueTypes_JSONDecode      |     256.5 ns |     3.61 ns |      5.30 ns |  0.0108 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 143,544.3 ns | 3,049.30 ns |  4,373.22 ns | 79.7101 | 79.7101 | 79.7101 |  270222 B |
