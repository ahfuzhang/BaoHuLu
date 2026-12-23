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
| AllTypes_JSONEncode        | 141,584.6 ns |   781.34 ns | 1,043.06 ns |       - |       - |       - |    2120 B |
| ValueTypes_JSONEncode      |     136.3 ns |     3.87 ns |     5.42 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 185,821.3 ns | 3,851.90 ns | 5,399.83 ns | 60.8059 | 21.9780 |       - |  527424 B |
| ValueTypes_JSONDecode      |     167.5 ns |     1.01 ns |     1.42 ns |  0.0114 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 159,425.3 ns | 3,318.24 ns | 4,651.70 ns | 39.8230 | 39.8230 | 39.8230 |  130438 B |
