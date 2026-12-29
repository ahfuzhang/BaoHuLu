```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean           | Error         | StdDev        | Median         | Gen0    | Gen1    | Gen2    | Allocated |
|------------------------------- |---------------:|--------------:|--------------:|---------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode            | 103,162.714 ns | 6,256.1504 ns | 8,563.4900 ns |  98,121.061 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |      79.051 ns |     0.8038 ns |     1.0731 ns |      79.147 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 128,752.407 ns | 1,329.0444 ns | 1,819.2111 ns | 128,317.890 ns | 44.0574 | 13.3197 |       - |  370040 B |
| ValueTypes_JSONDecode          |     126.191 ns |     2.5236 ns |     3.5377 ns |     126.093 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  39,174.147 ns |   836.6643 ns | 1,172.8866 ns |  38,542.074 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |       6.886 ns |     0.1285 ns |     0.1759 ns |       6.925 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        |  81,395.744 ns | 1,712.5047 ns | 2,344.0960 ns |  80,712.130 ns | 46.9543 |  1.2690 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      17.219 ns |     0.1760 ns |     0.2467 ns |      17.303 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 109,097.920 ns | 1,302.7489 ns | 1,868.3637 ns | 108,477.191 ns | 41.5210 | 41.5210 | 41.5210 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  44,066.040 ns |   905.0698 ns | 1,268.7816 ns |  43,558.237 ns |  9.6020 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 135,209.209 ns | 1,063.0779 ns | 1,490.2868 ns | 134,843.952 ns | 59.8060 |  1.0776 |       - |  502320 B |
| AllTypes_ProtobufDecodeFresh   |  90,308.550 ns | 2,408.3167 ns | 3,296.5313 ns |  88,846.073 ns | 60.6936 | 28.1792 |       - |  527232 B |
