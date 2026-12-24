```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean          | Error        | StdDev       | Median        | Gen0    | Gen1    | Allocated |
|------------------------------- |--------------:|-------------:|-------------:|--------------:|--------:|--------:|----------:|
| AllTypes_ProtobufEncode        | 116,431.56 ns | 1,146.875 ns | 1,607.759 ns | 116,573.43 ns |  0.4562 |       - |    4520 B |
| ValueTypes_ProtobufEncode      |      22.63 ns |     1.413 ns |     1.934 ns |      23.24 ns |       - |       - |         - |
| AllTypes_ProtobufDecode        | 128,778.84 ns | 1,639.354 ns | 2,188.490 ns | 128,127.48 ns | 62.5000 | 18.6492 |  525976 B |
| ValueTypes_ProtobufDecode      |      44.84 ns |     0.921 ns |     1.260 ns |      44.14 ns |  0.0113 |       - |      96 B |
| AllTypes_ProtobufEncodeStream  | 117,633.83 ns | 3,197.349 ns | 4,482.237 ns | 116,487.75 ns |  0.4921 |       - |    4584 B |
| AllTypes_ProtobufEncodeToArray | 146,926.52 ns | 4,927.191 ns | 6,744.395 ns | 143,716.78 ns | 10.0236 |  1.1792 |   87672 B |
