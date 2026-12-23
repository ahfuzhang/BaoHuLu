using System.Text;
using BenchCs.Common;
using benchmark;

namespace BenchCs.Libraries.BaoHuLu;

/// <summary>
/// Builds the BaoHuLu encode inputs. Mirrors <c>benchdata.NewAllTypes()</c> /
/// <c>NewValueTypes()</c> in the Go suite field by field.
/// </summary>
public static class BaoHuLuData
{
    public static ValueTypes NewValueTypes() => new()
    {
        DoubleValue = 1.5,
        FloatValue = 1.5f,
        Int32Value = 1,
        Int64Value = 2,
        Uint32Value = 3,
        Uint64Value = 4,
        Sint32Value = -1,
        Sint64Value = -2,
        Fixed32Value = 5,
        Fixed64Value = 6,
        Sfixed32Value = -3,
        Sfixed64Value = -4,
        BoolValue = true,
        Status = (Status)1,
    };

    public static AllTypes NewAllTypesBase()
    {
        const int n = BenchData.MapEntries;
        var w = new AllTypes
        {
            Scores = new Dictionary<string, int>(n),
            M1 = new Dictionary<int, int>(n),
            M2 = new Dictionary<long, int>(n),
            M3 = new Dictionary<uint, int>(n),
            M4 = new Dictionary<ulong, int>(n),
            M5 = new Dictionary<int, int>(n),
            M6 = new Dictionary<long, int>(n),
            M7 = new Dictionary<uint, int>(n),
            M8 = new Dictionary<ulong, int>(n),
            M9 = new Dictionary<int, int>(n),
            M10 = new Dictionary<long, int>(n),
            Values = new Dictionary<string, ValueTypesWrapper>(n),
            M13 = new Dictionary<string, byte[]>(n),
            M14 = new Dictionary<string, Status>(n),
        };
        for (var i = 0; i < n; i++)
        {
            var key = i.ToString();
            w.Scores[key] = 1;
            w.M1[i] = 1;
            w.M2[i] = 1;
            w.M3[(uint)i] = 1;
            w.M4[(ulong)i] = 1;
            w.M5[i] = 1;
            w.M6[i] = 1;
            w.M7[(uint)i] = 1;
            w.M8[(ulong)i] = 1;
            w.M9[i] = 1;
            w.M10[i] = 1;
            w.Values[key] = new ValueTypesWrapper { Value = NewValueTypes() };
            w.M13[key] = "v"u8.ToArray();
            w.M14[key] = (Status)1;
        }

        w.StringValue = BenchData.StringPayload;
        w.BytesValue = Encoding.UTF8.GetBytes(BenchData.BytesPayload);
        w.Child = new Child { ChildID = 1, ChildName = BenchData.ChildNamePayload };
        w.Numbers = new List<int>(BenchData.SliceEntries);
        w.Tags = new List<string>(BenchData.SliceEntries);
        for (var i = 0; i < BenchData.SliceEntries; i++)
        {
            w.Numbers.Add(i);
            w.Tags.Add(BenchData.TagPayload);
        }

        w.DoubleValue = 1.5;
        w.Int64Value = 2;
        w.Uint64Value = 4;
        w.Sint64Value = -2;
        w.Fixed64Value = 6;
        w.Sfixed64Value = -4;
        w.FloatValue = 1.5f;
        w.Int32Value = 1;
        w.Uint32Value = 3;
        w.Sint32Value = -1;
        w.Fixed32Value = 5;
        w.Sfixed32Value = -3;
        w.Status = (Status)1;
        w.BigTag = 1;
        w.BoolValue = true;
        return w;
    }

    public static AllTypes NewAllTypes()
    {
        var w = NewAllTypesBase();
        w.Next = new AllTypesWrapper { Value = NewAllTypesBase() };
        w.Children = new Dictionary<ulong, AllTypesWrapper> { [0] = new AllTypesWrapper { Value = NewAllTypesBase() } };
        return w;
    }
}
