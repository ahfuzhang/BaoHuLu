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
| AllTypes_JSONEncode        | 106,494.7 ns | 1,411.41 ns | 1,931.95 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     151.5 ns |     2.62 ns |     3.67 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 274,216.3 ns |   459.53 ns |   613.46 ns | 71.4286 | 26.7857 |       - |  622480 B |
| ValueTypes_JSONDecode      |     352.9 ns |     2.88 ns |     3.94 ns |  0.0112 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 119,650.4 ns |   390.47 ns |   521.27 ns | 38.3065 | 38.3065 | 38.3065 |  128615 B |
