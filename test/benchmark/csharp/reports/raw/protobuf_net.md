```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                              | Mean          | Error        | StdDev       | Gen0    | Gen1    | Allocated |
|------------------------------------ |--------------:|-------------:|-------------:|--------:|--------:|----------:|
| AllTypes_ProtobufEncode             | 112,871.31 ns | 1,312.495 ns | 1,796.559 ns |       - |       - |    1731 B |
| ValueTypes_ProtobufEncode           |      90.73 ns |     0.503 ns |     0.688 ns |       - |       - |         - |
| AllTypes_ProtobufDecode             | 188,486.50 ns | 2,877.302 ns | 4,126.540 ns | 62.5000 | 23.4375 |  523816 B |
| ValueTypes_ProtobufDecode           |     116.97 ns |     0.538 ns |     0.736 ns |  0.0123 |       - |     104 B |
| AllTypes_ProtobufEncodeBufferWriter | 228,955.76 ns | 5,421.108 ns | 7,420.475 ns |  3.6697 |       - |   31320 B |
