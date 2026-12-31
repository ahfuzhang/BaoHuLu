```

BenchmarkDotNet v0.15.8, Linux Ubuntu 24.04.3 LTS (Noble Numbat)
Intel Core Ultra 7 265KF 0.65GHz, 1 CPU, 20 logical and 20 physical cores
.NET SDK 10.0.400
  [Host]     : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3
  Job-QXCLTD : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3

IterationCount=10  IterationTime=250ms  LaunchCount=5  
WarmupCount=5  

```
| Method                         | Mean           | Error          | StdDev         | Median         | P95            | Gen0    | Gen1    | Gen2    | Allocated |
|------------------------------- |---------------:|---------------:|---------------:|---------------:|---------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode            | 156,255.498 ns |    330.4033 ns |    659.8512 ns | 156,444.128 ns | 157,050.823 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |     140.521 ns |      0.4422 ns |      0.8519 ns |     140.437 ns |     142.180 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 186,911.807 ns | 33,894.3769 ns | 68,468.3181 ns | 164,301.339 ns | 401,031.019 ns | 23.0263 |  8.5526 |       - |  370040 B |
| ValueTypes_JSONDecode          |     141.944 ns |      1.7749 ns |      3.4196 ns |     141.345 ns |     147.796 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  54,208.002 ns |     98.9628 ns |    195.3430 ns |  54,210.015 ns |  54,513.921 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |       7.969 ns |      0.0302 ns |      0.0603 ns |       7.972 ns |       8.056 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        | 107,904.102 ns |    308.5666 ns |    616.2408 ns | 107,781.220 ns | 108,989.465 ns | 25.0850 | 11.9048 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      27.069 ns |      0.5075 ns |      1.0018 ns |      27.392 ns |      28.310 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 194,872.201 ns |    377.5318 ns |    727.3756 ns | 195,165.855 ns | 195,764.642 ns | 41.4063 | 41.4063 | 41.4063 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  61,013.531 ns |    360.2794 ns |    711.1564 ns |  60,822.223 ns |  62,671.673 ns |  5.0872 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 217,687.579 ns | 33,516.9902 ns | 66,159.2738 ns | 177,593.390 ns | 368,750.451 ns | 28.4091 |  5.6818 |       - |  502320 B |
| AllTypes_ProtobufDecodeFresh   | 120,458.662 ns |    402.8426 ns |    785.7136 ns | 120,358.859 ns | 121,669.363 ns | 33.6174 | 17.9924 |       - |  527232 B |
