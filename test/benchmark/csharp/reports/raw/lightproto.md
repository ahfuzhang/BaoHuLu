```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean          | Error        | StdDev       | Gen0    | Gen1    | Allocated |
|------------------------------- |--------------:|-------------:|-------------:|--------:|--------:|----------:|
| AllTypes_ProtobufEncode        | 123,243.50 ns | 1,909.029 ns | 2,548.498 ns |  0.4960 |       - |    4520 B |
| ValueTypes_ProtobufEncode      |      23.35 ns |     2.119 ns |     2.900 ns |       - |       - |         - |
| AllTypes_ProtobufDecode        | 125,136.54 ns |   677.136 ns |   903.958 ns | 62.5000 | 18.5000 |  525976 B |
| ValueTypes_ProtobufDecode      |      42.69 ns |     0.647 ns |     0.886 ns |  0.0114 |       - |      96 B |
| AllTypes_ProtobufEncodeStream  | 121,120.49 ns | 4,954.131 ns | 6,945.001 ns |  0.4921 |       - |    4584 B |
| AllTypes_ProtobufEncodeToArray | 143,774.51 ns | 2,251.768 ns | 3,156.665 ns | 10.1351 |  1.1261 |   87672 B |
