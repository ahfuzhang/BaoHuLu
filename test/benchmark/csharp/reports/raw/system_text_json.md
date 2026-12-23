```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error        | StdDev       | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|-------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 109,166.1 ns |  2,192.58 ns |  3,144.54 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     155.1 ns |      1.88 ns |      2.64 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 314,875.1 ns | 66,301.35 ns | 95,087.42 ns | 71.4286 | 26.7857 |       - |  622480 B |
| ValueTypes_JSONDecode      |     356.2 ns |      5.69 ns |      7.60 ns |  0.0102 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 121,237.7 ns |    760.91 ns |  1,041.54 ns | 38.6029 | 38.6029 | 38.6029 |  128615 B |
