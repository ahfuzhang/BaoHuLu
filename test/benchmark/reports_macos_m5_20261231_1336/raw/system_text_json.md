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
| AllTypes_JSONEncode        | 107,418.6 ns | 1,923.68 ns | 2,696.73 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     154.2 ns |     2.67 ns |     3.65 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 279,693.6 ns | 5,539.09 ns | 8,119.13 ns | 72.3684 | 25.2193 |       - |  622480 B |
| ValueTypes_JSONDecode      |     361.3 ns |     6.92 ns |     9.24 ns |  0.0102 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 125,804.7 ns | 2,623.91 ns | 3,678.36 ns | 39.8230 | 39.8230 | 39.8230 |  128616 B |
