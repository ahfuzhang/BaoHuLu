using System.Text.Encodings.Web;
using System.Text.Json;
using System.Text.Json.Serialization;
using BenchCs.Common;

namespace BenchCs.Models;

/// <summary>
/// Reference helpers for the POCO-based JSON libraries. The encode input for every
/// such library is the same object graph, produced once from the canonical JSON by a
/// System.Text.Json reference decoder, so all of them serialize identical data.
/// </summary>
public static class JsonModelCheck
{
    public static readonly JsonSerializerOptions Reference = new()
    {
        DefaultIgnoreCondition = JsonIgnoreCondition.WhenWritingNull,
        Encoder = JavaScriptEncoder.UnsafeRelaxedJsonEscaping,
    };

    public static JsonAllTypes NewAllTypes() => JsonSerializer.Deserialize<JsonAllTypes>(Payloads.AllTypesJson, Reference);
    public static JsonValueTypes NewValueTypes() => JsonSerializer.Deserialize<JsonValueTypes>(Payloads.ValueTypesJson, Reference);

    /// <summary>
    /// Runs the standard checks for one JSON library: encode output must be
    /// semantically equal to the canonical payload, and the decoded object must
    /// re-serialize (with the reference serializer) to the canonical payload.
    /// Decode is run three times to catch state leaking between calls.
    /// </summary>
    public static void Run(
        Func<ReadOnlyMemory<byte>> encodeAll,
        Func<ReadOnlyMemory<byte>> encodeValues,
        Func<JsonAllTypes> decodeAll,
        Func<JsonValueTypes> decodeValues)
    {
        var a = encodeAll();
        Check.JsonEqual(a.Span, Payloads.AllTypesJson, "AllTypes JSON encode");
        Check.RecordSize("AllTypes_JSONEncode", a.Length);
        var v = encodeValues();
        Check.JsonEqual(v.Span, Payloads.ValueTypesJson, "ValueTypes JSON encode");
        Check.RecordSize("ValueTypes_JSONEncode", v.Length);
        for (var i = 0; i < 3; i++)
        {
            Check.JsonEqual(JsonSerializer.SerializeToUtf8Bytes(decodeAll(), Reference), Payloads.AllTypesJson, $"AllTypes JSON decode #{i}");
            Check.JsonEqual(JsonSerializer.SerializeToUtf8Bytes(decodeValues(), Reference), Payloads.ValueTypesJson, $"ValueTypes JSON decode #{i}");
        }
    }
}
