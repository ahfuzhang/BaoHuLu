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
| AllTypes_JSONEncode        |  97,021.4 ns |   612.36 ns |    916.56 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     141.3 ns |     0.34 ns |      0.50 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 258,451.3 ns | 9,470.75 ns | 13,582.66 ns | 70.3125 | 23.4375 |       - |  622480 B |
| ValueTypes_JSONDecode      |     312.8 ns |     0.48 ns |      0.70 ns |  0.0113 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 110,527.4 ns |   688.18 ns |    964.73 ns | 39.7727 | 39.7727 | 39.7727 |  128616 B |
