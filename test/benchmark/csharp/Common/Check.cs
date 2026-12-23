using System.Text;
using System.Text.Json;

namespace BenchCs.Common;

public sealed class VerifyException(string message) : Exception(message);

/// <summary>Assertion helpers used by the <c>verify</c> command.</summary>
public static class Check
{
    public static void True(bool condition, string message)
    {
        if (!condition) throw new VerifyException(message);
    }

    /// <summary>
    /// Compares two JSON documents semantically: object key order is ignored,
    /// numbers are compared by value and strings after unescaping. This mirrors
    /// <c>internal/benchutil.EqualJSON</c> in the Go suite.
    /// </summary>
    public static void JsonEqual(ReadOnlySpan<byte> actual, ReadOnlySpan<byte> expected, string what)
    {
        using var a = JsonDocument.Parse(actual.ToArray());
        using var e = JsonDocument.Parse(expected.ToArray());
        var diff = Compare(a.RootElement, e.RootElement, "$");
        if (diff != null) throw new VerifyException($"{what}: JSON differs at {diff}");
    }

    public static void JsonEqual(string actual, ReadOnlySpan<byte> expected, string what)
        => JsonEqual(Encoding.UTF8.GetBytes(actual), expected, what);

    private static string Compare(JsonElement a, JsonElement e, string path)
    {
        if (a.ValueKind != e.ValueKind)
        {
            // proto3 JSON allows 64-bit integers as quoted strings ("2") or numbers (2).
            if (IsNumberish(a) && IsNumberish(e))
                return NumberText(a) == NumberText(e) ? null : $"{path}: {a.GetRawText()} != {e.GetRawText()}";
            return $"{path}: kind {a.ValueKind} != {e.ValueKind}";
        }
        switch (a.ValueKind)
        {
            case JsonValueKind.Object:
            {
                var expectedProps = new Dictionary<string, JsonElement>();
                foreach (var p in e.EnumerateObject()) expectedProps[p.Name] = p.Value;
                var seen = 0;
                foreach (var p in a.EnumerateObject())
                {
                    if (!expectedProps.TryGetValue(p.Name, out var ev)) return $"{path}.{p.Name}: unexpected key";
                    var d = Compare(p.Value, ev, $"{path}.{p.Name}");
                    if (d != null) return d;
                    seen++;
                }
                return seen == expectedProps.Count ? null : $"{path}: {expectedProps.Count - seen} key(s) missing";
            }
            case JsonValueKind.Array:
            {
                var al = a.GetArrayLength();
                if (al != e.GetArrayLength()) return $"{path}: array length {al} != {e.GetArrayLength()}";
                for (var i = 0; i < al; i++)
                {
                    var d = Compare(a[i], e[i], $"{path}[{i}]");
                    if (d != null) return d;
                }
                return null;
            }
            case JsonValueKind.String:
                return a.GetString() == e.GetString() ? null : $"{path}: string differs";
            case JsonValueKind.Number:
                if (a.TryGetDecimal(out var ad) && e.TryGetDecimal(out var ed))
                    return ad == ed ? null : $"{path}: {ad} != {ed}";
                return a.GetDouble() == e.GetDouble() ? null : $"{path}: {a.GetRawText()} != {e.GetRawText()}";
            default:
                return null;
        }
    }

    private static bool IsNumberish(JsonElement x)
        => x.ValueKind == JsonValueKind.Number
           || (x.ValueKind == JsonValueKind.String && decimal.TryParse(x.GetString(), System.Globalization.CultureInfo.InvariantCulture, out _));

    private static decimal NumberText(JsonElement x)
        => x.ValueKind == JsonValueKind.Number
            ? x.GetDecimal()
            : decimal.Parse(x.GetString()!, System.Globalization.CultureInfo.InvariantCulture);

    // ── Encoded output sizes (reported next to the canonical payload size) ──
    public static readonly SortedDictionary<string, SortedDictionary<string, int>> Sizes = new();
    public static string CurrentLibrary = "";

    public static void RecordSize(string metric, int bytes)
    {
        if (!Sizes.TryGetValue(CurrentLibrary, out var m)) Sizes[CurrentLibrary] = m = new();
        m[metric] = bytes;
    }
}
