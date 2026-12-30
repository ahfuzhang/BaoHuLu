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
| AllTypes_JSONEncode            | 155,639.476 ns |    246.1591 ns |    491.6063 ns | 155,590.821 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |     141.441 ns |      0.8243 ns |      1.5279 ns |     140.918 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 189,847.996 ns | 32,289.1649 ns | 63,735.6662 ns | 164,093.706 ns | 23.1959 |  8.3763 |       - |  370040 B |
| ValueTypes_JSONDecode          |     142.308 ns |      2.0203 ns |      3.8924 ns |     140.783 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  54,232.491 ns |     97.5424 ns |    192.5393 ns |  54,230.109 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |       7.973 ns |      0.0393 ns |      0.0794 ns |       7.996 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        | 107,816.603 ns |    820.2936 ns |  1,580.4274 ns | 107,894.719 ns | 25.0880 | 11.8838 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      27.295 ns |      0.5356 ns |      1.0697 ns |      27.571 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 196,488.704 ns |    903.4134 ns |  1,762.0386 ns | 196,185.612 ns | 41.1392 | 41.1392 | 41.1392 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  61,307.297 ns |    571.9818 ns |  1,102.0149 ns |  60,878.533 ns |  5.1230 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 209,118.695 ns | 33,847.3552 ns | 65,212.3675 ns | 173,987.611 ns | 31.2500 | 10.4167 |       - |  502320 B |
| AllTypes_ProtobufDecodeFresh   | 119,579.324 ns |    419.0624 ns |    846.5268 ns | 119,614.826 ns | 33.1731 | 17.7885 |       - |  527232 B |
