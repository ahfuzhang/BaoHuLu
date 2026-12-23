using System.Reflection;

namespace BenchCs.Common;

/// <summary>
/// Canonical payloads shared with the Go suite. The files under
/// <c>../internal/benchdata/data/</c> are embedded as resources (the C# analogue of
/// <c>go:embed</c>), so every library decodes exactly the same bytes and every
/// MB/s number uses the same payload sizes as the Go reports.
/// </summary>
public static class Payloads
{
    public static readonly byte[] AllTypesJson = Load("AllTypes.json");
    public static readonly byte[] ValueTypesJson = Load("ValueTypes.json");
    public static readonly byte[] AllTypesPb = Load("AllTypes.pb");
    public static readonly byte[] ValueTypesPb = Load("ValueTypes.pb");

    private static byte[] Load(string name)
    {
        using var stream = Assembly.GetExecutingAssembly().GetManifestResourceStream(name)
            ?? throw new InvalidOperationException($"embedded payload {name} not found");
        using var ms = new MemoryStream();
        stream.CopyTo(ms);
        return ms.ToArray();
    }
}
