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
| AllTypes_ProtobufEncode        | 118,235.37 ns | 1,048.146 ns | 1,399.245 ns |  0.4630 |       - |    4520 B |
| ValueTypes_ProtobufEncode      |      22.57 ns |     1.499 ns |     1.949 ns |       - |       - |         - |
| AllTypes_ProtobufDecode        | 130,279.27 ns | 3,461.664 ns | 4,964.616 ns | 62.5000 | 18.8008 |  525976 B |
| ValueTypes_ProtobufDecode      |      42.54 ns |     0.493 ns |     0.675 ns |  0.0114 |       - |      96 B |
| AllTypes_ProtobufEncodeStream  | 118,642.93 ns | 2,022.739 ns | 2,768.748 ns |  0.4596 |       - |    4584 B |
| AllTypes_ProtobufEncodeToArray | 146,332.93 ns | 1,434.290 ns | 1,963.272 ns |  8.9286 |       - |   87672 B |
