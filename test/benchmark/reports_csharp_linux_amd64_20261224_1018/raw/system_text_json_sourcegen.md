```

BenchmarkDotNet v0.15.8, Linux Ubuntu 24.04.3 LTS (Noble Numbat)
Intel Core Ultra 7 265KF 0.62GHz, 1 CPU, 20 logical and 20 physical cores
.NET SDK 10.0.400
  [Host]     : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3
  Job-AOAOQD : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                     | Mean         | Error       | StdDev      | Median       | Gen0    | Gen1    | Gen2    | Allocated |
|--------------------------- |-------------:|------------:|------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode        | 143,956.3 ns |   921.16 ns | 1,350.23 ns | 143,881.9 ns |       - |       - |       - |     312 B |
| ValueTypes_JSONEncode      |     215.7 ns |     1.00 ns |     1.49 ns |     215.5 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode        | 368,560.8 ns | 3,899.67 ns | 5,070.67 ns | 367,254.5 ns | 38.4615 |  9.6154 |       - |  622480 B |
| ValueTypes_JSONDecode      |     433.9 ns |     3.53 ns |     5.18 ns |     433.3 ns |  0.0053 |       - |       - |      96 B |
| AllTypes_JSONEncodeToArray | 188,464.9 ns | 1,144.34 ns | 1,604.21 ns | 187,569.4 ns | 39.7599 | 39.7599 | 39.7599 |  128616 B |
