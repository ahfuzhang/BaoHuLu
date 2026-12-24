```

BenchmarkDotNet v0.15.8, Linux Ubuntu 24.04.3 LTS (Noble Numbat)
Intel Core Ultra 7 265KF 1.59GHz, 1 CPU, 20 logical and 20 physical cores
.NET SDK 10.0.400
  [Host]     : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3
  Job-AOAOQD : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean          | Error        | StdDev       | Gen0    | Gen1    | Allocated |
|------------------------------- |--------------:|-------------:|-------------:|--------:|--------:|----------:|
| AllTypes_ProtobufEncode        | 114,726.01 ns |   555.989 ns |   832.178 ns |       - |       - |    4520 B |
| ValueTypes_ProtobufEncode      |      20.78 ns |     0.159 ns |     0.237 ns |       - |       - |         - |
| AllTypes_ProtobufDecode        | 160,731.93 ns | 3,314.738 ns | 4,858.700 ns | 33.4596 | 14.5202 |  525976 B |
| ValueTypes_ProtobufDecode      |      53.25 ns |     2.761 ns |     4.132 ns |  0.0060 |       - |      96 B |
| AllTypes_ProtobufEncodeStream  | 115,258.75 ns |   606.222 ns |   888.592 ns |       - |       - |    4584 B |
| AllTypes_ProtobufEncodeToArray | 152,029.85 ns |   795.411 ns | 1,190.534 ns |  5.3828 |  0.5981 |   87672 B |
