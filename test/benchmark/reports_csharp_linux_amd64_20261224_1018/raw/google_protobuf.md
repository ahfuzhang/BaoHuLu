```

BenchmarkDotNet v0.15.8, Linux Ubuntu 24.04.3 LTS (Noble Numbat)
Intel Core Ultra 7 265KF 3.17GHz, 1 CPU, 20 logical and 20 physical cores
.NET SDK 10.0.400
  [Host]     : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3
  Job-AOAOQD : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean            | Error         | StdDev        | Median          | Gen0     | Gen1    | Gen2    | Allocated |
|------------------------------- |----------------:|--------------:|--------------:|----------------:|---------:|--------:|--------:|----------:|
| AllTypes_JSONEncode            |   716,047.22 ns | 22,921.480 ns | 32,873.304 ns |   736,926.13 ns |  31.2500 |       - |       - |  503560 B |
| ValueTypes_JSONEncode          |     1,287.55 ns |     26.189 ns |     37.559 ns |     1,270.25 ns |   0.0370 |       - |       - |     584 B |
| AllTypes_JSONDecode            | 1,330,541.13 ns | 10,004.338 ns | 14,347.924 ns | 1,330,536.19 ns | 145.8333 | 41.6667 |       - | 2576845 B |
| ValueTypes_JSONDecode          |     2,093.17 ns |     18.496 ns |     27.683 ns |     2,095.11 ns |   0.4041 |       - |       - |    6360 B |
| AllTypes_ProtobufEncode        |   128,228.29 ns |    238.898 ns |    350.174 ns |   128,351.48 ns |        - |       - |       - |    2288 B |
| ValueTypes_ProtobufEncode      |        19.93 ns |      0.273 ns |      0.409 ns |        19.97 ns |        - |       - |       - |         - |
| AllTypes_ProtobufDecode        |   215,475.04 ns |  5,806.795 ns |  8,140.316 ns |   211,383.86 ns |  51.5203 | 17.7365 |       - |  810288 B |
| ValueTypes_ProtobufDecode      |        43.57 ns |      2.716 ns |      3.895 ns |        42.43 ns |   0.0066 |       - |       - |     104 B |
| AllTypes_ProtobufEncodeToArray |   134,031.46 ns |    584.499 ns |    856.751 ns |   133,810.86 ns |   4.8077 |  0.5342 |       - |   83096 B |
| AllTypes_JSONEncodeToString    |   760,679.42 ns | 44,479.914 ns | 63,791.769 ns |   783,387.97 ns |  90.6250 | 90.6250 | 90.6250 | 1108987 B |
