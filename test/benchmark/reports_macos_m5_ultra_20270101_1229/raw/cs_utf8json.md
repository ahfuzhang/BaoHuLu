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
| AllTypes_JSONEncode        | 131,477.4 ns | 1,554.86 ns | 2,229.94 ns | 41.4698 | 41.4698 | 41.4698 |  141894 B |
| ValueTypes_JSONEncode      |     148.1 ns |     1.43 ns |     2.14 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 205,027.9 ns | 1,405.58 ns | 2,103.80 ns | 63.9869 | 22.9696 |       - |  538152 B |
| ValueTypes_JSONDecode      |     267.4 ns |     5.23 ns |     7.83 ns |  0.0107 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 137,874.3 ns |   528.24 ns |   723.06 ns | 79.9112 | 79.9112 | 79.9112 |  270222 B |
