```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean           | Error          | StdDev         | Median         | Gen0    | Gen1    | Gen2    | Allocated |
|------------------------------- |---------------:|---------------:|---------------:|---------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode            |  98,163.605 ns |    728.1243 ns |    996.6648 ns |  97,943.137 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |      80.191 ns |      1.6626 ns |      2.1619 ns |      79.955 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 239,304.146 ns |  4,440.6688 ns |  5,928.1658 ns | 237,208.648 ns | 46.6418 | 16.7910 |       - |  394952 B |
| ValueTypes_JSONDecode          |     289.602 ns |      2.7743 ns |      3.7976 ns |     289.085 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  39,628.967 ns |    893.3014 ns |  1,281.1462 ns |  39,062.681 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |       6.884 ns |      0.2899 ns |      0.3969 ns |       6.742 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        |  83,426.462 ns |  3,303.3632 ns |  4,630.8543 ns |  80,977.895 ns | 47.1154 |  1.2821 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      18.602 ns |      0.9203 ns |      1.2598 ns |      18.415 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 114,003.554 ns |  3,448.9761 ns |  5,055.4649 ns | 111,448.082 ns | 41.3732 | 41.3732 | 41.3732 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  42,699.409 ns |    344.7574 ns |    460.2413 ns |  42,452.743 ns |  9.5109 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 261,203.811 ns | 10,889.6310 ns | 14,905.8510 ns | 252,975.436 ns | 60.4839 | 28.2258 |       - |  527232 B |
| AllTypes_ProtobufDecodeFresh   |  90,151.491 ns |    889.0368 ns |  1,216.9237 ns |  89,611.972 ns | 60.7143 | 28.9286 |       - |  527232 B |
