```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error       | StdDev      | Median       | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|------------:|------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 149,106.6 ns | 4,669.44 ns | 6,391.58 ns | 149,694.3 ns | 41.0959 | 41.0959 | 41.0959 |  141893 B |
| ValueTypes_JSONEncode      |     162.4 ns |     7.22 ns |    10.13 ns |     159.3 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 216,329.4 ns | 5,890.02 ns | 8,256.98 ns | 216,082.5 ns | 63.9004 | 22.4066 |       - |  538152 B |
| ValueTypes_JSONDecode      |     269.1 ns |     9.36 ns |    13.72 ns |     272.5 ns |  0.0109 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 159,531.0 ns | 6,814.80 ns | 9,097.56 ns | 153,883.0 ns | 79.5936 | 79.5936 | 79.5936 |  270222 B |
