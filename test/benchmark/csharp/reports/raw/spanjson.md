```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error       | StdDev      | Median       | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|------------:|------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 140,261.7 ns | 1,385.22 ns | 1,849.23 ns | 139,533.1 ns |       - |       - |       - |    2120 B |
| ValueTypes_JSONEncode      |     141.0 ns |     5.36 ns |     7.33 ns |     140.7 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 189,358.7 ns | 6,354.58 ns | 9,314.46 ns | 183,151.3 ns | 61.6225 | 21.8409 |       - |  527424 B |
| ValueTypes_JSONDecode      |     180.5 ns |     8.17 ns |    11.72 ns |     177.9 ns |  0.0114 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 157,071.4 ns | 3,490.44 ns | 5,005.88 ns | 155,761.5 ns | 39.6975 | 39.6975 | 39.6975 |  130437 B |
