using System.Buffers;
using System.Text.Json;
using System.Text.Json.Serialization;
using System.Text.Json.Serialization.Metadata;
using BenchmarkDotNet.Attributes;
using BenchCs.Common;
using BenchCs.Models;

namespace BenchCs.Libraries.SystemTextJsonSourceGen;

/// <summary>Compile-time generated System.Text.Json metadata + serialization fast path.</summary>
[JsonSourceGenerationOptions(DefaultIgnoreCondition = JsonIgnoreCondition.WhenWritingNull)]
[JsonSerializable(typeof(JsonAllTypes))]
[JsonSerializable(typeof(JsonValueTypes))]
public partial class BenchJsonContext : JsonSerializerContext;

/// <summary>
/// System.Text.Json with the source generator (<see cref="BenchJsonContext"/>). Same
/// options, writer reuse and decode pattern as the reflection variant; only the
/// metadata source differs.
/// </summary>
[Config(typeof(BenchConfig))]
public class SystemTextJsonSourceGenBenchmarks : ILibraryBenchmarks
{
    private static readonly BenchJsonContext Context = new(new JsonSerializerOptions
    {
        DefaultIgnoreCondition = JsonIgnoreCondition.WhenWritingNull,
        Encoder = JsonModelCheck.Reference.Encoder,
    });
    private static readonly JsonTypeInfo<JsonAllTypes> AllInfo = Context.JsonAllTypes;
    private static readonly JsonTypeInfo<JsonValueTypes> ValuesInfo = Context.JsonValueTypes;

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
        _writer = new Utf8JsonWriter(_out, new JsonWriterOptions { Encoder = JsonModelCheck.Reference.Encoder, SkipValidation = true });
    }

    [Benchmark]
    public int AllTypes_JSONEncode()
    {
        _out.ResetWrittenCount();
        _writer.Reset(_out);
        JsonSerializer.Serialize(_writer, _all, AllInfo);
        _writer.Flush();
        return _out.WrittenCount;
    }

    [Benchmark]
    public int ValueTypes_JSONEncode()
    {
        _out.ResetWrittenCount();
        _writer.Reset(_out);
        JsonSerializer.Serialize(_writer, _values, ValuesInfo);
        _writer.Flush();
        return _out.WrittenCount;
    }

    [Benchmark]
    public JsonAllTypes AllTypes_JSONDecode() => JsonSerializer.Deserialize(Payloads.AllTypesJson.AsSpan(), AllInfo);

    [Benchmark]
    public JsonValueTypes ValueTypes_JSONDecode() => JsonSerializer.Deserialize(Payloads.ValueTypesJson.AsSpan(), ValuesInfo);

    [Benchmark]
    public byte[] AllTypes_JSONEncodeToArray() => JsonSerializer.SerializeToUtf8Bytes(_all, AllInfo);

    public static void Verify()
    {
        var b = new SystemTextJsonSourceGenBenchmarks();
        b.Setup();
        JsonModelCheck.Run(
            () => { b.AllTypes_JSONEncode(); return b._out.WrittenMemory.ToArray(); },
            () => { b.ValueTypes_JSONEncode(); return b._out.WrittenMemory.ToArray(); },
            b.AllTypes_JSONDecode,
            b.ValueTypes_JSONDecode);
    }
}
