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
| AllTypes_JSONEncode        | 139,501.0 ns | 2,288.32 ns | 3,281.85 ns |       - |       - |       - |    2120 B |
| ValueTypes_JSONEncode      |     143.2 ns |     4.82 ns |     6.43 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 180,980.8 ns |   417.03 ns |   542.26 ns | 60.7815 | 21.7077 |       - |  527424 B |
| ValueTypes_JSONDecode      |     168.1 ns |     3.17 ns |     4.44 ns |  0.0113 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 154,455.3 ns | 2,857.34 ns | 4,005.59 ns | 39.6285 | 39.6285 | 39.6285 |  130437 B |
