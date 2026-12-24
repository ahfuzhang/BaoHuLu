```

BenchmarkDotNet v0.15.8, Linux Ubuntu 24.04.3 LTS (Noble Numbat)
Intel Core Ultra 7 265KF 0.80GHz, 1 CPU, 20 logical and 20 physical cores
.NET SDK 10.0.400
  [Host]     : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3
  Job-AOAOQD : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                              | Mean         | Error        | StdDev       | Gen0    | Gen1    | Allocated |
|------------------------------------ |-------------:|-------------:|-------------:|--------:|--------:|----------:|
| AllTypes_ProtobufEncode             | 139,841.2 ns |  1,225.26 ns |  1,795.98 ns |       - |       - |    1720 B |
| ValueTypes_ProtobufEncode           |     116.8 ns |      1.55 ns |      2.32 ns |       - |       - |         - |
| AllTypes_ProtobufDecode             | 271,827.5 ns | 17,315.48 ns | 25,916.99 ns | 32.8390 | 19.0678 |  523816 B |
| ValueTypes_ProtobufDecode           |     193.0 ns |      9.66 ns |     14.45 ns |  0.0060 |       - |     104 B |
| AllTypes_ProtobufEncodeBufferWriter | 296,623.9 ns |  2,736.57 ns |  3,924.70 ns |  1.1751 |       - |   31320 B |
