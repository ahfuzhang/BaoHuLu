using System.Buffers;
using System.Text.Json;
using BenchmarkDotNet.Attributes;
using BenchCs.Common;
using BenchCs.Models;

namespace BenchCs.Libraries.SystemTextJson;

/// <summary>
/// System.Text.Json (in-box with .NET 10), reflection-based metadata.
/// Options: null values skipped, <c>UnsafeRelaxedJsonEscaping</c> (the default encoder would
/// also \u-escape non-ASCII and HTML characters, inflating the output).
/// Encode: a reused <see cref="Utf8JsonWriter"/> over a reused <see cref="ArrayBufferWriter{T}"/>.
/// Decode: <c>JsonSerializer.Deserialize&lt;T&gt;(ReadOnlySpan&lt;byte&gt;)</c> into a new object.
/// </summary>
[Config(typeof(BenchConfig))]
public class SystemTextJsonBenchmarks : ILibraryBenchmarks
{
    private static readonly JsonSerializerOptions Options = new(JsonModelCheck.Reference);

    private JsonAllTypes _all;
    private JsonValueTypes _values;
    private ArrayBufferWriter<byte> _out;
    private Utf8JsonWriter _writer;

    [GlobalSetup]
    public void Setup()
    {
        _all = JsonModelCheck.NewAllTypes();
        _values = JsonModelCheck.NewValueTypes();
        _out = new ArrayBufferWriter<byte>(256 * 1024);
        _writer = new Utf8JsonWriter(_out, new JsonWriterOptions { Encoder = Options.Encoder, SkipValidation = true });
    }

    [Benchmark]
    public int AllTypes_JSONEncode()
    {
        _out.ResetWrittenCount();
        _writer.Reset(_out);
        JsonSerializer.Serialize(_writer, _all, Options);
        _writer.Flush();
        return _out.WrittenCount;
    }

    [Benchmark]
    public int ValueTypes_JSONEncode()
    {
        _out.ResetWrittenCount();
        _writer.Reset(_out);
        JsonSerializer.Serialize(_writer, _values, Options);
        _writer.Flush();
        return _out.WrittenCount;
    }

    [Benchmark]
    public JsonAllTypes AllTypes_JSONDecode() => JsonSerializer.Deserialize<JsonAllTypes>(Payloads.AllTypesJson.AsSpan(), Options);

    [Benchmark]
    public JsonValueTypes ValueTypes_JSONDecode() => JsonSerializer.Deserialize<JsonValueTypes>(Payloads.ValueTypesJson.AsSpan(), Options);

    // Appendix: allocating API.
    [Benchmark]
    public byte[] AllTypes_JSONEncodeToArray() => JsonSerializer.SerializeToUtf8Bytes(_all, Options);

    public static void Verify()
    {
        var b = new SystemTextJsonBenchmarks();
        b.Setup();
        JsonModelCheck.Run(
            () => { b.AllTypes_JSONEncode(); return b._out.WrittenMemory.ToArray(); },
            () => { b.ValueTypes_JSONEncode(); return b._out.WrittenMemory.ToArray(); },
            b.AllTypes_JSONDecode,
            b.ValueTypes_JSONDecode);
    }
}
