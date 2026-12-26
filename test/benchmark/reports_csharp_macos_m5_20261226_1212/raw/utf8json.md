```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error       | StdDev       | Median       | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|------------:|-------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 163,855.5 ns | 8,661.90 ns | 11,856.50 ns | 170,750.9 ns | 40.9836 | 40.9836 | 40.9836 |  141893 B |
| ValueTypes_JSONEncode      |     153.2 ns |     2.06 ns |      2.89 ns |     153.1 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 214,039.8 ns | 2,514.37 ns |  3,441.70 ns | 215,789.7 ns | 64.1804 | 22.5499 |       - |  538152 B |
| ValueTypes_JSONDecode      |     274.7 ns |     4.45 ns |      6.66 ns |     278.2 ns |  0.0110 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 156,882.2 ns | 2,528.51 ns |  3,461.06 ns | 156,930.6 ns | 78.9474 | 78.9474 | 78.9474 |  270221 B |
