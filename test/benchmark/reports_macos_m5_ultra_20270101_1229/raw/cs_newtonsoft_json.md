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
| AllTypes_JSONEncode         | 254,942.7 ns | 2,582.91 ns | 3,865.97 ns | 34.7913 |       - |       - |  293712 B |
| ValueTypes_JSONEncode       |     379.7 ns |     5.50 ns |     7.89 ns |  0.0981 |       - |       - |     824 B |
| AllTypes_JSONDecode         | 518,445.1 ns | 3,634.27 ns | 5,439.60 ns | 99.3915 | 32.4544 |       - |  835670 B |
| ValueTypes_JSONDecode       |     981.7 ns |    26.89 ns |    38.56 ns |  0.7307 |  0.0077 |       - |    6120 B |
| AllTypes_JSONEncodeToString | 299,152.4 ns | 2,197.60 ns | 3,289.26 ns | 76.2712 | 76.2712 | 76.2712 |  824543 B |
