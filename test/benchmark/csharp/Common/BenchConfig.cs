using BenchmarkDotNet.Configs;
using BenchmarkDotNet.Diagnosers;
using BenchmarkDotNet.Exporters.Json;

namespace BenchCs.Common;

/// <summary>
/// Shared BenchmarkDotNet configuration: memory diagnoser (B/op, GC counts) and
/// the full JSON exporter consumed by <c>scripts/bench_report.py</c>. The job
/// (warmup / iteration counts) is supplied on the command line by the script.
/// </summary>
public sealed class BenchConfig : ManualConfig
{
    public BenchConfig()
    {
        AddDiagnoser(MemoryDiagnoser.Default);
        AddExporter(JsonExporter.Full);
    }
}

/// <summary>
/// Every library directory contains one <c>*Benchmarks</c> class. Method names follow
/// the Go suite: <c>{AllTypes|ValueTypes}_{JSON|Protobuf}{Encode|Decode}</c> for the
/// 8 core dimensions, with optional suffixes for appendix variants.
/// </summary>
public interface ILibraryBenchmarks
{
    /// <summary>Correctness checks run by <c>dotnet run -c Release -- verify</c>.</summary>
    static abstract void Verify();
}
