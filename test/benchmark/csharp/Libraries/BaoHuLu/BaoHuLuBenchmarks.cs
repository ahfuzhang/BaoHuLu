using BenchmarkDotNet.Attributes;
using BenchCs.Common;
using BenchCs.Libraries.GoogleProtobuf;
using benchmark;
using QiWa.Common;

namespace BenchCs.Libraries.BaoHuLu;

/// <summary>
/// BaoHuLu C# generated code (<c>gen/baohulu</c>, runtime QiWa.Common).
/// Encode: the caller-owned <see cref="RentedBuffer"/> is reused (<c>Length = 0</c>),
/// the analogue of Go's <c>ToJSON(buf[:0])</c>.
/// Decode: one <c>Readonly*</c> value is reused and <c>Reset()</c> after every decode,
/// exactly like the Go suite.
/// </summary>
[Config(typeof(BenchConfig))]
public class BaoHuLuBenchmarks : ILibraryBenchmarks
{
    private AllTypes _all;
    private ValueTypes _values;
    private RentedBuffer _buf;
    private ReadonlyAllTypes _rAll;
    private ReadonlyValueTypes _rValues;

    [GlobalSetup]
    public void Setup()
    {
        _all = BaoHuLuData.NewAllTypes();
        _values = BaoHuLuData.NewValueTypes();
        _buf = new RentedBuffer(256 * 1024);
        // Warm the buffer to its final size so the timed loop never grows it.
        _all.ToJSON(ref _buf);
        _buf.Length = 0;
        _rAll = new ReadonlyAllTypes();
        _rValues = new ReadonlyValueTypes();
    }

    [GlobalCleanup]
    public void Cleanup() => _buf.Dispose();

    // ── JSON encode ─────────────────────────────────────────────────────────
    [Benchmark]
    public int AllTypes_JSONEncode()
    {
        _buf.Length = 0;
        _all.ToJSON(ref _buf);
        return _buf.Length;
    }

    [Benchmark]
    public int ValueTypes_JSONEncode()
    {
        _buf.Length = 0;
        _values.ToJSON(ref _buf);
        return _buf.Length;
    }

    // ── JSON decode ─────────────────────────────────────────────────────────
    [Benchmark]
    public int AllTypes_JSONDecode()
    {
        var err = _rAll.FromJSON(Payloads.AllTypesJson);
        if (err.Err()) throw new InvalidOperationException(err.Message);
        var r = _rAll.Int32Value;
        _rAll.Reset();
        return r;
    }

    [Benchmark]
    public int ValueTypes_JSONDecode()
    {
        var err = _rValues.FromJSON(Payloads.ValueTypesJson);
        if (err.Err()) throw new InvalidOperationException(err.Message);
        var r = _rValues.Int32Value;
        _rValues.Reset();
        return r;
    }

    // ── Protobuf encode ─────────────────────────────────────────────────────
    [Benchmark]
    public int AllTypes_ProtobufEncode()
    {
        _buf.Length = 0;
        _all.ToProtobuf(ref _buf);
        return _buf.Length;
    }

    [Benchmark]
    public int ValueTypes_ProtobufEncode()
    {
        _buf.Length = 0;
        _values.ToProtobuf(ref _buf);
        return _buf.Length;
    }

    // ── Protobuf decode ─────────────────────────────────────────────────────
    [Benchmark]
    public int AllTypes_ProtobufDecode()
    {
        var err = _rAll.FromProtobuf(Payloads.AllTypesPb);
        if (err.Err()) throw new InvalidOperationException(err.Message);
        var r = _rAll.Int32Value;
        _rAll.Reset();
        return r;
    }

    [Benchmark]
    public int ValueTypes_ProtobufDecode()
    {
        var err = _rValues.FromProtobuf(Payloads.ValueTypesPb);
        if (err.Err()) throw new InvalidOperationException(err.Message);
        var r = _rValues.Int32Value;
        _rValues.Reset();
        return r;
    }

    // ── Appendix: encode into a fresh byte[] (like the other libraries' ToByteArray) ──
    [Benchmark]
    public byte[] AllTypes_JSONEncodeToArray()
    {
        var b = new RentedBuffer(4096);
        _all.ToJSON(ref b);
        var r = b.AsSpan().ToArray();
        b.Dispose();
        return r;
    }

    [Benchmark]
    public byte[] AllTypes_ProtobufEncodeToArray()
    {
        var b = new RentedBuffer(4096);
        _all.ToProtobuf(ref b);
        var r = b.AsSpan().ToArray();
        b.Dispose();
        return r;
    }

    // ── Appendix: decode into a fresh Readonly* value (no reuse) ─────────────
    [Benchmark]
    public int AllTypes_JSONDecodeFresh()
    {
        var r = new ReadonlyAllTypes();
        var err = r.FromJSON(Payloads.AllTypesJson);
        if (err.Err()) throw new InvalidOperationException(err.Message);
        return r.Int32Value;
    }

