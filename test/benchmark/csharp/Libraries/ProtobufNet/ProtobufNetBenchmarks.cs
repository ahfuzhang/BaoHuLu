using System.Buffers;
using BenchmarkDotNet.Attributes;
using BenchCs.Common;
using BenchCs.ProtobufNet;
using BenchCs.Libraries.GoogleProtobuf;
using ProtoBuf;

namespace BenchCs.Libraries.ProtobufNet;

/// <summary>
/// protobuf-net v3 (the most popular code-first protobuf library for .NET). Types are
/// generated from <c>proto/bench_pbnet.proto</c> at build time by protobuf-net.BuildTools
/// (protogen as a source generator); serialization uses protobuf-net's runtime model.
/// Encode (main): the classic <c>Serializer.Serialize(Stream, T)</c> into a reused <see cref="MemoryStream"/> —
/// about 2× faster than the <c>IBufferWriter</c> overload, which has to measure every
/// length-prefixed sub-message before writing it (kept as an appendix variant).
/// Decode: <c>Serializer.Deserialize&lt;T&gt;(ReadOnlySpan&lt;byte&gt;)</c> into a new object.
/// </summary>
[Config(typeof(BenchConfig))]
public class ProtobufNetBenchmarks : ILibraryBenchmarks
{
    private AllTypes _all;
    private ValueTypes _values;
    private ArrayBufferWriter<byte> _out;
    private MemoryStream _ms;

    [GlobalSetup]
    public void Setup()
    {
        _all = Serializer.Deserialize<AllTypes>(Payloads.AllTypesPb.AsSpan());
        _values = Serializer.Deserialize<ValueTypes>(Payloads.ValueTypesPb.AsSpan());
        _out = new ArrayBufferWriter<byte>(256 * 1024);
        _ms = new MemoryStream(256 * 1024);
    }

    [Benchmark]
    public long AllTypes_ProtobufEncode()
    {
        _ms.Position = 0;
        _ms.SetLength(0);
        Serializer.Serialize(_ms, _all);
        return _ms.Length;
    }

    [Benchmark]
    public long ValueTypes_ProtobufEncode()
    {
        _ms.Position = 0;
        _ms.SetLength(0);
        Serializer.Serialize(_ms, _values);
        return _ms.Length;
    }

    [Benchmark]
    public AllTypes AllTypes_ProtobufDecode() => Serializer.Deserialize<AllTypes>(Payloads.AllTypesPb.AsSpan());

    [Benchmark]
    public ValueTypes ValueTypes_ProtobufDecode() => Serializer.Deserialize<ValueTypes>(Payloads.ValueTypesPb.AsSpan());

    // Appendix: IBufferWriter API (reused ArrayBufferWriter).
    [Benchmark]
    public int AllTypes_ProtobufEncodeBufferWriter()
    {
        _out.ResetWrittenCount();
        Serializer.Serialize(_out, _all);
        return _out.WrittenCount;
    }

    public static void Verify()
    {
        var b = new ProtobufNetBenchmarks();
        b.Setup();
        ProtobufCheck.Run(
            () => b._ms.GetBuffer().AsMemory(0, (int)b.AllTypes_ProtobufEncode()).ToArray(),
            () => b._ms.GetBuffer().AsMemory(0, (int)b.ValueTypes_ProtobufEncode()).ToArray(),
            () => { var o = new ArrayBufferWriter<byte>(); Serializer.Serialize(o, b.AllTypes_ProtobufDecode()); return o.WrittenMemory.ToArray(); },
            () => { var o = new ArrayBufferWriter<byte>(); Serializer.Serialize(o, b.ValueTypes_ProtobufDecode()); return o.WrittenMemory.ToArray(); });
        b.AllTypes_ProtobufEncodeBufferWriter();
        GoogleProtobufBenchmarks.CheckProtobufEqual<BenchCs.GoogleProtobuf.AllTypes>(b._out.WrittenSpan, Payloads.AllTypesPb, "AllTypes protobuf IBufferWriter encode");
    }
}
