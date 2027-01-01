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
| AllTypes_JSONEncode        |  98,517.2 ns |   836.63 ns | 1,145.19 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     141.0 ns |     0.44 ns |     0.63 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 251,969.9 ns | 3,107.46 ns | 4,253.52 ns | 70.3125 | 23.4375 |       - |  622480 B |
| ValueTypes_JSONDecode      |     311.8 ns |     0.69 ns |     1.03 ns |  0.0113 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 110,544.2 ns |   900.92 ns | 1,348.45 ns | 39.8936 | 39.8936 | 39.8936 |  128616 B |
