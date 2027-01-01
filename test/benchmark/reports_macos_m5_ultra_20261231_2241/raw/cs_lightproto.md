```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean          | Error        | StdDev       | Gen0    | Gen1    | Allocated |
|------------------------------- |--------------:|-------------:|-------------:|--------:|--------:|----------:|
| AllTypes_ProtobufEncode        | 108,980.01 ns | 2,799.994 ns | 4,190.900 ns |  0.4529 |       - |    4520 B |
| ValueTypes_ProtobufEncode      |      20.75 ns |     0.778 ns |     1.116 ns |       - |       - |         - |
| AllTypes_ProtobufDecode        | 119,067.92 ns | 1,672.684 ns | 2,503.595 ns | 62.5000 | 19.8864 |  525976 B |
| ValueTypes_ProtobufDecode      |      41.76 ns |     0.828 ns |     1.213 ns |  0.0114 |       - |      96 B |
| AllTypes_ProtobufEncodeStream  | 110,666.09 ns | 1,110.068 ns | 1,627.123 ns |  0.4433 |       - |    4584 B |
| AllTypes_ProtobufEncodeToArray | 137,780.70 ns | 1,160.983 ns | 1,665.047 ns | 10.4167 |  1.0965 |   87672 B |
