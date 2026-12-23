using System.Text;
using BenchmarkDotNet.Attributes;
using BenchCs.Common;
using BenchCs.Models;
using Newtonsoft.Json;

namespace BenchCs.Libraries.NewtonsoftJson;

/// <summary>
/// Newtonsoft.Json (Json.NET), the most downloaded .NET JSON library. It works on
/// UTF-16 <see cref="TextWriter"/>/<see cref="TextReader"/>, so to produce/consume the same
/// UTF-8 bytes as the other libraries the benchmark goes through a UTF-8
/// <see cref="StreamWriter"/>/<see cref="StreamReader"/>.
/// Encode: one cached <see cref="JsonSerializer"/>, a reused MemoryStream + StreamWriter, and a
/// lightweight <see cref="JsonTextWriter"/> per op (it cannot be reset).
/// Decode: <c>JsonSerializer.Deserialize</c> from a <see cref="JsonTextReader"/> over the UTF-8 bytes.
/// </summary>
[Config(typeof(BenchConfig))]
public class NewtonsoftJsonBenchmarks : ILibraryBenchmarks
{
    private static readonly JsonSerializerSettings Settings = new() { NullValueHandling = NullValueHandling.Ignore };
    private static readonly JsonSerializer Serializer = JsonSerializer.Create(Settings);
    private static readonly UTF8Encoding Utf8NoBom = new(false);

    private JsonAllTypes _all;
    private JsonValueTypes _values;
    private MemoryStream _ms;
    private StreamWriter _sw;

    [GlobalSetup]
    public void Setup()
    {
        _all = JsonModelCheck.NewAllTypes();
        _values = JsonModelCheck.NewValueTypes();
        _ms = new MemoryStream(256 * 1024);
        _sw = new StreamWriter(_ms, Utf8NoBom, 16 * 1024, leaveOpen: true);
    }

    private long Encode(object value)
    {
        _ms.Position = 0;
        using (var jw = new JsonTextWriter(_sw) { CloseOutput = false })
        {
            Serializer.Serialize(jw, value);
        }
        _sw.Flush();
        return _ms.Position;
    }

    private static T Decode<T>(byte[] data)
    {
        using var jr = new JsonTextReader(new StreamReader(new MemoryStream(data, false), Encoding.UTF8));
        return Serializer.Deserialize<T>(jr);
    }

    [Benchmark]
    public long AllTypes_JSONEncode() => Encode(_all);

    [Benchmark]
    public long ValueTypes_JSONEncode() => Encode(_values);

    [Benchmark]
    public JsonAllTypes AllTypes_JSONDecode() => Decode<JsonAllTypes>(Payloads.AllTypesJson);

    [Benchmark]
    public JsonValueTypes ValueTypes_JSONDecode() => Decode<JsonValueTypes>(Payloads.ValueTypesJson);

    // Appendix: the common string-based API (UTF-16 string, no UTF-8 transcoding).
    [Benchmark]
    public string AllTypes_JSONEncodeToString() => JsonConvert.SerializeObject(_all, Settings);

    public static void Verify()
    {
        var b = new NewtonsoftJsonBenchmarks();
        b.Setup();
        JsonModelCheck.Run(
            () => b._ms.GetBuffer().AsMemory(0, (int)b.AllTypes_JSONEncode()).ToArray(),
            () => b._ms.GetBuffer().AsMemory(0, (int)b.ValueTypes_JSONEncode()).ToArray(),
            b.AllTypes_JSONDecode,
            b.ValueTypes_JSONDecode);
    }
}
