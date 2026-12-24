```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error       | StdDev       | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 144,326.2 ns | 2,622.66 ns |  3,676.60 ns |       - |       - |       - |    2120 B |
| ValueTypes_JSONEncode      |     150.5 ns |     8.50 ns |     12.45 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 192,163.0 ns | 9,076.78 ns | 12,724.38 ns | 61.3139 | 21.8978 |       - |  527424 B |
| ValueTypes_JSONDecode      |     169.8 ns |     1.85 ns |      2.53 ns |  0.0114 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 158,966.4 ns | 3,786.79 ns |  5,183.41 ns | 39.4737 | 39.4737 | 39.4737 |  130437 B |
