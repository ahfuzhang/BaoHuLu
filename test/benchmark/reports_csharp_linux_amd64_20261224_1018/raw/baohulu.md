```

BenchmarkDotNet v0.15.8, Linux Ubuntu 24.04.3 LTS (Noble Numbat)
Intel Core Ultra 7 265KF 0.80GHz, 1 CPU, 20 logical and 20 physical cores
.NET SDK 10.0.400
  [Host]     : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3
  Job-AOAOQD : .NET 10.0.11 (10.0.11, 10.0.1126.37416), X64 RyuJIT x86-64-v3

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean           | Error         | StdDev        | Median         | Gen0    | Gen1    | Gen2    | Allocated |
|------------------------------- |---------------:|--------------:|--------------:|---------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode            | 156,463.543 ns |   545.7728 ns |   816.8870 ns | 156,219.388 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |     141.841 ns |     1.0631 ns |     1.5582 ns |     142.555 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 301,617.473 ns | 1,758.1633 ns | 2,577.0931 ns | 301,298.627 ns | 24.0385 | 10.8173 |       - |  394952 B |
| ValueTypes_JSONDecode          |     338.595 ns |     3.2173 ns |     4.6141 ns |     337.390 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  54,372.895 ns |   168.8375 ns |   236.6866 ns |  54,319.059 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |       7.818 ns |     0.0742 ns |     0.1111 ns |       7.842 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        | 117,403.104 ns | 5,388.0062 ns | 8,064.5147 ns | 114,564.434 ns | 25.0000 | 12.0690 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      29.562 ns |     1.9328 ns |     2.8929 ns |      30.150 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 199,080.918 ns | 5,458.2951 ns | 7,828.1244 ns | 195,118.971 ns | 41.4063 | 41.4063 | 41.4063 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  63,562.485 ns | 1,657.3738 ns | 2,480.6792 ns |  62,540.852 ns |  4.9274 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 316,178.896 ns | 3,474.7157 ns | 5,093.1936 ns | 314,828.607 ns | 31.2500 | 11.7188 |       - |  527232 B |
| AllTypes_ProtobufDecodeFresh   | 141,670.731 ns | 4,188.6646 ns | 6,139.6908 ns | 144,908.253 ns | 33.4052 | 17.2414 |       - |  527232 B |
