```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                              | Mean          | Error        | StdDev       | Median        | Gen0    | Gen1    | Allocated |
|------------------------------------ |--------------:|-------------:|-------------:|--------------:|--------:|--------:|----------:|
| AllTypes_ProtobufEncode             | 106,655.23 ns |   718.294 ns | 1,075.108 ns | 106,864.30 ns |       - |       - |    1720 B |
| ValueTypes_ProtobufEncode           |      84.45 ns |     1.071 ns |     1.604 ns |      83.42 ns |       - |       - |         - |
| AllTypes_ProtobufDecode             | 174,811.07 ns |   521.317 ns |   730.814 ns | 174,999.22 ns | 61.8056 | 22.9167 |  523816 B |
| ValueTypes_ProtobufDecode           |     120.86 ns |     7.942 ns |    11.887 ns |     113.84 ns |  0.0120 |       - |     104 B |
| AllTypes_ProtobufEncodeBufferWriter | 214,621.92 ns | 2,133.890 ns | 3,193.906 ns | 215,559.57 ns |  3.4247 |       - |   31320 B |
