```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean          | Error        | StdDev        | Median        | Gen0    | Gen1    | Allocated |
|------------------------------- |--------------:|-------------:|--------------:|--------------:|--------:|--------:|----------:|
| AllTypes_ProtobufEncode        | 111,829.50 ns | 1,948.879 ns |  2,856.642 ns | 112,627.57 ns |  0.4310 |       - |    4520 B |
| ValueTypes_ProtobufEncode      |      22.45 ns |     0.727 ns |      1.042 ns |      21.76 ns |       - |       - |         - |
| AllTypes_ProtobufDecode        | 118,217.76 ns |   634.807 ns |    889.911 ns | 118,628.22 ns | 62.5000 | 17.8571 |  525976 B |
| ValueTypes_ProtobufDecode      |      44.52 ns |     3.578 ns |      5.356 ns |      41.61 ns |  0.0114 |       - |      96 B |
| AllTypes_ProtobufEncodeStream  | 108,543.46 ns | 1,318.783 ns |  1,891.360 ns | 109,433.13 ns |  0.4340 |       - |    4584 B |
| AllTypes_ProtobufEncodeToArray | 142,070.37 ns | 6,848.159 ns | 10,250.003 ns | 143,157.35 ns | 10.2273 |  1.1364 |   87672 B |
