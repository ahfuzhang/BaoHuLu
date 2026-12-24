```

BenchmarkDotNet v0.15.8, Linux Ubuntu 24.04.3 LTS (Noble Numbat)
Intel Core Ultra 7 265KF 0.62GHz, 1 CPU, 20 logical and 20 physical cores
.NET SDK 10.0.400
  [Host]     : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3
  Job-AOAOQD : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error       | StdDev      | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|------------:|------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 148,899.5 ns | 1,539.27 ns | 2,303.91 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     221.2 ns |     1.67 ns |     2.50 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 388,038.3 ns | 6,901.11 ns | 9,446.32 ns | 38.4615 | 19.2308 |       - |  622480 B |
| ValueTypes_JSONDecode      |     452.5 ns |     7.71 ns |    11.53 ns |  0.0054 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 190,784.5 ns |   522.56 ns |   765.97 ns | 39.9096 | 39.9096 | 39.9096 |  128616 B |
