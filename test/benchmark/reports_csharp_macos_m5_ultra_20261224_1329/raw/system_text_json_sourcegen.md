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
| AllTypes_JSONEncode        |  99,967.4 ns |   877.34 ns | 1,258.25 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     144.9 ns |     0.95 ns |     1.36 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 260,229.0 ns | 2,942.44 ns | 4,312.99 ns | 70.3125 | 23.4375 |       - |  622480 B |
| ValueTypes_JSONDecode      |     318.5 ns |     0.91 ns |     1.33 ns |  0.0115 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 114,559.7 ns |   773.27 ns | 1,133.45 ns | 39.8148 | 39.8148 | 39.8148 |  128616 B |
