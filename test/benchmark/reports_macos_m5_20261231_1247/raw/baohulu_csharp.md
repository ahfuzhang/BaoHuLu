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
| AllTypes_JSONEncode            |  96,962.547 ns |   704.4176 ns |   964.2149 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |      83.639 ns |     3.4514 ns |     4.8384 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 132,239.963 ns | 3,752.5423 ns | 5,381.7844 ns | 44.2073 | 13.7195 |       - |  370040 B |
| ValueTypes_JSONDecode          |     124.791 ns |     0.9602 ns |     1.3772 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  39,661.631 ns | 1,112.0435 ns | 1,484.5463 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |       7.064 ns |     0.1910 ns |     0.2739 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        |  86,003.745 ns |   842.7263 ns | 1,125.0155 ns | 47.1311 |  1.3661 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      17.486 ns |     0.3703 ns |     0.5191 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 112,886.825 ns | 4,753.2395 ns | 6,816.9546 ns | 41.5210 | 41.5210 | 41.5210 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  43,574.267 ns |   492.6727 ns |   690.6583 ns |  9.4697 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 135,999.312 ns | 2,730.4561 ns | 4,002.2675 ns | 59.8291 |  1.0684 |       - |  502320 B |
| AllTypes_ProtobufDecodeFresh   |  90,262.479 ns | 2,017.7178 ns | 2,893.7509 ns | 59.3399 | 29.4944 |       - |  527232 B |
