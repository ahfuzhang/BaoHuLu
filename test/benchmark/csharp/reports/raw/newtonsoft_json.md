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
| AllTypes_JSONEncode         | 299,796.4 ns | 16,120.15 ns | 21,519.94 ns | 310,308.9 ns | 34.8675 |       - |       - |  293712 B |
| ValueTypes_JSONEncode       |     406.2 ns |      9.94 ns |     13.61 ns |     405.6 ns |  0.0975 |       - |       - |     824 B |
| AllTypes_JSONDecode         | 559,088.8 ns | 16,213.21 ns | 22,192.82 ns | 545,097.9 ns | 98.0392 | 32.6797 |       - |  835670 B |
| ValueTypes_JSONDecode       |   1,040.6 ns |     17.56 ns |     24.04 ns |   1,036.7 ns |  0.7282 |  0.0083 |       - |    6120 B |
| AllTypes_JSONEncodeToString | 350,336.8 ns | 24,807.70 ns | 33,117.56 ns | 331,199.7 ns | 75.6972 | 75.6972 | 75.6972 |  824542 B |
