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
| AllTypes_ProtobufEncode        | 121,711.68 ns | 2,747.491 ns | 3,667.822 ns | 120,371.55 ns |  0.4845 |       - |    4520 B |
| ValueTypes_ProtobufEncode      |      23.06 ns |     1.628 ns |     2.228 ns |      24.48 ns |       - |       - |         - |
| AllTypes_ProtobufDecode        | 130,375.96 ns | 5,301.433 ns | 7,256.662 ns | 126,595.83 ns | 62.5000 | 18.9549 |  525976 B |
| ValueTypes_ProtobufDecode      |      44.83 ns |     1.029 ns |     1.509 ns |      44.51 ns |  0.0114 |       - |      96 B |
| AllTypes_ProtobufEncodeStream  | 121,588.06 ns | 6,844.243 ns | 9,594.674 ns | 119,553.78 ns |  0.4808 |       - |    4584 B |
| AllTypes_ProtobufEncodeToArray | 149,766.22 ns | 1,525.383 ns | 2,036.343 ns | 149,091.34 ns | 10.0236 |  1.1792 |   87672 B |
