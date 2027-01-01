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
| AllTypes_JSONEncode        |  97,254.6 ns | 627.00 ns | 919.05 ns |  97,354.6 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     140.2 ns |   0.90 ns |   1.30 ns |     140.7 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 249,790.4 ns | 646.28 ns | 926.87 ns | 249,292.6 ns | 72.4206 | 25.7937 |       - |  622480 B |
| ValueTypes_JSONDecode      |     312.4 ns |   0.64 ns |   0.93 ns |     312.4 ns |  0.0113 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 109,909.2 ns | 615.99 ns | 843.18 ns | 109,619.9 ns | 39.7727 | 39.7727 | 39.7727 |  128616 B |
