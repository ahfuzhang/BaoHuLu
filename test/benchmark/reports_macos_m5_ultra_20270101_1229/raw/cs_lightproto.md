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
| AllTypes_ProtobufEncode        | 111,936.54 ns | 2,341.206 ns | 3,431.710 ns | 112,444.74 ns |  0.4281 |       - |    4520 B |
| ValueTypes_ProtobufEncode      |      21.11 ns |     0.802 ns |     1.201 ns |      21.90 ns |       - |       - |         - |
| AllTypes_ProtobufDecode        | 116,404.33 ns |   755.432 ns | 1,083.418 ns | 116,437.81 ns | 62.5000 | 17.9228 |  525976 B |
| ValueTypes_ProtobufDecode      |      43.95 ns |     3.337 ns |     4.995 ns |      40.59 ns |  0.0114 |       - |      96 B |
| AllTypes_ProtobufEncodeStream  | 111,523.32 ns | 1,834.796 ns | 2,746.236 ns | 110,389.76 ns |  0.4371 |       - |    4584 B |
| AllTypes_ProtobufEncodeToArray | 137,623.76 ns |   411.038 ns |   602.494 ns | 137,721.95 ns | 10.4167 |  1.0965 |   87672 B |
