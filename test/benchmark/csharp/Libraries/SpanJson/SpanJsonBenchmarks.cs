using System.Buffers;
using BenchmarkDotNet.Attributes;
using BenchCs.Common;
using BenchCs.Models;
using SpanJson.Resolvers;
using SJ = SpanJson;

namespace BenchCs.Libraries.SpanJson;

/// <summary>Original-case names, nulls skipped, enums as integers, byte[] as base64.</summary>
public sealed class BenchSpanJsonResolver<TSymbol> : ResolverBase<TSymbol, BenchSpanJsonResolver<TSymbol>>
    where TSymbol : struct
{
    public BenchSpanJsonResolver() : base(new SpanJsonOptions
    {
        NullOption = NullOptions.ExcludeNulls,
        NamingConvention = NamingConventions.OriginalCase,
        EnumOption = EnumOptions.Integer,
        ByteArrayOption = ByteArrayOptions.Base64,
    })
    {
    }
}

/// <summary>
/// SpanJson: a UTF-8/UTF-16 JSON serializer built on Span&lt;T&gt; that generates
/// specialised (expression-compiled) formatters per type at runtime.
/// Encode: <c>SerializeToArrayPool</c> (pooled buffer, returned after each op — the
/// library's zero-allocation API). Decode: <c>Deserialize&lt;T&gt;(ReadOnlySpan&lt;byte&gt;)</c>.
/// </summary>
[Config(typeof(BenchConfig))]
public class SpanJsonBenchmarks : ILibraryBenchmarks
{
    private JsonAllTypes _all;
    private JsonValueTypes _values;

    [GlobalSetup]
    public void Setup()
    {
        _all = JsonModelCheck.NewAllTypes();
        _values = JsonModelCheck.NewValueTypes();
    }

    private static int Encode<T>(T value)
    {
        var seg = SJ.JsonSerializer.Generic.Utf8.SerializeToArrayPool<T, BenchSpanJsonResolver<byte>>(value);
        var n = seg.Count;
        ArrayPool<byte>.Shared.Return(seg.Array!);
        return n;
    }

    private static byte[] EncodeToArray<T>(T value)
        => SJ.JsonSerializer.Generic.Utf8.Serialize<T, BenchSpanJsonResolver<byte>>(value);

    [Benchmark]
    public int AllTypes_JSONEncode() => Encode(_all);

    [Benchmark]
    public int ValueTypes_JSONEncode() => Encode(_values);

    [Benchmark]
    public JsonAllTypes AllTypes_JSONDecode()
        => SJ.JsonSerializer.Generic.Utf8.Deserialize<JsonAllTypes, BenchSpanJsonResolver<byte>>(Payloads.AllTypesJson.AsSpan());

    [Benchmark]
    public JsonValueTypes ValueTypes_JSONDecode()
        => SJ.JsonSerializer.Generic.Utf8.Deserialize<JsonValueTypes, BenchSpanJsonResolver<byte>>(Payloads.ValueTypesJson.AsSpan());

    [Benchmark]
    public byte[] AllTypes_JSONEncodeToArray() => EncodeToArray(_all);

    public static void Verify()
    {
        var b = new SpanJsonBenchmarks();
        b.Setup();
        Check.True(b.AllTypes_JSONEncode() == EncodeToArray(b._all).Length, "pooled/array encode length differs");
        JsonModelCheck.Run(
            () => EncodeToArray(b._all),
            () => EncodeToArray(b._values),
            b.AllTypes_JSONDecode,
            b.ValueTypes_JSONDecode);
    }
}
