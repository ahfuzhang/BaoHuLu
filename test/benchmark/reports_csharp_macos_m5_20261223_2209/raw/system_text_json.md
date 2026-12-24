```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error       | StdDev      | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|------------:|------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 106,876.9 ns | 2,019.01 ns | 2,625.29 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     152.4 ns |     0.85 ns |     1.14 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 276,385.5 ns |   660.84 ns |   904.57 ns | 72.3684 | 25.2193 |       - |  622480 B |
| ValueTypes_JSONDecode      |     356.6 ns |     1.86 ns |     2.42 ns |  0.0101 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 120,628.8 ns |   617.03 ns |   844.59 ns | 39.9038 | 39.9038 | 39.9038 |  128616 B |
