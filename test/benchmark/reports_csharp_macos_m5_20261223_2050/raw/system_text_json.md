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
| AllTypes_JSONEncode        | 107,809.5 ns | 1,970.34 ns | 2,762.15 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     156.1 ns |     3.27 ns |     4.47 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 276,013.3 ns | 2,071.51 ns | 2,835.50 ns | 72.5446 | 24.5536 |       - |  622480 B |
| ValueTypes_JSONDecode      |     365.1 ns |     8.91 ns |    12.78 ns |  0.0101 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 120,707.8 ns |   672.50 ns |   874.44 ns | 39.7727 | 39.7727 | 39.7727 |  128616 B |
