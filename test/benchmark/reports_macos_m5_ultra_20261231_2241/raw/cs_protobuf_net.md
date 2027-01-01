```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                              | Mean          | Error      | StdDev       | Gen0    | Gen1    | Allocated |
|------------------------------------ |--------------:|-----------:|-------------:|--------:|--------:|----------:|
| AllTypes_ProtobufEncode             | 106,620.58 ns | 380.386 ns |   569.344 ns |       - |       - |    1720 B |
| ValueTypes_ProtobufEncode           |      84.40 ns |   0.780 ns |     1.168 ns |       - |       - |         - |
| AllTypes_ProtobufDecode             | 173,903.66 ns | 547.311 ns |   784.938 ns | 61.7978 | 23.1742 |  523816 B |
| ValueTypes_ProtobufDecode           |     112.55 ns |   0.363 ns |     0.543 ns |  0.0122 |       - |     104 B |
| AllTypes_ProtobufEncodeBufferWriter | 208,730.85 ns | 985.123 ns | 1,443.981 ns |  3.3333 |       - |   31320 B |
