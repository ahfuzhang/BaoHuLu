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
| AllTypes_JSONEncode        | 144,928.7 ns | 2,731.02 ns | 3,645.84 ns | 41.2946 | 41.2946 | 41.2946 |  141893 B |
| ValueTypes_JSONEncode      |     158.6 ns |     1.75 ns |     2.45 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 212,912.2 ns | 1,002.60 ns | 1,372.37 ns | 63.7584 | 22.6510 |       - |  538152 B |
| ValueTypes_JSONDecode      |     272.4 ns |     2.81 ns |     3.93 ns |  0.0107 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 158,045.3 ns | 5,176.51 ns | 7,085.67 ns | 79.7053 | 79.7053 | 79.7053 |  270222 B |