    [Benchmark]
    public int AllTypes_ProtobufDecodeFresh()
    {
        var r = new ReadonlyAllTypes();
        var err = r.FromProtobuf(Payloads.AllTypesPb);
        if (err.Err()) throw new InvalidOperationException(err.Message);
        return r.Int32Value;
    }

    // ── Verification ────────────────────────────────────────────────────────
    public static void Verify()
    {
        var all = BaoHuLuData.NewAllTypes();
        var values = BaoHuLuData.NewValueTypes();

        // Encode output must match the canonical payloads.
        var buf = new RentedBuffer(4096);
        all.ToJSON(ref buf);
        Check.JsonEqual(buf.AsSpan(), Payloads.AllTypesJson, "AllTypes JSON encode");
        Check.RecordSize("AllTypes_JSONEncode", buf.Length);
        buf.Length = 0;
        values.ToJSON(ref buf);
        Check.JsonEqual(buf.AsSpan(), Payloads.ValueTypesJson, "ValueTypes JSON encode");
        Check.RecordSize("ValueTypes_JSONEncode", buf.Length);

        buf.Length = 0;
        Check.True(!all.ToProtobuf(ref buf).Err(), "AllTypes protobuf encode error");
        Check.True(buf.Length == Payloads.AllTypesPb.Length, $"AllTypes protobuf length {buf.Length} != {Payloads.AllTypesPb.Length}");
        Check.RecordSize("AllTypes_ProtobufEncode", buf.Length);
        GoogleProtobufBenchmarks.CheckProtobufEqual<BenchCs.GoogleProtobuf.AllTypes>(buf.AsSpan(), Payloads.AllTypesPb, "AllTypes protobuf encode");
        buf.Length = 0;
        Check.True(!values.ToProtobuf(ref buf).Err(), "ValueTypes protobuf encode error");
        Check.True(buf.Length == Payloads.ValueTypesPb.Length, $"ValueTypes protobuf length {buf.Length} != {Payloads.ValueTypesPb.Length}");
        Check.RecordSize("ValueTypes_ProtobufEncode", buf.Length);
        GoogleProtobufBenchmarks.CheckProtobufEqual<BenchCs.GoogleProtobuf.ValueTypes>(buf.AsSpan(), Payloads.ValueTypesPb, "ValueTypes protobuf encode");

        // Reused-buffer encode must not grow once warmed.
        buf.Length = 0;
        all.ToJSON(ref buf);
        var cap = buf.Data.Length;
        buf.Length = 0;
        all.ToJSON(ref buf);
        Check.True(buf.Data.Length == cap, "AllTypes JSON reused buffer grew");
        buf.Dispose();

        // Decode with the exact reuse pattern of the benchmarks (decode → Reset, 3 rounds),
        // then Clone → ToJSON and compare with the canonical JSON.
        var rAll = new ReadonlyAllTypes();
        var rValues = new ReadonlyValueTypes();
        for (var i = 0; i < 3; i++)
        {
            Check.True(!rAll.FromJSON(Payloads.AllTypesJson).Err(), "AllTypes JSON decode error");
            CheckDecoded(ref rAll, $"AllTypes JSON decode #{i}");
            rAll.Reset();
            Check.True(!rAll.FromProtobuf(Payloads.AllTypesPb).Err(), "AllTypes protobuf decode error");
            CheckDecoded(ref rAll, $"AllTypes protobuf decode #{i}");
            rAll.Reset();

            Check.True(!rValues.FromJSON(Payloads.ValueTypesJson).Err(), "ValueTypes JSON decode error");
            CheckDecoded(ref rValues, $"ValueTypes JSON decode #{i}");
            rValues.Reset();
            Check.True(!rValues.FromProtobuf(Payloads.ValueTypesPb).Err(), "ValueTypes protobuf decode error");
            CheckDecoded(ref rValues, $"ValueTypes protobuf decode #{i}");
            rValues.Reset();
        }
    }

    private static void CheckDecoded(ref ReadonlyAllTypes r, string what)
    {
        var w = new AllTypes();
        r.Clone(ref w);
        var b = new RentedBuffer(4096);
        w.ToJSON(ref b);
        Check.JsonEqual(b.AsSpan(), Payloads.AllTypesJson, what);
        b.Dispose();
    }

    private static void CheckDecoded(ref ReadonlyValueTypes r, string what)
    {
        var w = new ValueTypes();
        r.Clone(ref w);
        var b = new RentedBuffer(256);
        w.ToJSON(ref b);
        Check.JsonEqual(b.AsSpan(), Payloads.ValueTypesJson, what);
        b.Dispose();
    }
}
