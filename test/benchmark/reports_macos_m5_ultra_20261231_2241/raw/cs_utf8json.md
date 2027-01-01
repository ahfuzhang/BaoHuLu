```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error     | StdDev    | Median       | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|----------:|----------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 130,915.6 ns | 500.80 ns | 702.05 ns | 131,138.6 ns | 41.5134 | 41.5134 | 41.5134 |  141894 B |
| ValueTypes_JSONEncode      |     147.8 ns |   0.86 ns |   1.29 ns |     148.0 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 201,162.5 ns | 510.97 ns | 748.98 ns | 200,959.2 ns | 63.7097 | 22.5806 |       - |  538152 B |
| ValueTypes_JSONDecode      |     260.8 ns |   3.56 ns |   5.34 ns |     260.3 ns |  0.0105 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 137,304.7 ns | 488.27 ns | 668.34 ns | 137,687.7 ns | 79.9338 | 79.9338 | 79.9338 |  270222 B |
