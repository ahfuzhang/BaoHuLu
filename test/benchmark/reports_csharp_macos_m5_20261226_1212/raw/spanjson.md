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
| AllTypes_JSONEncode        | 139,375.1 ns |   986.73 ns | 1,383.26 ns |       - |       - |       - |    2120 B |
| ValueTypes_JSONEncode      |     147.8 ns |     0.97 ns |     1.39 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 181,722.1 ns | 1,032.96 ns | 1,448.07 ns | 61.3276 | 21.6450 |       - |  527424 B |
| ValueTypes_JSONDecode      |     165.3 ns |     0.83 ns |     1.22 ns |  0.0111 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 154,026.6 ns | 1,174.70 ns | 1,684.72 ns | 39.8773 | 39.8773 | 39.8773 |  130438 B |
