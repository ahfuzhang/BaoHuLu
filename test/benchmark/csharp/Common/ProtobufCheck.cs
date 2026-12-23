using BenchCs.Libraries.GoogleProtobuf;

namespace BenchCs.Common;

/// <summary>
/// Standard checks for a protobuf library: encode output parses (with Google.Protobuf)
/// to a message equal to the canonical one, and decode results re-encoded by the same
/// library are equal to the canonical message as well. Run three times.
/// </summary>
public static class ProtobufCheck
{
    public static void Run(
        Func<ReadOnlyMemory<byte>> encodeAll,
        Func<ReadOnlyMemory<byte>> encodeValues,
        Func<ReadOnlyMemory<byte>> decodeAllThenReencode,
        Func<ReadOnlyMemory<byte>> decodeValuesThenReencode)
    {
        var a = encodeAll();
        GoogleProtobufBenchmarks.CheckProtobufEqual<BenchCs.GoogleProtobuf.AllTypes>(a.Span, Payloads.AllTypesPb, "AllTypes protobuf encode");
        Check.RecordSize("AllTypes_ProtobufEncode", a.Length);
        var v = encodeValues();
        GoogleProtobufBenchmarks.CheckProtobufEqual<BenchCs.GoogleProtobuf.ValueTypes>(v.Span, Payloads.ValueTypesPb, "ValueTypes protobuf encode");
        Check.RecordSize("ValueTypes_ProtobufEncode", v.Length);
        for (var i = 0; i < 3; i++)
        {
            GoogleProtobufBenchmarks.CheckProtobufEqual<BenchCs.GoogleProtobuf.AllTypes>(decodeAllThenReencode().Span, Payloads.AllTypesPb, $"AllTypes protobuf decode #{i}");
            GoogleProtobufBenchmarks.CheckProtobufEqual<BenchCs.GoogleProtobuf.ValueTypes>(decodeValuesThenReencode().Span, Payloads.ValueTypesPb, $"ValueTypes protobuf decode #{i}");
        }
    }
}
