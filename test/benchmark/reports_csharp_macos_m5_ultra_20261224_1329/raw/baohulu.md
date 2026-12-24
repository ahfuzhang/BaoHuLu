```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean           | Error         | StdDev        | Median         | Gen0    | Gen1    | Gen2    | Allocated |
|------------------------------- |---------------:|--------------:|--------------:|---------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode            |  94,506.629 ns |   360.2452 ns |   505.0136 ns |  94,266.253 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |      72.949 ns |     1.4780 ns |     2.1197 ns |      73.012 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 225,381.547 ns | 1,131.0799 ns | 1,657.9224 ns | 225,487.639 ns | 46.6549 | 16.7254 |       - |  394952 B |
| ValueTypes_JSONDecode          |     274.155 ns |     0.3739 ns |     0.5480 ns |     274.019 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  35,912.023 ns |    75.5735 ns |   105.9436 ns |  35,951.664 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |       6.301 ns |     0.0238 ns |     0.0342 ns |       6.293 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        |  76,992.788 ns |   169.5973 ns |   248.5935 ns |  77,094.720 ns | 47.1814 |  1.2255 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      16.328 ns |     0.0670 ns |     0.0981 ns |      16.321 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 105,159.143 ns |   627.6166 ns |   900.1091 ns | 105,624.964 ns | 41.5268 | 41.5268 | 41.5268 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  42,788.174 ns | 2,532.8943 ns | 3,791.1172 ns |  40,503.950 ns |  9.5531 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 232,842.820 ns | 1,050.0664 ns | 1,505.9740 ns | 232,950.890 ns | 60.6618 | 27.5735 |       - |  527232 B |
| AllTypes_ProtobufDecodeFresh   |  86,049.742 ns |   111.6226 ns |   167.0714 ns |  86,062.278 ns | 60.7830 | 29.1896 |       - |  527232 B |
