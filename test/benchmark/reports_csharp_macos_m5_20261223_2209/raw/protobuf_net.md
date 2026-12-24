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
| AllTypes_ProtobufEncode             | 112,509.38 ns |   587.960 ns |   784.910 ns |       - |       - |    1720 B |
| ValueTypes_ProtobufEncode           |      90.71 ns |     0.612 ns |     0.837 ns |       - |       - |         - |
| AllTypes_ProtobufDecode             | 185,545.93 ns | 1,655.701 ns | 2,152.879 ns | 61.7560 | 23.0655 |  523816 B |
| ValueTypes_ProtobufDecode           |     118.02 ns |     0.334 ns |     0.457 ns |  0.0124 |       - |     104 B |
| AllTypes_ProtobufEncodeBufferWriter | 228,410.80 ns | 1,869.468 ns | 2,558.949 ns |  3.6232 |       - |   31320 B |
