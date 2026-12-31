```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean           | Error          | StdDev         | Median         | Gen0    | Gen1    | Gen2    | Allocated |
|------------------------------- |---------------:|---------------:|---------------:|---------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode            |  89,400.273 ns |    547.8713 ns |    712.3876 ns |  89,126.389 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |      72.185 ns |      0.8976 ns |      1.2583 ns |      71.773 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 168,117.646 ns | 42,113.0608 ns | 63,032.8516 ns | 132,985.216 ns | 43.7992 | 13.2874 |       - |  370040 B |
| ValueTypes_JSONDecode          |     117.408 ns |      1.7142 ns |      2.5657 ns |     117.147 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  36,433.916 ns |  1,069.5211 ns |  1,533.8753 ns |  35,676.949 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |       6.261 ns |      0.1271 ns |      0.1652 ns |       6.159 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        |  75,779.225 ns |    385.8444 ns |    553.3666 ns |  75,579.233 ns | 47.0267 |  1.2136 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      16.262 ns |      0.1854 ns |      0.2660 ns |      16.186 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 104,028.408 ns |    909.1798 ns |  1,332.6641 ns | 103,638.192 ns | 41.5296 | 41.5296 | 41.5296 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  40,186.590 ns |    265.0817 ns |    396.7618 ns |  40,152.997 ns |  9.4551 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 148,620.520 ns | 30,689.2146 ns | 42,007.7469 ns | 126,399.013 ns | 59.0278 |  6.9444 |       - |  502320 B |
| AllTypes_ProtobufDecodeFresh   |  85,012.116 ns |    290.6490 ns |    397.8437 ns |  85,061.769 ns | 60.7830 | 29.1896 |       - |  527232 B |
