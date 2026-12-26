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
| AllTypes_JSONEncode            |  98,290.748 ns |  1,279.4633 ns |  1,875.4209 ns |  97,381.082 ns |       - |       - |       - |         - |
| ValueTypes_JSONEncode          |      79.004 ns |      1.1856 ns |      1.7004 ns |      79.558 ns |       - |       - |       - |         - |
| AllTypes_JSONDecode            | 136,582.675 ns |  9,437.2257 ns | 13,832.9642 ns | 129,260.950 ns | 43.9050 | 13.4298 |       - |  370040 B |
| ValueTypes_JSONDecode          |     123.725 ns |      1.3812 ns |      1.9809 ns |     123.257 ns |       - |       - |       - |         - |
| AllTypes_ProtobufEncode        |  38,578.373 ns |    239.8958 ns |    328.3722 ns |  38,437.166 ns |       - |       - |       - |         - |
| ValueTypes_ProtobufEncode      |       6.679 ns |      0.1458 ns |      0.1996 ns |       6.549 ns |       - |       - |       - |         - |
| AllTypes_ProtobufDecode        |  79,490.891 ns |    153.8247 ns |    210.5569 ns |  79,418.094 ns | 46.9543 |  1.2690 |       - |  394952 B |
| ValueTypes_ProtobufDecode      |      17.159 ns |      0.2067 ns |      0.2759 ns |      17.343 ns |       - |       - |       - |         - |
| AllTypes_JSONEncodeToArray     | 109,177.362 ns |    172.3840 ns |    235.9612 ns | 109,167.268 ns | 41.5210 | 41.5210 | 41.5210 |  131348 B |
| AllTypes_ProtobufEncodeToArray |  43,907.369 ns |    448.8389 ns |    657.9023 ns |  43,865.940 ns |  9.6020 |       - |       - |   80864 B |
| AllTypes_JSONDecodeFresh       | 143,969.142 ns | 13,325.2510 ns | 18,239.7555 ns | 136,875.249 ns | 59.7826 |  1.0870 |       - |  502320 B |
| AllTypes_ProtobufDecodeFresh   |  94,982.808 ns |  6,430.8748 ns |  9,222.9693 ns |  88,568.694 ns | 60.8108 | 29.1385 |       - |  527232 B |
