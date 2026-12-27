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
| AllTypes_JSONEncode            |  91,007.604 ns |    446.6670 ns |    611.4029 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |      75.473 ns |      2.7846 ns |      4.1679 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 121,154.105 ns |  2,613.5058 ns |  3,663.7705 ns | 41.6667 | 10.4167 |       - |  370040 B |
| ValueTypes_JSONDecode          |     114.891 ns |      1.7093 ns |      2.5055 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  35,933.902 ns |    263.3601 ns |    360.4902 ns |       - |       - |       - |       2 B |
| ValueTypes_ProtobufEncode      |       6.333 ns |      0.0233 ns |      0.0303 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        |  76,972.830 ns |    633.8001 ns |    908.9772 ns | 47.1814 |  1.2255 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      16.371 ns |      0.2219 ns |      0.3322 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 112,661.684 ns |  3,136.2225 ns |  4,597.0346 ns | 41.5112 | 41.5112 | 41.5112 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  42,714.524 ns |  1,607.6754 ns |  2,305.6803 ns |  9.5766 |       - |       - |   80866 B |
| AllTypes_JSONDecodeFresh       | 169,190.672 ns | 34,032.3732 ns | 48,808.2168 ns | 59.4363 |  1.2255 |       - |  502320 B |
| AllTypes_ProtobufDecodeFresh   |  95,813.232 ns |  2,089.1262 ns |  2,928.6634 ns | 59.4880 | 29.3675 |       - |  527232 B |
