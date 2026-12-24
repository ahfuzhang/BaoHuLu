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
| AllTypes_ProtobufEncode             | 113,157.72 ns | 1,424.971 ns | 1,902.296 ns |       - |       - |    1720 B |
| ValueTypes_ProtobufEncode           |      91.84 ns |     2.347 ns |     3.290 ns |       - |       - |         - |
| AllTypes_ProtobufDecode             | 187,746.98 ns |   782.271 ns | 1,070.782 ns | 60.9940 | 21.8373 |  523816 B |
| ValueTypes_ProtobufDecode           |     116.41 ns |     0.621 ns |     0.807 ns |  0.0123 |       - |     104 B |
| AllTypes_ProtobufEncodeBufferWriter | 230,086.30 ns | 4,235.294 ns | 5,937.291 ns |  2.8302 |       - |   31320 B |
