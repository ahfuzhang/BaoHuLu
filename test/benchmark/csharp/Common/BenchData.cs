namespace BenchCs.Common;

/// <summary>
/// Constants that define the canonical benchmark message. They are copied
/// verbatim from <c>internal/benchdata/benchdata.go</c>; builders in each
/// library directory use them so encode inputs match the Go suite exactly.
/// </summary>
public static class BenchData
{
    public const int MapEntries = 101;
    public const int SliceEntries = 101;

    public const string StringPayload =
        "benchmark payload with escape chars:\n newline \t tab \" double-quote \\ backslash; " +
        "padding to ensure length exceeds one \b hundred \f bytes: \r 0123456789abcdef0123456789abcdef 中文";

    public const string ChildNamePayload =
        "benchmark payload with escape chars:\n newline \t tab \" double-quote \\ backslash; " +
        "padding to ensure length exceeds one hundred bytes: 0123456789abcdef0123456789abcdef";

    public const string BytesPayload =
        "benchmark bytes payload with special chars: \n \t \\ " +
        "padding to exceed one hundred bytes: 0123456789abcdef0123456789abcdef";

    public const string TagPayload = "element with escape chars:\nnewline\ttab\"quote\\backslash:0123456789abcdef";
}

/// <summary>Defeats dead-code elimination of benchmark results.</summary>
public static class Sink
{
    public static int Int;
    public static object Obj;
}
