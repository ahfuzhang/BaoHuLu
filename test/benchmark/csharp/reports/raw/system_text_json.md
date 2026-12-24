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
| AllTypes_JSONEncode        | 109,157.7 ns | 2,436.41 ns | 3,415.51 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     160.1 ns |     7.63 ns |    10.69 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 282,962.4 ns | 6,738.70 ns | 9,224.01 ns | 71.4286 | 26.7857 |       - |  622480 B |
| ValueTypes_JSONDecode      |     367.4 ns |    14.45 ns |    19.78 ns |  0.0114 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 121,936.6 ns |   992.62 ns | 1,423.58 ns | 39.7727 | 39.7727 | 39.7727 |  128616 B |
