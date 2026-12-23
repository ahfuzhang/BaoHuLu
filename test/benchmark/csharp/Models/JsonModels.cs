using System.Runtime.Serialization;
using System.Text.Json.Serialization;
using NJ = Newtonsoft.Json;

namespace BenchCs.Models;

// Plain C# model shared by every reflection / source-generated JSON library
// (System.Text.Json, Newtonsoft.Json, SpanJson, Utf8Json). Property names are
// mapped to the canonical JSON keys produced by BaoHuLu (see
// ../internal/benchdata/data/AllTypes.json):
//   [JsonPropertyName] → System.Text.Json, [NJ.JsonProperty] → Newtonsoft.Json,
//   [DataMember(Name)] → SpanJson / Utf8Json.
// The enum is serialized as its integer value and byte[] as base64 (each library is
// configured accordingly), recursive fields are omitted when null.

public enum JsonStatus
{
    StatusUnspecified = 0,
    StatusActive = 1,
    StatusDisabled = 2,
}

[DataContract]
public sealed class JsonChild
{
    [DataMember(Name = "childid"), JsonPropertyName("childid"), NJ.JsonProperty("childid")]
    public int ChildId { get; set; }

    [DataMember(Name = "ChildName"), JsonPropertyName("ChildName"), NJ.JsonProperty("ChildName")]
    public string ChildName { get; set; }
}

[DataContract]
public sealed class JsonValueTypes
{
    [DataMember(Name = "DoubleValue"), JsonPropertyName("DoubleValue"), NJ.JsonProperty("DoubleValue")]
    public double DoubleValue { get; set; }
    [DataMember(Name = "Int64Value"), JsonPropertyName("Int64Value"), NJ.JsonProperty("Int64Value")]
    public long Int64Value { get; set; }
    [DataMember(Name = "Uint64Value"), JsonPropertyName("Uint64Value"), NJ.JsonProperty("Uint64Value")]
    public ulong Uint64Value { get; set; }
    [DataMember(Name = "Sint64Value"), JsonPropertyName("Sint64Value"), NJ.JsonProperty("Sint64Value")]
    public long Sint64Value { get; set; }
    [DataMember(Name = "Fixed64Value"), JsonPropertyName("Fixed64Value"), NJ.JsonProperty("Fixed64Value")]
    public ulong Fixed64Value { get; set; }
    [DataMember(Name = "Sfixed64Value"), JsonPropertyName("Sfixed64Value"), NJ.JsonProperty("Sfixed64Value")]
    public long Sfixed64Value { get; set; }
    [DataMember(Name = "FloatValue"), JsonPropertyName("FloatValue"), NJ.JsonProperty("FloatValue")]
    public float FloatValue { get; set; }
    [DataMember(Name = "Int32Value"), JsonPropertyName("Int32Value"), NJ.JsonProperty("Int32Value")]
    public int Int32Value { get; set; }
    [DataMember(Name = "Uint32Value"), JsonPropertyName("Uint32Value"), NJ.JsonProperty("Uint32Value")]
    public uint Uint32Value { get; set; }
    [DataMember(Name = "Sint32Value"), JsonPropertyName("Sint32Value"), NJ.JsonProperty("Sint32Value")]
    public int Sint32Value { get; set; }
    [DataMember(Name = "Fixed32Value"), JsonPropertyName("Fixed32Value"), NJ.JsonProperty("Fixed32Value")]
    public uint Fixed32Value { get; set; }
    [DataMember(Name = "Sfixed32Value"), JsonPropertyName("Sfixed32Value"), NJ.JsonProperty("Sfixed32Value")]
    public int Sfixed32Value { get; set; }
    [DataMember(Name = "Status"), JsonPropertyName("Status"), NJ.JsonProperty("Status")]
    public JsonStatus Status { get; set; }
    [DataMember(Name = "BoolValue"), JsonPropertyName("BoolValue"), NJ.JsonProperty("BoolValue")]
    public bool BoolValue { get; set; }
}

