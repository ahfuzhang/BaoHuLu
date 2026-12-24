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
| AllTypes_JSONEncode         | 276,470.0 ns |  8,897.02 ns | 12,759.85 ns | 268,783.4 ns | 35.0691 |       - |       - |  293712 B |
| ValueTypes_JSONEncode       |     399.8 ns |      6.95 ns |      9.51 ns |     395.8 ns |  0.0977 |       - |       - |     824 B |
| AllTypes_JSONDecode         | 578,984.8 ns | 32,957.94 ns | 48,309.32 ns | 557,632.6 ns | 99.3521 | 32.3974 |       - |  835670 B |
| ValueTypes_JSONDecode       |   1,105.7 ns |     59.93 ns |     85.95 ns |   1,080.3 ns |  0.7293 |  0.0082 |       - |    6120 B |
| AllTypes_JSONEncodeToString | 351,729.3 ns | 20,783.47 ns | 30,464.15 ns | 346,370.3 ns | 76.1155 | 76.1155 | 76.1155 |  824542 B |
