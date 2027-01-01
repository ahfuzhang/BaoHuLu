```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean           | Error         | StdDev        | Gen0    | Gen1    | Gen2    | Allocated |
|------------------------------- |---------------:|--------------:|--------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode            |  97,429.560 ns | 1,158.0035 ns | 1,623.3593 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |      78.253 ns |     1.5279 ns |     2.1419 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 131,558.730 ns | 3,986.5113 ns | 5,843.3770 ns | 44.2073 | 13.7195 |       - |  370040 B |
| ValueTypes_JSONDecode          |     125.940 ns |     2.2417 ns |     2.9926 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  38,562.581 ns |   137.0392 ns |   182.9434 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |       6.684 ns |     0.1066 ns |     0.1386 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        |  85,770.824 ns | 5,913.6849 ns | 7,894.6002 ns | 47.0679 |  1.5432 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      17.109 ns |     0.1356 ns |     0.1856 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 111,151.874 ns | 2,031.7327 ns | 2,781.0589 ns | 41.5210 | 41.5210 | 41.5210 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  44,368.448 ns | 1,134.6928 ns | 1,663.2181 ns |  9.5890 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 134,793.387 ns |   517.5690 ns |   672.9860 ns | 59.8291 |  1.0684 |       - |  502320 B |
| AllTypes_ProtobufDecodeFresh   |  91,741.243 ns | 5,118.9623 ns | 7,006.8940 ns | 59.6098 | 29.2630 |       - |  527232 B |
