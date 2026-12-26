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
| AllTypes_JSONEncode        | 107,295.5 ns | 1,102.64 ns | 1,545.75 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     149.7 ns |     0.45 ns |     0.62 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 272,739.4 ns |   619.74 ns |   868.80 ns | 71.4286 | 26.7857 |       - |  622480 B |
| ValueTypes_JSONDecode      |     356.9 ns |     1.33 ns |     1.86 ns |  0.0114 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 121,420.8 ns | 1,982.34 ns | 2,778.96 ns | 39.7727 | 39.7727 | 39.7727 |  128616 B |
