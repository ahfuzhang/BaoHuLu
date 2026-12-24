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
| AllTypes_JSONEncode        | 140,517.3 ns |   945.11 ns | 1,293.68 ns |       - |       - |       - |    2120 B |
| ValueTypes_JSONEncode      |     132.7 ns |     6.37 ns |     8.73 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 181,197.6 ns |   312.36 ns |   427.56 ns | 60.9579 | 21.7707 |       - |  527424 B |
| ValueTypes_JSONDecode      |     166.2 ns |     1.07 ns |     1.51 ns |  0.0113 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 155,182.0 ns | 1,478.02 ns | 2,023.13 ns | 39.9018 | 39.9018 | 39.9018 |  130438 B |
