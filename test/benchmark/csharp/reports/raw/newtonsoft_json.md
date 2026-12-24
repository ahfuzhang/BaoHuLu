```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                      | Mean         | Error        | StdDev       | Median       | Gen0    | Gen1    | Gen2    | Allocated |
|---------------------------- |-------------:|-------------:|-------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode         | 296,982.8 ns | 10,922.26 ns | 15,664.38 ns | 305,556.2 ns | 34.1880 |       - |       - |  293712 B |
| ValueTypes_JSONEncode       |     405.7 ns |     11.57 ns |     16.22 ns |     400.1 ns |  0.0975 |       - |       - |     824 B |
| AllTypes_JSONDecode         | 549,821.1 ns |  9,312.71 ns | 13,055.11 ns | 547,629.6 ns | 98.2533 | 32.7511 |       - |  835670 B |
| ValueTypes_JSONDecode       |   1,059.6 ns |     27.58 ns |     36.81 ns |   1,053.7 ns |  0.7307 |  0.0085 |       - |    6120 B |
| AllTypes_JSONEncodeToString | 369,780.1 ns | 29,916.48 ns | 43,851.20 ns | 349,120.6 ns | 76.6017 | 76.6017 | 76.6017 |  824543 B |
