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
| AllTypes_JSONEncode            |  93,878.484 ns |  1,284.1887 ns |  1,922.1133 ns |  93,016.138 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |      72.231 ns |      1.3189 ns |      1.8915 ns |      71.264 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 135,654.994 ns | 17,998.0527 ns | 26,938.6400 ns | 126,453.941 ns | 44.1468 | 13.3929 |       - |  370040 B |
| ValueTypes_JSONDecode          |     119.275 ns |      1.3420 ns |      1.9246 ns |     119.301 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  37,050.770 ns |    445.4479 ns |    638.8481 ns |  36,913.979 ns |       - |       - |       - |       2 B |
| ValueTypes_ProtobufEncode      |       6.459 ns |      0.0428 ns |      0.0640 ns |       6.454 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        |  80,065.376 ns |    586.1001 ns |    840.5673 ns |  79,797.994 ns | 47.1154 |  1.2821 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      16.291 ns |      0.3001 ns |      0.4108 ns |      16.176 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 105,464.885 ns |  1,461.4379 ns |  2,187.4116 ns | 104,039.463 ns | 41.2037 | 41.2037 | 41.2037 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  41,088.223 ns |    539.1369 ns |    806.9548 ns |  41,228.135 ns |  9.4603 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 176,903.511 ns | 53,752.0346 ns | 77,089.5683 ns | 144,925.934 ns | 58.8235 |  7.3529 |       - |  502320 B |
| AllTypes_ProtobufDecodeFresh   |  88,633.137 ns |  1,073.4521 ns |  1,606.6928 ns |  89,059.268 ns | 60.7143 | 29.2857 |       - |  527236 B |
