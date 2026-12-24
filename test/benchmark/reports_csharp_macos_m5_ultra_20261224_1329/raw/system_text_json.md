```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error       | StdDev      | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|------------:|------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        |  98,728.1 ns | 1,198.90 ns | 1,680.69 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     144.5 ns |     0.47 ns |     0.69 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 255,686.7 ns | 1,459.33 ns | 2,139.06 ns | 72.5806 | 26.2097 |       - |  622480 B |
| ValueTypes_JSONDecode      |     319.2 ns |     0.76 ns |     1.12 ns |  0.0103 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 114,612.5 ns |   443.94 ns |   650.72 ns | 39.6898 | 39.6898 | 39.6898 |  128616 B |
