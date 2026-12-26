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
| AllTypes_JSONEncode            |  97,862.893 ns | 1,552.2842 ns | 2,124.7843 ns |  97,393.750 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |      79.687 ns |     1.4329 ns |     1.9613 ns |      79.342 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 133,188.915 ns | 4,419.2601 ns | 5,899.5858 ns | 129,532.197 ns | 43.6947 | 13.2743 |       - |  370040 B |
| ValueTypes_JSONDecode          |     124.787 ns |     1.3339 ns |     1.8699 ns |     124.221 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  40,378.057 ns | 2,776.9587 ns | 3,801.1327 ns |  38,587.326 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |       6.715 ns |     0.1675 ns |     0.2348 ns |       6.678 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        |  79,695.934 ns |   107.8233 ns |   147.5897 ns |  79,683.906 ns | 46.9543 |  1.2690 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      17.068 ns |     0.1230 ns |     0.1642 ns |      17.094 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 108,843.726 ns | 1,559.8426 ns | 2,186.6816 ns | 108,216.598 ns | 41.3793 | 41.3793 | 41.3793 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  43,636.586 ns |   233.4685 ns |   311.6738 ns |  43,655.155 ns |  9.6020 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 135,203.741 ns |   211.2642 ns |   274.7032 ns | 135,204.730 ns | 59.8060 |  1.0776 |       - |  502320 B |
| AllTypes_ProtobufDecodeFresh   |  89,846.752 ns | 1,427.3141 ns | 2,092.1387 ns |  88,895.263 ns | 60.3933 | 29.1433 |       - |  527232 B |
