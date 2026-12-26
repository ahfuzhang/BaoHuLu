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
| AllTypes_JSONEncode        | 108,146.7 ns | 1,248.74 ns | 1,750.56 ns | 107,098.4 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     151.4 ns |     0.44 ns |     0.60 ns |     151.1 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 275,283.4 ns |   774.28 ns | 1,059.84 ns | 275,852.0 ns | 72.1983 | 24.7845 |       - |  622480 B |
| ValueTypes_JSONDecode      |     357.3 ns |     3.93 ns |     5.51 ns |     359.7 ns |  0.0101 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 120,683.7 ns | 1,329.63 ns | 1,820.01 ns | 120,331.5 ns | 39.5992 | 39.5992 | 39.5992 |  128616 B |
