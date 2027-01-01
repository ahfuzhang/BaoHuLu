```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                      | Mean         | Error       | StdDev      | Gen0    | Gen1    | Gen2    | Allocated |
|---------------------------- |-------------:|------------:|------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode         | 254,448.5 ns | 3,542.13 ns | 5,301.70 ns | 34.4478 |       - |       - |  293712 B |
| ValueTypes_JSONEncode       |     376.3 ns |     2.79 ns |     4.09 ns |  0.0976 |       - |       - |     824 B |
| AllTypes_JSONDecode         | 514,367.8 ns | 2,170.94 ns | 3,182.13 ns | 98.7654 | 32.9218 |       - |  835670 B |
| ValueTypes_JSONDecode       |     964.2 ns |     6.46 ns |     9.66 ns |  0.7309 |  0.0080 |       - |    6120 B |
| AllTypes_JSONEncodeToString | 300,331.5 ns | 2,235.39 ns | 3,276.60 ns | 76.5550 | 76.5550 | 76.5550 |  824543 B |
