using BenchmarkDotNet.Attributes;
using BenchCs.Common;
using BenchCs.Models;
using Utf8Json.Resolvers;
using U8 = Utf8Json;

namespace BenchCs.Libraries.Utf8Json;

/// <summary>
/// Utf8Json (neuecc): reads/writes UTF-8 directly with IL-emitted formatters and
/// automata-based property matching. The project is archived (last release 2018) but
/// is still widely cited as one of the fastest .NET JSON serializers.
/// Resolver: enums as underlying integers, nulls skipped, original names.
/// Encode: <c>SerializeUnsafe</c> (returns a segment of an internal thread-static buffer:
/// the library's no-allocation API). Decode: <c>Deserialize&lt;T&gt;(byte[])</c>.
/// </summary>
[Config(typeof(BenchConfig))]
public class Utf8JsonBenchmarks : ILibraryBenchmarks
{
    private static readonly U8.IJsonFormatterResolver Resolver = CompositeResolver.Create(
        Array.Empty<U8.IJsonFormatter>(),
        new U8.IJsonFormatterResolver[] { EnumResolver.UnderlyingValue, StandardResolver.ExcludeNull });

    private JsonAllTypes _all;
    private JsonValueTypes _values;

    [GlobalSetup]
    public void Setup()
    {
        _all = JsonModelCheck.NewAllTypes();
        _values = JsonModelCheck.NewValueTypes();
    }

    [Benchmark]
    public int AllTypes_JSONEncode() => U8.JsonSerializer.SerializeUnsafe(_all, Resolver).Count;

    [Benchmark]
    public int ValueTypes_JSONEncode() => U8.JsonSerializer.SerializeUnsafe(_values, Resolver).Count;

    [Benchmark]
    public JsonAllTypes AllTypes_JSONDecode() => U8.JsonSerializer.Deserialize<JsonAllTypes>(Payloads.AllTypesJson, Resolver);

    [Benchmark]
    public JsonValueTypes ValueTypes_JSONDecode() => U8.JsonSerializer.Deserialize<JsonValueTypes>(Payloads.ValueTypesJson, Resolver);

    [Benchmark]
    public byte[] AllTypes_JSONEncodeToArray() => U8.JsonSerializer.Serialize(_all, Resolver);

    public static void Verify()
    {
        var b = new Utf8JsonBenchmarks();
        b.Setup();
        JsonModelCheck.Run(
            () => U8.JsonSerializer.SerializeUnsafe(b._all, Resolver).ToArray(),
            () => U8.JsonSerializer.SerializeUnsafe(b._values, Resolver).ToArray(),
            b.AllTypes_JSONDecode,
            b.ValueTypes_JSONDecode);
    }
}
