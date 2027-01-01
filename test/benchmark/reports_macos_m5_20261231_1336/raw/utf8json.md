```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error        | StdDev       | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|-------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 145,062.8 ns |  2,342.51 ns |  3,206.46 ns | 41.6422 | 41.6422 | 41.6422 |  141894 B |
| ValueTypes_JSONEncode      |     157.1 ns |      2.15 ns |      2.87 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 215,804.7 ns |  3,835.91 ns |  5,377.41 ns | 63.6672 | 22.0713 |       - |  538152 B |
| ValueTypes_JSONDecode      |     271.4 ns |      9.38 ns |     12.52 ns |  0.0109 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 176,443.8 ns | 10,380.66 ns | 14,887.63 ns | 79.7101 | 79.7101 | 79.7101 |  270222 B |
