```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean          | Error        | StdDev        | Median        | Gen0    | Gen1    | Gen2    | Allocated |
|------------------------------- |--------------:|-------------:|--------------:|--------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode            | 136,523.48 ns | 5,574.030 ns |  7,814.013 ns | 132,808.38 ns |  1.0684 |       - |       - |   10728 B |
| ValueTypes_JSONEncode          |     172.75 ns |     2.144 ns |      2.862 ns |     171.53 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 240,202.43 ns | 5,925.243 ns |  8,306.363 ns | 236,409.51 ns | 46.6418 | 16.7910 |       - |  394952 B |
| ValueTypes_JSONDecode          |     289.70 ns |     1.044 ns |      1.357 ns |     289.50 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  82,091.92 ns | 2,479.098 ns |  3,393.418 ns |  81,346.48 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |      18.30 ns |     1.856 ns |      2.662 ns |      19.90 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        |  81,600.70 ns | 1,892.197 ns |  2,713.733 ns |  80,765.26 ns | 47.0361 |  1.2887 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      17.19 ns |     0.237 ns |      0.339 ns |      17.18 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 153,771.75 ns | 7,804.533 ns | 10,682.934 ns | 146,390.30 ns | 41.4720 | 41.4720 | 41.4720 |  142076 B |
| AllTypes_ProtobufEncodeToArray |  84,080.57 ns |   144.090 ns |    192.355 ns |  84,041.53 ns |  9.3583 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 248,464.21 ns |   643.920 ns |    859.615 ns | 248,524.39 ns | 60.5159 | 26.7857 |       - |  527232 B |
| AllTypes_ProtobufDecodeFresh   |  90,159.79 ns | 1,208.219 ns |  1,653.824 ns |  89,246.32 ns | 60.7244 | 29.1193 |       - |  527236 B |
