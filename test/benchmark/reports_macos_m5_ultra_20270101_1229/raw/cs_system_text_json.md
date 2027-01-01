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
| AllTypes_JSONEncode        |  97,360.7 ns |   593.01 ns |   850.48 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     141.6 ns |     0.30 ns |     0.45 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 255,397.2 ns | 6,251.62 ns | 8,763.90 ns | 70.3125 | 23.4375 |       - |  622480 B |
| ValueTypes_JSONDecode      |     313.7 ns |     0.54 ns |     0.77 ns |  0.0114 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 117,051.6 ns |   138.38 ns |   198.46 ns | 39.6455 | 39.6455 | 39.6455 |  128616 B |
