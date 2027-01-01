```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean           | Error          | StdDev         | Median         | Gen0    | Gen1    | Gen2    | Allocated |
|------------------------------- |---------------:|---------------:|---------------:|---------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode            |  90,465.541 ns |    551.1958 ns |    825.0039 ns |  89,991.823 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |      70.981 ns |      0.1485 ns |      0.2130 ns |      70.987 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 140,624.797 ns | 40,311.3859 ns | 57,813.3900 ns | 120,861.889 ns | 44.0891 | 13.5659 |       - |  370040 B |
| ValueTypes_JSONDecode          |     115.876 ns |      0.4909 ns |      0.7195 ns |     115.756 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  35,479.227 ns |    236.9635 ns |    347.3381 ns |  35,397.262 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |       6.127 ns |      0.0169 ns |      0.0248 ns |       6.133 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        |  75,707.327 ns |    233.0178 ns |    334.1873 ns |  75,554.832 ns | 47.1014 |  1.2077 |       - |  394956 B |
| ValueTypes_ProtobufDecode      |      16.081 ns |      0.0240 ns |      0.0352 ns |      16.080 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 104,094.501 ns |    213.6925 ns |    292.5047 ns | 104,224.818 ns | 41.3907 | 41.3907 | 41.3907 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  40,914.390 ns |  1,041.3345 ns |  1,558.6206 ns |  40,208.864 ns |  9.4551 |       - |       - |   80866 B |
| AllTypes_JSONDecodeFresh       | 129,669.642 ns |  3,579.9204 ns |  5,134.2153 ns | 126,969.113 ns | 59.0278 |  6.9444 |       - |  502320 B |
| AllTypes_ProtobufDecodeFresh   |  88,152.069 ns |  3,402.4697 ns |  4,879.7208 ns |  85,335.451 ns | 59.4093 | 29.1896 |       - |  527232 B |
