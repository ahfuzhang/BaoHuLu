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
| AllTypes_JSONEncode        | 132,590.9 ns |   872.38 ns | 1,278.73 ns | 131,893.7 ns |       - |       - |       - |    2120 B |
| ValueTypes_JSONEncode      |     130.5 ns |     1.32 ns |     1.94 ns |     131.4 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 169,891.0 ns |   448.84 ns |   643.72 ns | 170,073.8 ns | 61.0998 | 21.7244 |       - |  527424 B |
| ValueTypes_JSONDecode      |     157.1 ns |     1.26 ns |     1.81 ns |     156.8 ns |  0.0113 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 145,745.1 ns | 1,066.19 ns | 1,562.80 ns | 145,470.4 ns | 39.7924 | 39.7924 | 39.7924 |  130437 B |
