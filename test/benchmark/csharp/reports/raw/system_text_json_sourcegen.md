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
| AllTypes_JSONEncode        | 107,827.6 ns | 2,457.50 ns | 3,363.86 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     152.6 ns |     2.23 ns |     3.13 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 278,555.2 ns | 2,482.58 ns | 3,480.23 ns | 71.4286 | 26.7857 |       - |  622480 B |
| ValueTypes_JSONDecode      |     355.6 ns |     4.37 ns |     6.13 ns |  0.0113 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 121,239.0 ns | 1,659.68 ns | 2,380.26 ns | 39.7287 | 39.7287 | 39.7287 |  128616 B |
