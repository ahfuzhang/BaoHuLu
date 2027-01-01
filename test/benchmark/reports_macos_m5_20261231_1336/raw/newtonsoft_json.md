```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                      | Mean         | Error        | StdDev       | Gen0    | Gen1    | Gen2    | Allocated |
|---------------------------- |-------------:|-------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode         | 267,958.8 ns |  4,231.08 ns |  5,791.55 ns | 34.3716 |       - |       - |  293712 B |
| ValueTypes_JSONEncode       |     409.8 ns |     14.80 ns |     21.70 ns |  0.0969 |       - |       - |     824 B |
| AllTypes_JSONDecode         | 553,800.9 ns | 10,189.90 ns | 14,614.06 ns | 99.1379 | 32.3276 |       - |  835670 B |
| ValueTypes_JSONDecode       |   1,016.5 ns |      6.84 ns |      9.13 ns |  0.7279 |  0.0082 |       - |    6120 B |
| AllTypes_JSONEncodeToString | 324,137.5 ns |  6,295.80 ns |  8,617.77 ns | 76.2389 | 76.2389 | 76.2389 |  824542 B |
