using System.Buffers;
using BenchmarkDotNet.Attributes;
using BenchCs.Common;
using BenchCs.LightProto;
using LightProto;
using LP = LightProto;

namespace BenchCs.Libraries.LightProto;

/// <summary>
/// LightProto: a protobuf-net–compatible library whose serializers are emitted by a Roslyn
/// source generator (no runtime reflection/IL emit), positioned as the high-performance /
/// AOT option — the closest .NET analogue of vtprotobuf/fastpb in the Go suite.
/// Contracts in <c>gen/lightproto/bench.g.cs</c> are produced by <c>lightproto-gen</c> from
/// <c>../proto/bench.proto</c>.
/// Encode: <c>Serializer.Serialize(IBufferWriter)</c> into a reused <see cref="ArrayBufferWriter{T}"/>.
/// Decode: <c>Serializer.Deserialize&lt;T&gt;(ReadOnlySpan&lt;byte&gt;)</c> into a new object.
/// </summary>
[Config(typeof(BenchConfig))]
public class LightProtoBenchmarks : ILibraryBenchmarks
{
    private AllTypes _all;
    private ValueTypes _values;
    private ArrayBufferWriter<byte> _out;
    private MemoryStream _ms;

    [GlobalSetup]
    public void Setup()
    {
        _all = LP.Serializer.Deserialize<AllTypes>(Payloads.AllTypesPb.AsSpan());
        _values = LP.Serializer.Deserialize<ValueTypes>(Payloads.ValueTypesPb.AsSpan());
        _out = new ArrayBufferWriter<byte>(256 * 1024);
        _ms = new MemoryStream(256 * 1024);
    }

    [Benchmark]
    public int AllTypes_ProtobufEncode()
    {
        _out.ResetWrittenCount();
        LP.Serializer.Serialize(_out, _all);
        return _out.WrittenCount;
    }

    [Benchmark]
    public int ValueTypes_ProtobufEncode()
    {
        _out.ResetWrittenCount();
        LP.Serializer.Serialize(_out, _values);
        return _out.WrittenCount;
    }

    [Benchmark]
    public AllTypes AllTypes_ProtobufDecode() => LP.Serializer.Deserialize<AllTypes>(Payloads.AllTypesPb.AsSpan());

    [Benchmark]
    public ValueTypes ValueTypes_ProtobufDecode() => LP.Serializer.Deserialize<ValueTypes>(Payloads.ValueTypesPb.AsSpan());

    // Appendix: Stream API (reused MemoryStream).
    [Benchmark]
    public long AllTypes_ProtobufEncodeStream()
    {
        _ms.Position = 0;
        _ms.SetLength(0);
        LP.Serializer.Serialize(_ms, _all);
        return _ms.Length;
    }

    // Appendix: allocating API.
    [Benchmark]
    public byte[] AllTypes_ProtobufEncodeToArray() => _all.ToByteArray();

    public static void Verify()
    {
        var b = new LightProtoBenchmarks();
        b.Setup();
        ProtobufCheck.Run(
            () => { b.AllTypes_ProtobufEncode(); return b._out.WrittenMemory.ToArray(); },
            () => { b.ValueTypes_ProtobufEncode(); return b._out.WrittenMemory.ToArray(); },
            () => { var o = new ArrayBufferWriter<byte>(); LP.Serializer.Serialize(o, b.AllTypes_ProtobufDecode()); return o.WrittenMemory.ToArray(); },
            () => { var o = new ArrayBufferWriter<byte>(); LP.Serializer.Serialize(o, b.ValueTypes_ProtobufDecode()); return o.WrittenMemory.ToArray(); });
        GoogleProtobufBenchmarks_Check(b.AllTypes_ProtobufEncodeToArray());
        var n = (int)b.AllTypes_ProtobufEncodeStream();
        GoogleProtobufBenchmarks_Check(b._ms.GetBuffer().AsSpan(0, n).ToArray());
    }

    private static void GoogleProtobufBenchmarks_Check(byte[] data)
        => BenchCs.Libraries.GoogleProtobuf.GoogleProtobufBenchmarks.CheckProtobufEqual<BenchCs.GoogleProtobuf.AllTypes>(
            data, Payloads.AllTypesPb, "AllTypes protobuf ToByteArray");
}
