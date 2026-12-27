```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean           | Error          | StdDev         | Median         | Gen0    | Gen1    | Gen2    | Allocated |
|------------------------------- |---------------:|---------------:|---------------:|---------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode            |  96,418.577 ns |    720.1886 ns |    985.8024 ns |  96,486.055 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |      78.970 ns |      0.5018 ns |      0.7034 ns |      78.813 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 127,936.102 ns |    355.5561 ns |    498.4401 ns | 127,891.515 ns | 44.2073 | 13.7195 |       - |  370040 B |
| ValueTypes_JSONDecode          |     122.795 ns |      0.7101 ns |      0.9954 ns |     122.594 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  38,725.630 ns |    719.4739 ns |  1,008.6020 ns |  38,394.477 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |       6.788 ns |      0.1386 ns |      0.1897 ns |       6.917 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        |  79,833.479 ns |    406.1371 ns |    555.9251 ns |  79,709.888 ns | 46.9543 |  1.2690 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      17.014 ns |      0.0875 ns |      0.1198 ns |      17.064 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 109,157.407 ns |    956.2321 ns |  1,308.9014 ns | 108,493.723 ns | 41.5210 | 41.5210 | 41.5210 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  43,690.725 ns |    226.9718 ns |    318.1828 ns |  43,691.598 ns |  9.4538 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 146,721.748 ns | 20,233.1701 ns | 29,017.8104 ns | 133,731.459 ns | 59.8291 |  1.0684 |       - |  502320 B |
| AllTypes_ProtobufDecodeFresh   |  89,239.467 ns |    942.2772 ns |  1,381.1779 ns |  88,825.938 ns | 59.6429 | 29.2857 |       - |  527232 B |
