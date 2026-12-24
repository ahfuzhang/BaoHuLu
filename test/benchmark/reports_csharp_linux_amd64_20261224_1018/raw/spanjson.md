```

BenchmarkDotNet v0.15.8, Linux Ubuntu 24.04.3 LTS (Noble Numbat)
Intel Core Ultra 7 265KF 1.50GHz, 1 CPU, 20 logical and 20 physical cores
.NET SDK 10.0.400
  [Host]     : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3
  Job-AOAOQD : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error       | StdDev      | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|------------:|------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 123,733.5 ns |   628.48 ns |   940.67 ns |       - |       - |       - |    2120 B |
| ValueTypes_JSONEncode      |     122.8 ns |     3.93 ns |     5.88 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 213,945.7 ns | 2,173.51 ns | 2,975.13 ns | 32.1285 | 12.0482 |       - |  527424 B |
| ValueTypes_JSONDecode      |     197.7 ns |     0.86 ns |     1.28 ns |  0.0055 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 158,432.0 ns |   731.77 ns | 1,049.48 ns | 39.4151 | 39.4151 | 39.4151 |  130437 B |
