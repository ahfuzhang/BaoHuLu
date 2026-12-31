```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error       | StdDev       | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 101,069.9 ns | 1,197.59 ns |  1,792.50 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     148.6 ns |     0.72 ns |      1.08 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 262,261.9 ns | 7,840.01 ns | 10,731.50 ns | 70.3125 | 23.4375 |       - |  622480 B |
| ValueTypes_JSONDecode      |     311.8 ns |     0.76 ns |      1.10 ns |  0.0113 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 110,963.3 ns | 1,110.96 ns |  1,628.43 ns | 39.5683 | 39.5683 | 39.5683 |  128616 B |
