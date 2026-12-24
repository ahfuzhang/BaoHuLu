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
| AllTypes_JSONEncode        | 109,735.1 ns | 3,216.59 ns | 4,294.06 ns | 106,865.2 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     152.9 ns |     2.15 ns |     3.09 ns |     151.4 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 273,765.4 ns |   999.40 ns | 1,433.32 ns | 273,655.8 ns | 71.4286 | 26.7857 |       - |  622480 B |
| ValueTypes_JSONDecode      |     351.8 ns |     4.41 ns |     6.33 ns |     354.3 ns |  0.0114 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 121,918.1 ns | 2,783.16 ns | 3,901.61 ns | 120,304.7 ns | 39.9038 | 39.9038 | 39.9038 |  128616 B |
