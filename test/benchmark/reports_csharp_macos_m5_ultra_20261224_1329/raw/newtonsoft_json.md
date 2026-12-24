```

BenchmarkDotNet v0.15.8, macOS 27.2.1 (26B131) [Darwin 27.2.0]
Apple M5 Ultra, 1 CPU, 36 logical and 36 physical cores
.NET SDK 10.0.405
  [Host]     : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a
  Job-AOAOQD : .NET 10.0.16 (10.0.16, 10.0.1626.57010), Arm64 RyuJIT armv8.0-a

IterationCount=10  IterationTime=250ms  LaunchCount=3  
WarmupCount=5  

```
| Method                      | Mean         | Error       | StdDev      | Median       | Gen0    | Gen1    | Gen2    | Allocated |
|---------------------------- |-------------:|------------:|------------:|-------------:|--------:|--------:|--------:|----------:|
| AllTypes_JSONEncode         | 255,186.5 ns | 1,375.73 ns | 2,059.13 ns | 256,240.3 ns | 35.0154 |       - |       - |  293712 B |
| ValueTypes_JSONEncode       |     386.1 ns |     2.20 ns |     3.15 ns |     386.6 ns |  0.0981 |       - |       - |     824 B |
| AllTypes_JSONDecode         | 530,986.7 ns | 6,582.59 ns | 9,440.55 ns | 526,041.8 ns | 98.9474 | 33.6842 |       - |  835670 B |
| ValueTypes_JSONDecode       |     981.1 ns |     6.94 ns |     9.95 ns |     978.5 ns |  0.7278 |  0.0078 |       - |    6120 B |
| AllTypes_JSONEncodeToString | 303,927.2 ns | 1,466.59 ns | 2,195.12 ns | 303,951.0 ns | 76.2608 | 76.2608 | 76.2608 |  824542 B |
