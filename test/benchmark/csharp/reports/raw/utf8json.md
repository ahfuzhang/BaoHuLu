```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error       | StdDev       | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 154,082.6 ns | 7,284.77 ns |  9,971.48 ns | 41.1413 | 41.1413 | 41.1413 |  141893 B |
| ValueTypes_JSONEncode      |     157.7 ns |     1.81 ns |      2.54 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 216,518.0 ns | 3,376.69 ns |  4,507.78 ns | 64.2361 | 22.5694 |       - |  538152 B |
| ValueTypes_JSONDecode      |     267.8 ns |     3.08 ns |      4.22 ns |  0.0107 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 165,318.7 ns | 7,811.23 ns | 10,950.25 ns | 79.3763 | 79.3763 | 79.3763 |  270221 B |
