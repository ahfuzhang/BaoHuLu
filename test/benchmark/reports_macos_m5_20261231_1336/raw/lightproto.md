```

BenchmarkDotNet v0.15.8, macOS 27.0.1 (26A434) [Darwin 27.0.0]
Apple M5, 1 CPU, 10 logical and 10 physical cores
.NET SDK 10.0.404
  [Host]     : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.15 (10.0.15, 10.0.1526.53008), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                         | Mean          | Error        | StdDev       | Median        | Gen0    | Gen1    | Allocated |
|------------------------------- |--------------:|-------------:|-------------:|--------------:|--------:|--------:|----------:|
| AllTypes_ProtobufEncode        | 120,028.38 ns | 1,593.341 ns | 2,127.064 ns | 118,635.42 ns |  0.4921 |       - |    4520 B |
| ValueTypes_ProtobufEncode      |      24.32 ns |     0.578 ns |     0.772 ns |      24.47 ns |       - |       - |         - |
| AllTypes_ProtobufDecode        | 125,256.69 ns | 1,048.562 ns | 1,399.800 ns | 124,654.64 ns | 62.5000 | 18.3532 |  525976 B |
| ValueTypes_ProtobufDecode      |      44.37 ns |     1.165 ns |     1.595 ns |      44.53 ns |  0.0114 |       - |      96 B |
| AllTypes_ProtobufEncodeStream  | 122,764.49 ns | 2,912.917 ns | 4,177.619 ns | 121,666.76 ns |  0.4771 |       - |    4584 B |
| AllTypes_ProtobufEncodeToArray | 146,128.98 ns | 2,624.185 ns | 3,503.212 ns | 146,597.86 ns | 10.3211 |  1.1468 |   87672 B |
