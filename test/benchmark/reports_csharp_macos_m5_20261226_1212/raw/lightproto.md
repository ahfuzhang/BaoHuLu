```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean          | Error        | StdDev        | Median        | Gen0    | Gen1    | Allocated |
|------------------------------- |--------------:|-------------:|--------------:|--------------:|--------:|--------:|----------:|
| AllTypes_ProtobufEncode        | 118,114.74 ns | 2,851.915 ns |  4,090.131 ns | 115,441.06 ns |  0.4596 |       - |    4520 B |
| ValueTypes_ProtobufEncode      |      22.44 ns |     1.127 ns |      1.542 ns |      23.26 ns |       - |       - |         - |
| AllTypes_ProtobufDecode        | 125,566.28 ns |   612.865 ns |    838.897 ns | 125,621.60 ns | 62.5000 | 18.6492 |  525976 B |
| ValueTypes_ProtobufDecode      |      42.53 ns |     0.452 ns |      0.648 ns |      42.28 ns |  0.0114 |       - |      96 B |
| AllTypes_ProtobufEncodeStream  | 120,887.59 ns | 2,727.332 ns |  3,911.458 ns | 119,227.18 ns |  0.4699 |       - |    4584 B |
| AllTypes_ProtobufEncodeToArray | 157,533.57 ns | 8,442.142 ns | 11,555.701 ns | 150,028.27 ns |  8.9286 |       - |   87672 B |
