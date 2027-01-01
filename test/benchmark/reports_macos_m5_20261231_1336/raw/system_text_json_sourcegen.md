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
| AllTypes_JSONEncode        | 108,943.6 ns | 2,883.61 ns | 4,042.41 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     151.2 ns |     1.12 ns |     1.53 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 276,338.7 ns | 6,551.44 ns | 9,395.88 ns | 72.1983 | 24.7845 |       - |  622480 B |
| ValueTypes_JSONDecode      |     360.7 ns |     6.74 ns |     9.22 ns |  0.0114 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 123,019.6 ns | 1,799.84 ns | 2,463.64 ns | 39.7287 | 39.7287 | 39.7287 |  128616 B |
