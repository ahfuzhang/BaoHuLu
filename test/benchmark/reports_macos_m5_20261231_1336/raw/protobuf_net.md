```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                              | Mean          | Error        | StdDev       | Gen0    | Gen1    | Allocated |
|------------------------------------ |--------------:|-------------:|-------------:|--------:|--------:|----------:|
| AllTypes_ProtobufEncode             | 112,908.48 ns |   507.684 ns |   694.923 ns |       - |       - |    1720 B |
| ValueTypes_ProtobufEncode           |      92.41 ns |     3.629 ns |     5.204 ns |       - |       - |         - |
| AllTypes_ProtobufDecode             | 195,883.43 ns | 4,151.886 ns | 5,683.149 ns | 60.9756 | 22.1037 |  523816 B |
| ValueTypes_ProtobufDecode           |     117.12 ns |     0.852 ns |     1.108 ns |  0.0123 |       - |     104 B |
| AllTypes_ProtobufEncodeBufferWriter | 230,433.00 ns | 4,860.842 ns | 6,971.275 ns |  3.5939 |       - |   31320 B |
