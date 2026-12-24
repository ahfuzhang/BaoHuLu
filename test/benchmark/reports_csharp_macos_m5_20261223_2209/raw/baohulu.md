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
| AllTypes_JSONEncode            | 102,112.24 ns | 3,692.270 ns | 5,054.021 ns |  98,937.03 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |      79.45 ns |     1.041 ns |     1.390 ns |      79.50 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 236,662.37 ns |   408.226 ns |   544.970 ns | 236,742.80 ns | 46.4015 | 16.0985 |       - |  394952 B |
| ValueTypes_JSONDecode          |     287.89 ns |     2.039 ns |     2.859 ns |     288.11 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  80,755.13 ns |   449.407 ns |   599.946 ns |  80,985.66 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |      19.17 ns |     0.315 ns |     0.442 ns |      19.05 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        |  80,224.30 ns |   509.879 ns |   697.929 ns |  79,966.13 ns | 47.0361 |  1.2887 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      17.13 ns |     0.065 ns |     0.089 ns |      17.14 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 108,850.44 ns |   413.939 ns |   538.238 ns | 108,679.10 ns | 41.2326 | 41.2326 | 41.2326 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  84,496.33 ns |   449.671 ns |   630.376 ns |  84,716.97 ns |  9.4086 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 247,986.32 ns |   685.866 ns |   915.611 ns | 247,762.98 ns | 60.5159 | 27.7778 |       - |  527232 B |
| AllTypes_ProtobufDecodeFresh   |  89,295.27 ns |   312.864 ns |   438.592 ns |  89,232.65 ns | 61.0795 | 30.1847 |       - |  527232 B |
