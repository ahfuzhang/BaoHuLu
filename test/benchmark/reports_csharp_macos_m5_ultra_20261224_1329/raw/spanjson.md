```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error       | StdDev       | Median       | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|------------:|-------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 132,138.8 ns |   522.16 ns |    714.74 ns | 131,829.6 ns |       - |       - |       - |    2120 B |
| ValueTypes_JSONEncode      |     119.9 ns |     2.53 ns |      3.62 ns |     121.6 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 179,528.9 ns | 8,135.51 ns | 12,176.85 ns | 171,675.9 ns | 61.2526 | 22.0234 |       - |  527424 B |
| ValueTypes_JSONDecode      |     157.8 ns |     0.45 ns |      0.66 ns |     157.8 ns |  0.0114 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 144,308.8 ns |   249.13 ns |    349.25 ns | 144,162.7 ns | 39.9537 | 39.9537 | 39.9537 |  130438 B |
