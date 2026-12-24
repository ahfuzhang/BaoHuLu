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
| AllTypes_JSONEncode         | 297,787.0 ns | 34,019.68 ns | 46,566.52 ns | 265,137.9 ns | 35.0691 |       - |       - |  293712 B |
| ValueTypes_JSONEncode       |     394.5 ns |      2.19 ns |      2.92 ns |     393.7 ns |  0.0983 |       - |       - |     824 B |
| AllTypes_JSONDecode         | 541,517.0 ns |  3,974.29 ns |  5,440.06 ns | 539,858.0 ns | 99.3521 | 32.3974 |       - |  835670 B |
| ValueTypes_JSONDecode       |   1,026.6 ns |      8.15 ns |     10.88 ns |   1,030.9 ns |  0.7299 |  0.0082 |       - |    6120 B |
| AllTypes_JSONEncodeToString | 353,783.4 ns | 10,872.85 ns | 15,593.52 ns | 361,129.0 ns | 76.7004 | 76.7004 | 76.7004 |  824543 B |
