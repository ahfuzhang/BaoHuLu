```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                      | Mean         | Error       | StdDev      | Median       | Gen0    | Gen1    | Gen2    | Allocated |
|---------------------------- |-------------:|------------:|------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode         | 254,355.8 ns | 5,500.38 ns | 8,232.70 ns | 253,276.4 ns | 34.1262 |       - |       - |  293712 B |
| ValueTypes_JSONEncode       |     400.6 ns |    27.79 ns |    40.73 ns |     375.6 ns |  0.0981 |       - |       - |     824 B |
| AllTypes_JSONDecode         | 517,812.5 ns | 6,638.20 ns | 9,730.18 ns | 514,434.2 ns | 88.2353 | 29.4118 |       - |  835670 B |
| ValueTypes_JSONDecode       |     960.4 ns |     6.82 ns |     9.56 ns |     956.0 ns |  0.7290 |  0.0076 |       - |    6120 B |
| AllTypes_JSONEncodeToString | 298,445.8 ns | 2,270.04 ns | 3,397.69 ns | 296,951.2 ns | 75.7212 | 75.7212 | 75.7212 |  824542 B |
