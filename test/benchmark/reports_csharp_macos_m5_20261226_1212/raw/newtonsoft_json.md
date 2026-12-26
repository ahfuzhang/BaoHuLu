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
| AllTypes_JSONEncode         | 275,977.2 ns | 15,602.66 ns | 22,376.87 ns | 261,169.9 ns | 34.2298 |       - |       - |  293712 B |
| ValueTypes_JSONEncode       |     395.4 ns |      2.98 ns |      3.98 ns |     396.8 ns |  0.0984 |       - |       - |     824 B |
| AllTypes_JSONDecode         | 545,012.9 ns |  1,324.46 ns |  1,812.94 ns | 545,028.3 ns | 98.6842 | 32.8947 |       - |  835670 B |
| ValueTypes_JSONDecode       |   1,021.9 ns |      7.06 ns |      9.90 ns |   1,016.9 ns |  0.7307 |  0.0082 |       - |    6120 B |
| AllTypes_JSONEncodeToString | 336,191.0 ns | 17,050.43 ns | 23,338.82 ns | 321,492.8 ns | 76.4706 | 76.4706 | 76.4706 |  824543 B |