[DataContract]
public sealed class JsonAllTypes
{
    [DataMember(Name = "Scores"), JsonPropertyName("Scores"), NJ.JsonProperty("Scores")]
    public Dictionary<string, int> Scores { get; set; }
    [DataMember(Name = "m1"), JsonPropertyName("m1"), NJ.JsonProperty("m1")]
    public Dictionary<int, int> M1 { get; set; }
    [DataMember(Name = "m2"), JsonPropertyName("m2"), NJ.JsonProperty("m2")]
    public Dictionary<long, int> M2 { get; set; }
    [DataMember(Name = "m3"), JsonPropertyName("m3"), NJ.JsonProperty("m3")]
    public Dictionary<uint, int> M3 { get; set; }
    [DataMember(Name = "m4"), JsonPropertyName("m4"), NJ.JsonProperty("m4")]
    public Dictionary<ulong, int> M4 { get; set; }
    [DataMember(Name = "m5"), JsonPropertyName("m5"), NJ.JsonProperty("m5")]
    public Dictionary<int, int> M5 { get; set; }
    [DataMember(Name = "m6"), JsonPropertyName("m6"), NJ.JsonProperty("m6")]
    public Dictionary<long, int> M6 { get; set; }
    [DataMember(Name = "m7"), JsonPropertyName("m7"), NJ.JsonProperty("m7")]
    public Dictionary<uint, int> M7 { get; set; }
    [DataMember(Name = "m8"), JsonPropertyName("m8"), NJ.JsonProperty("m8")]
    public Dictionary<ulong, int> M8 { get; set; }
    [DataMember(Name = "m9"), JsonPropertyName("m9"), NJ.JsonProperty("m9")]
    public Dictionary<int, int> M9 { get; set; }
    [DataMember(Name = "m10"), JsonPropertyName("m10"), NJ.JsonProperty("m10")]
    public Dictionary<long, int> M10 { get; set; }
    [DataMember(Name = "values"), JsonPropertyName("values"), NJ.JsonProperty("values")]
    public Dictionary<string, JsonValueTypes> Values { get; set; }
    [DataMember(Name = "next"), JsonPropertyName("next"), NJ.JsonProperty("next")]
    public JsonAllTypes Next { get; set; }
    [DataMember(Name = "children"), JsonPropertyName("children"), NJ.JsonProperty("children")]
    public Dictionary<ulong, JsonAllTypes> Children { get; set; }
    [DataMember(Name = "m13"), JsonPropertyName("m13"), NJ.JsonProperty("m13")]
    public Dictionary<string, byte[]> M13 { get; set; }
    [DataMember(Name = "m14"), JsonPropertyName("m14"), NJ.JsonProperty("m14")]
    public Dictionary<string, JsonStatus> M14 { get; set; }
    [DataMember(Name = "StringValue"), JsonPropertyName("StringValue"), NJ.JsonProperty("StringValue")]
    public string StringValue { get; set; }
    [DataMember(Name = "BytesValue"), JsonPropertyName("BytesValue"), NJ.JsonProperty("BytesValue")]
    public byte[] BytesValue { get; set; }
    [DataMember(Name = "Child"), JsonPropertyName("Child"), NJ.JsonProperty("Child")]
    public JsonChild Child { get; set; }
    [DataMember(Name = "Numbers"), JsonPropertyName("Numbers"), NJ.JsonProperty("Numbers")]
    public List<int> Numbers { get; set; }
    [DataMember(Name = "Tags"), JsonPropertyName("Tags"), NJ.JsonProperty("Tags")]
    public List<string> Tags { get; set; }
    [DataMember(Name = "DoubleValue"), JsonPropertyName("DoubleValue"), NJ.JsonProperty("DoubleValue")]
    public double DoubleValue { get; set; }
    [DataMember(Name = "Int64Value"), JsonPropertyName("Int64Value"), NJ.JsonProperty("Int64Value")]
    public long Int64Value { get; set; }
    [DataMember(Name = "Uint64Value"), JsonPropertyName("Uint64Value"), NJ.JsonProperty("Uint64Value")]
    public ulong Uint64Value { get; set; }
    [DataMember(Name = "Sint64Value"), JsonPropertyName("Sint64Value"), NJ.JsonProperty("Sint64Value")]
    public long Sint64Value { get; set; }
    [DataMember(Name = "Fixed64Value"), JsonPropertyName("Fixed64Value"), NJ.JsonProperty("Fixed64Value")]
    public ulong Fixed64Value { get; set; }
    [DataMember(Name = "Sfixed64Value"), JsonPropertyName("Sfixed64Value"), NJ.JsonProperty("Sfixed64Value")]
    public long Sfixed64Value { get; set; }
    [DataMember(Name = "FloatValue"), JsonPropertyName("FloatValue"), NJ.JsonProperty("FloatValue")]
    public float FloatValue { get; set; }
    [DataMember(Name = "Int32Value"), JsonPropertyName("Int32Value"), NJ.JsonProperty("Int32Value")]
    public int Int32Value { get; set; }
    [DataMember(Name = "Uint32Value"), JsonPropertyName("Uint32Value"), NJ.JsonProperty("Uint32Value")]
    public uint Uint32Value { get; set; }
    [DataMember(Name = "Sint32Value"), JsonPropertyName("Sint32Value"), NJ.JsonProperty("Sint32Value")]
    public int Sint32Value { get; set; }
    [DataMember(Name = "Fixed32Value"), JsonPropertyName("Fixed32Value"), NJ.JsonProperty("Fixed32Value")]
    public uint Fixed32Value { get; set; }
    [DataMember(Name = "Sfixed32Value"), JsonPropertyName("Sfixed32Value"), NJ.JsonProperty("Sfixed32Value")]
    public int Sfixed32Value { get; set; }
    [DataMember(Name = "Status"), JsonPropertyName("Status"), NJ.JsonProperty("Status")]
    public JsonStatus Status { get; set; }
    [DataMember(Name = "big_tag"), JsonPropertyName("big_tag"), NJ.JsonProperty("big_tag")]
    public int BigTag { get; set; }
    [DataMember(Name = "BoolValue"), JsonPropertyName("BoolValue"), NJ.JsonProperty("BoolValue")]
    public bool BoolValue { get; set; }
}
