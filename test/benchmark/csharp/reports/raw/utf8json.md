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
| AllTypes_JSONEncode        | 141,422.9 ns | 2,901.36 ns |  4,067.30 ns | 140,956.7 ns | 41.5497 | 41.5497 | 41.5497 |  141894 B |
| ValueTypes_JSONEncode      |     157.3 ns |     2.00 ns |      2.80 ns |     157.2 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 213,675.4 ns | 3,261.20 ns |  4,353.61 ns | 214,359.4 ns | 64.0074 | 22.2635 |       - |  538152 B |
| ValueTypes_JSONDecode      |     273.1 ns |     3.79 ns |      5.31 ns |     273.6 ns |  0.0109 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 159,971.5 ns | 9,493.42 ns | 13,308.46 ns | 151,928.2 ns | 79.8762 | 79.8762 | 79.8762 |  270222 B |
