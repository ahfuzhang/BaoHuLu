```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                              | Mean          | Error        | StdDev        | Gen0    | Gen1    | Allocated |
|------------------------------------ |--------------:|-------------:|--------------:|--------:|--------:|----------:|
| AllTypes_ProtobufEncode             | 106,983.29 ns |   583.133 ns |    854.749 ns |       - |       - |    1720 B |
| ValueTypes_ProtobufEncode           |      87.68 ns |     0.854 ns |      1.278 ns |       - |       - |         - |
| AllTypes_ProtobufDecode             | 186,144.01 ns | 7,277.416 ns | 10,892.495 ns | 62.5000 | 24.0385 |  523816 B |
| ValueTypes_ProtobufDecode           |     114.07 ns |     0.314 ns |      0.470 ns |  0.0120 |       - |     104 B |
| AllTypes_ProtobufEncodeBufferWriter | 214,188.83 ns |   491.877 ns |    720.987 ns |  3.4247 |       - |   31320 B |
