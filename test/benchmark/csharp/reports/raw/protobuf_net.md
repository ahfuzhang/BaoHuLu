```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                              | Mean          | Error        | StdDev        | Gen0    | Gen1    | Allocated |
|------------------------------------ |--------------:|-------------:|--------------:|--------:|--------:|----------:|
| AllTypes_ProtobufEncode             | 113,768.29 ns | 1,022.035 ns |  1,328.934 ns |       - |       - |    1720 B |
| ValueTypes_ProtobufEncode           |      91.96 ns |     0.737 ns |      1.009 ns |       - |       - |         - |
| AllTypes_ProtobufDecode             | 189,095.68 ns | 1,687.588 ns |  2,194.342 ns | 61.7560 | 23.0655 |  523816 B |
| ValueTypes_ProtobufDecode           |     117.55 ns |     0.392 ns |      0.510 ns |  0.0124 |       - |     104 B |
| AllTypes_ProtobufEncodeBufferWriter | 229,938.91 ns | 7,356.227 ns | 10,312.404 ns |  3.5874 |       - |   31320 B |
