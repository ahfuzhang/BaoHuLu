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
| AllTypes_JSONEncode        | 109,961.0 ns | 1,747.34 ns | 2,391.78 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     153.1 ns |     3.44 ns |     4.82 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 278,308.7 ns | 3,980.51 ns | 5,580.11 ns | 71.4286 | 26.7857 |       - |  622480 B |
| ValueTypes_JSONDecode      |     348.9 ns |     4.16 ns |     5.55 ns |  0.0110 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 128,310.5 ns | 6,343.12 ns | 8,892.16 ns | 39.9160 | 39.9160 | 39.9160 |  128616 B |
