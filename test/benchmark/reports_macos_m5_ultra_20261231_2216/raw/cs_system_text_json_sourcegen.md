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
| AllTypes_JSONEncode        |  97,984.7 ns |   206.51 ns |    302.71 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     141.7 ns |     0.61 ns |      0.85 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 254,811.9 ns | 6,963.20 ns | 10,422.19 ns | 70.3125 | 27.3438 |       - |  622480 B |
| ValueTypes_JSONDecode      |     313.2 ns |     1.67 ns |      2.39 ns |  0.0113 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 110,966.6 ns |   383.74 ns |    550.34 ns | 39.8936 | 39.8936 | 39.8936 |  128616 B |
