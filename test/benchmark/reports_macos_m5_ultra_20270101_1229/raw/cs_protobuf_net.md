```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                              | Mean          | Error        | StdDev       | Gen0    | Gen1    | Allocated |
|------------------------------------ |--------------:|-------------:|-------------:|--------:|--------:|----------:|
| AllTypes_ProtobufEncode             | 106,915.21 ns |   331.259 ns |   475.081 ns |       - |       - |    1720 B |
| ValueTypes_ProtobufEncode           |      85.72 ns |     1.420 ns |     2.125 ns |       - |       - |         - |
| AllTypes_ProtobufDecode             | 173,203.25 ns | 1,141.831 ns | 1,562.952 ns | 61.8056 | 22.9167 |  523816 B |
| ValueTypes_ProtobufDecode           |     112.63 ns |     0.371 ns |     0.555 ns |  0.0124 |       - |     104 B |
| AllTypes_ProtobufEncodeBufferWriter | 210,552.26 ns |   720.802 ns | 1,033.753 ns |  3.3333 |       - |   31320 B |
