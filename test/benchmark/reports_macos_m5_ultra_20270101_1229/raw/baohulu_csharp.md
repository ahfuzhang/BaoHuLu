```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean           | Error          | StdDev         | Gen0    | Gen1    | Gen2    | Allocated |
|------------------------------- |---------------:|---------------:|---------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode            |  88,766.090 ns |    301.3010 ns |    432.1169 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |      69.824 ns |      0.4068 ns |      0.6089 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 146,634.977 ns | 43,018.4838 ns | 63,055.9409 ns | 44.0341 | 13.2576 |       - |  370040 B |
| ValueTypes_JSONDecode          |     115.453 ns |      0.6749 ns |      0.9892 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  31,950.105 ns |     21.3327 ns |     29.2005 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |       3.153 ns |      0.0042 ns |      0.0058 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        |  75,488.542 ns |    135.7690 ns |    185.8422 ns | 47.1014 |  1.2077 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      15.895 ns |      0.0244 ns |      0.0350 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 104,024.923 ns |    887.5430 ns |  1,328.4328 ns | 41.3907 | 41.3907 | 41.3907 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  37,041.639 ns |    269.5920 ns |    403.5127 ns |  9.5588 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 136,466.832 ns | 21,163.6926 ns | 29,668.5438 ns | 59.9798 |  1.0081 |       - |  502320 B |
| AllTypes_ProtobufDecodeFresh   |  85,769.161 ns |    917.0993 ns |  1,315.2765 ns | 59.4093 | 29.1896 |       - |  527232 B |
