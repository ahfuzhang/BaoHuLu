```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean          | Error        | StdDev       | Median        | Gen0    | Gen1    | Allocated |
|------------------------------- |--------------:|-------------:|-------------:|--------------:|--------:|--------:|----------:|
| AllTypes_ProtobufEncode        | 112,751.52 ns |   926.540 ns | 1,358.111 ns | 113,149.63 ns |  0.4596 |       - |    4520 B |
| ValueTypes_ProtobufEncode      |      21.66 ns |     0.986 ns |     1.414 ns |      22.47 ns |       - |       - |         - |
| AllTypes_ProtobufDecode        | 120,946.92 ns |   527.900 ns |   757.099 ns | 120,781.88 ns | 62.5000 | 18.4109 |  525976 B |
| ValueTypes_ProtobufDecode      |      45.05 ns |     3.009 ns |     4.411 ns |      42.43 ns |  0.0114 |       - |      96 B |
| AllTypes_ProtobufEncodeStream  | 116,849.31 ns | 1,428.212 ns | 2,137.681 ns | 115,853.36 ns |  0.4630 |       - |    4584 B |
| AllTypes_ProtobufEncodeToArray | 135,165.60 ns |   739.589 ns | 1,106.983 ns | 134,734.04 ns | 10.2371 |  1.0776 |   87672 B |
