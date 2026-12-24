```

BenchmarkDotNet v0.15.8, Linux Ubuntu 24.04.3 LTS (Noble Numbat)
Intel Core Ultra 7 265KF 0.80GHz, 1 CPU, 20 logical and 20 physical cores
.NET SDK 10.0.400
  [Host]     : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3
  Job-AOAOQD : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                      | Mean         | Error        | StdDev       | Median       | Gen0    | Gen1    | Gen2    | Allocated |
|---------------------------- |-------------:|-------------:|-------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode         | 387,609.0 ns |  1,291.13 ns |  1,851.70 ns | 387,868.4 ns | 18.6047 |       - |       - |  293712 B |
| ValueTypes_JSONEncode       |     606.5 ns |      5.62 ns |      8.24 ns |     604.7 ns |  0.0521 |       - |       - |     824 B |
| AllTypes_JSONDecode         | 769,006.9 ns | 10,646.23 ns | 15,934.77 ns | 771,992.0 ns | 52.6316 | 18.5759 |       - |  835660 B |
| ValueTypes_JSONDecode       |   1,525.6 ns |     22.41 ns |     32.84 ns |   1,523.0 ns |  0.3865 |       - |       - |    6120 B |
| AllTypes_JSONEncodeToString | 484,502.7 ns | 10,067.81 ns | 14,438.95 ns | 492,322.5 ns | 76.4925 | 76.4925 | 76.4925 |  824543 B |
