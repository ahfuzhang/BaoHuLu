```

BenchmarkDotNet v0.15.8, Linux Ubuntu 24.04.3 LTS (Noble Numbat)
Intel Core Ultra 7 265KF 0.80GHz, 1 CPU, 20 logical and 20 physical cores
.NET SDK 10.0.400
  [Host]     : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3
  Job-QXCLTD : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3

IterationCount=10  IterationTime=250ms  LaunchCount=5  
WarmupCount=5  

```
| Method                         | Mean           | Error          | StdDev         | Median         | Gen0    | Gen1    | Gen2    | Allocated |
|------------------------------- |---------------:|---------------:|---------------:|---------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode            | 156,610.576 ns |    473.1487 ns |    933.9495 ns | 156,455.072 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |     143.076 ns |      1.3283 ns |      2.5907 ns |     143.212 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 163,910.821 ns |    621.9061 ns |  1,256.2810 ns | 163,936.501 ns | 23.1959 |  8.3763 |       - |  370040 B |
| ValueTypes_JSONDecode          |     140.052 ns |      1.1989 ns |      2.2810 ns |     139.655 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  54,295.311 ns |    109.7362 ns |    216.6086 ns |  54,305.159 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |       7.951 ns |      0.0448 ns |      0.0905 ns |       7.925 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        | 107,107.988 ns |    339.8417 ns |    670.8145 ns | 107,284.363 ns | 24.8288 | 11.9863 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      27.136 ns |      0.4363 ns |      0.8613 ns |      27.402 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 195,012.543 ns |    350.2156 ns |    674.7467 ns | 195,027.365 ns | 41.4063 | 41.4063 | 41.4063 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  60,820.527 ns |    163.1516 ns |    318.2146 ns |  60,739.945 ns |  5.0872 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 243,408.811 ns | 44,374.7690 ns | 89,639.2288 ns | 198,700.023 ns | 31.2500 | 10.4167 |       - |  502320 B |
| AllTypes_ProtobufDecodeFresh   | 120,058.409 ns |    787.6574 ns |  1,591.1069 ns | 119,913.871 ns | 33.6174 | 17.9924 |       - |  527232 B |
