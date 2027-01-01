```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error       | StdDev      | Median       | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|------------:|------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 131,637.9 ns |   754.03 ns | 1,105.25 ns | 132,208.9 ns |       - |       - |       - |    2120 B |
| ValueTypes_JSONEncode      |     126.7 ns |     5.02 ns |     7.51 ns |     131.6 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 170,101.5 ns |   308.79 ns |   422.68 ns | 170,224.4 ns | 61.0583 | 21.7096 |       - |  527424 B |
| ValueTypes_JSONDecode      |     156.4 ns |     0.59 ns |     0.89 ns |     156.7 ns |  0.0114 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 144,291.0 ns | 1,338.64 ns | 1,962.16 ns | 143,505.3 ns | 39.5514 | 39.5514 | 39.5514 |  130437 B |
