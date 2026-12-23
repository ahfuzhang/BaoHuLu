```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean          | Error        | StdDev       | Median        | Gen0    | Gen1    | Gen2    | Allocated |
|------------------------------- |--------------:|-------------:|-------------:|--------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode            | 134,897.09 ns | 5,662.880 ns | 8,121.533 ns | 131,184.80 ns |  1.0593 |       - |       - |   10728 B |
| ValueTypes_JSONEncode          |     174.78 ns |     2.994 ns |     4.294 ns |     174.01 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 237,984.53 ns | 2,812.926 ns | 3,943.330 ns | 236,632.18 ns | 46.6418 | 16.7910 |       - |  394952 B |
| ValueTypes_JSONDecode          |     287.90 ns |     1.680 ns |     2.355 ns |     288.60 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  88,096.26 ns | 1,628.432 ns | 2,335.449 ns |  87,191.98 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |      28.02 ns |     1.598 ns |     2.240 ns |      26.44 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        |  83,056.04 ns |   938.018 ns | 1,283.970 ns |  82,688.09 ns | 46.9577 |  1.3228 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      20.12 ns |     0.223 ns |     0.326 ns |      19.98 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 149,673.50 ns | 5,135.657 ns | 7,365.406 ns | 147,118.45 ns | 41.0880 | 41.0880 | 41.0880 |  142076 B |
| AllTypes_ProtobufEncodeToArray |  94,183.31 ns |   996.600 ns | 1,460.804 ns |  93,837.23 ns |  9.4127 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 249,104.63 ns |   822.466 ns | 1,152.983 ns | 248,613.38 ns | 60.5159 | 26.7857 |       - |  527232 B |
| AllTypes_ProtobufDecodeFresh   |  92,616.97 ns |   960.810 ns | 1,346.921 ns |  93,022.51 ns | 61.0119 | 30.1339 |       - |  527232 B |
