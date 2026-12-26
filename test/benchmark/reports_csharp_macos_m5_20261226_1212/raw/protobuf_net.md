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
| AllTypes_ProtobufEncode             | 111,465.83 ns |   440.270 ns |   617.197 ns |       - |       - |    1720 B |
| ValueTypes_ProtobufEncode           |      94.05 ns |     1.550 ns |     2.174 ns |       - |       - |         - |
| AllTypes_ProtobufDecode             | 191,136.42 ns | 1,139.190 ns | 1,669.811 ns | 61.7378 | 22.8659 |  523816 B |
| ValueTypes_ProtobufDecode           |     116.38 ns |     0.148 ns |     0.208 ns |  0.0123 |       - |     104 B |
| AllTypes_ProtobufEncodeBufferWriter | 222,983.87 ns | 1,380.586 ns | 1,889.762 ns |  3.5524 |       - |   31320 B |
