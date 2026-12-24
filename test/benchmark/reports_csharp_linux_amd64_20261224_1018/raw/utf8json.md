```

BenchmarkDotNet v0.15.8, Linux Ubuntu 24.04.3 LTS (Noble Numbat)
Intel Core Ultra 7 265KF 0.63GHz, 1 CPU, 20 logical and 20 physical cores
.NET SDK 10.0.400
  [Host]     : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3
  Job-AOAOQD : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error        | StdDev       | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|-------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 187,623.9 ns |  1,365.87 ns |  1,958.89 ns | 40.9531 | 40.9531 | 40.9531 |  141893 B |
| ValueTypes_JSONEncode      |     165.5 ns |      0.70 ns |      1.00 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 262,955.7 ns | 14,611.31 ns | 20,955.11 ns | 34.0557 |  9.2879 |       - |  538152 B |
| ValueTypes_JSONDecode      |     270.1 ns |      1.54 ns |      2.21 ns |  0.0054 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 204,339.8 ns |  1,236.09 ns |  1,850.13 ns | 79.6980 | 79.6980 | 79.6980 |  270222 B |
