{{define "compat/service"}}
#pragma warning disable CS1591 // Missing XML comment for publicly visible type or member

namespace {{.CsharpNamespace}};

using Microsoft.AspNetCore.Http;
using Microsoft.Extensions.ObjectPool;
using QiWa.Common;
using QiWa.ConsoleLogger;
using QiWa.KestrelWrap;
using QiWa.Metrics;

public class {{.ServiceName}}Counters : QiWa.Metrics.MetricsBase, QiWa.Common.IResettable
{
{{$root := .}}
{{- range .Methods}}
    [PrometheusMetric("http_request_total", "service=\"{{$root.ServiceName}}\",method=\"{{.MethodName}}\"")]
    public UInt64 {{.MethodName}}RequestTotal;
    [PrometheusMetric("errors_total", "service=\"{{$root.ServiceName}}\",method=\"{{.MethodName}}\",error_type=\"decode\"")]
    public UInt64 {{.MethodName}}DecodeErrorsTotal;
    [PrometheusMetric("errors_total", "service=\"{{$root.ServiceName}}\",method=\"{{.MethodName}}\",error_type=\"exception\"")]
    public UInt64 {{.MethodName}}ExceptionsTotal;
    [PrometheusMetric("errors_total", "service=\"{{$root.ServiceName}}\",method=\"{{.MethodName}}\",error_type=\"logic error\"")]
    public UInt64 {{.MethodName}}LogicErrorsTotal;
{{- end}}

    public void Reset()
    {
{{- range .Methods}}
        {{.MethodName}}RequestTotal = 0;
        {{.MethodName}}DecodeErrorsTotal = 0;
        {{.MethodName}}ExceptionsTotal = 0;
        {{.MethodName}}LogicErrorsTotal = 0;
{{- end}}
    }
}

public class {{.ServiceName}}  // this is the service name
{
{{- range .Methods}}
    internal static readonly DefaultObjectPool<{{.MethodName}}Context> {{.MethodName}}ContextPool = new DefaultObjectPool<{{.MethodName}}Context>(
        new ContextObjectPolicy<{{.MethodName}}Context>(),
        maximumRetained: ServerConfig.MaxCocurrentCount
    );
{{- end}}

    // ThreadLocal
    internal static readonly ThreadLocal<{{.ServiceName}}Counters> _threadLocal =
        new ThreadLocal<{{.ServiceName}}Counters>(() => new {{.ServiceName}}Counters(), trackAllValues: true);
    public static {{.ServiceName}}Counters Counters => _threadLocal.Value!;

    public static {{.ServiceName}}Counters SumCounters({{.ServiceName}}Counters? dst)
    {
        if (dst == null)
        {
            dst = new {{.ServiceName}}Counters();
        }
        foreach ({{.ServiceName}}Counters c in _threadLocal.Values)
        {
{{- range .Methods}}
            dst.{{.MethodName}}RequestTotal = Interlocked.Read(ref c.{{.MethodName}}RequestTotal);
            dst.{{.MethodName}}DecodeErrorsTotal = Interlocked.Read(ref c.{{.MethodName}}DecodeErrorsTotal);
            dst.{{.MethodName}}ExceptionsTotal = Interlocked.Read(ref c.{{.MethodName}}ExceptionsTotal);
            dst.{{.MethodName}}LogicErrorsTotal = Interlocked.Read(ref c.{{.MethodName}}LogicErrorsTotal);
{{- end}}            
        }
        return dst;
    }

    public static async Task HandleAsync(HttpContext context)
    {
        Interlocked.Increment(ref ContextBase.Counters.HttpRequestTotal);
        Error err = ContextBase.Validate(context);
        if (err.Err())
        {
            // write log
            ThreadLocalLogger.Current.Warn(
                Field.String("path"u8, context.Request.Path.Value ?? ""),
                Field.String("method"u8, context.Request.Method),
                Field.String("protocol"u8, context.Request.Protocol),
                Field.String(
                    (context.Request.HttpContext.Connection.RemoteIpAddress?.AddressFamily == System.Net.Sockets.AddressFamily.InterNetworkV6)
                        ? "client_ipv6"u8 : "client_ipv4"u8,
                    context.Request.HttpContext.Connection.RemoteIpAddress?.ToString() ?? ""),
                Field.Int64("error_code"u8, err.Code),
                Field.String("message"u8, err.Message)
            );
            // report metrics
            Interlocked.Increment(ref ContextBase.Counters.HttpBadRequestTotal);
            return;
        }
        // check the request path
        byte[]? responseBytes;
        switch (context.Request.Path)
        {
{{- range .Methods}}
            case "/{{$.ServiceName}}/{{.MethodName}}":
{{- range .Paths}}
            case "{{.}}":
{{- end}}
                {
                    Interlocked.Increment(ref Counters.{{.MethodName}}RequestTotal);
                    {{.MethodName}}Context ctx = {{.MethodName}}ContextPool.Get();
                    using var _ = new QiWa.Helper.ScopeGuard(() =>
                    {
                        {{.MethodName}}ContextPool.Return(ctx);
                        //todo: report the processing time
                    });
                    err = ctx.InitFromHttp(context);
                    if (err.Err())
                    {
                        // write log
                        ThreadLocalLogger.Current.Warn(
                            Field.String("path"u8, context.Request.Path.Value ?? ""),
                            Field.String("method"u8, context.Request.Method),
                            Field.String("protocol"u8, context.Request.Protocol),
                            Field.String(
                                (context.Request.HttpContext.Connection.RemoteIpAddress?.AddressFamily == System.Net.Sockets.AddressFamily.InterNetworkV6)
                                    ? "client_ipv6"u8 : "client_ipv4"u8,
                                context.Request.HttpContext.Connection.RemoteIpAddress?.ToString() ?? ""),
                            Field.Int64("error_code"u8, err.Code),
                            Field.String("message"u8, err.Message)
                        );
                        // report metrics
                        Interlocked.Increment(ref ContextBase.Counters.InitErrorsTotal);
                        return;
                    }
                    // read http post body
                    err = await ctx.ReadRequest().ConfigureAwait(true);
                    if (err.Err())
                    {
                        // write log
                        ctx.L!.Warn(
                            Field.Int64("error_code"u8, err.Code),
                            Field.String("message"u8, err.Message)
                        );
                        // report metrics
                        Interlocked.Increment(ref ContextBase.Counters.InitErrorsTotal);
                        return;
                    }
                    // decompress
                    byte[]? reqRequest;
                    (reqRequest, err) = ctx.Decompress();
                    if (err.Err())
                    {
                        // write log
                        ctx.L!.Warn(
                            Field.Int64("error_code"u8, err.Code),
                            Field.String("message"u8, err.Message)
                        );
                        // report metrics
                        Interlocked.Increment(ref ContextBase.Counters.InitErrorsTotal);
                        return;
                    }                    
                    // decode
                    err = ctx.Decode<Readonly{{.RequestType}}>(reqRequest!, ref ctx.Request);
                    if (err.Err())
                    {
                        // write log
                        ctx.L!.Warn(
                            Field.Int64("error_code"u8, err.Code),
                            Field.String("message"u8, err.Message)
                        );
                        // report metrics
                        Interlocked.Increment(ref Counters.{{.MethodName}}DecodeErrorsTotal);
                        return;
                    }
                    // call the business logic
                    try
                    {
                        // add timing
                        err = await ctx.Run().ConfigureAwait(true);
                    }
                    catch (Exception ex)
                    {
                        // write log
                        ctx.L!.Warn(
                            Field.Int64("error_code"u8, 65535),
                            Field.String("message"u8, ex.Message)
                        );
                        // report metrics
                        Interlocked.Increment(ref Counters.{{.MethodName}}ExceptionsTotal);
                        context.Response.StatusCode = 500;
                        return;
                    }
                    if (err.Err())
                    {
                        // write log
                        ctx.L!.Warn(
                            Field.Int64("error_code"u8, err.Code),
                            Field.String("message"u8, err.Message)
                        );
                        // report metrics
                        Interlocked.Increment(ref Counters.{{.MethodName}}LogicErrorsTotal);
                        return;
                    }
                    // response
                    (responseBytes, err) = ctx.Encode<{{.ResponseType}}>(ref ctx.Response);
                    if (err.Err())
                    {
                        // write log
                        ctx.L!.Warn(
                            Field.Int64("error_code"u8, err.Code),
                            Field.String("message"u8, err.Message)
                        );
                        // report metrics
                        Interlocked.Increment(ref ContextBase.Counters.EncodeErrorsTotal);
                        return;
                    }
                }
                break;
{{- end}}
            default:
                // how to handle multiple services?
                context.Response.StatusCode = 404;
                // write log  => path scanning could generate a huge number of logs, so avoid logging too much here
                // report metrics  => consider using thread local
                Interlocked.Increment(ref ContextBase.Counters.HttpNotFoundErrorsTotal);
                return;
        }
        // output
        context.Response.StatusCode = 200;
        try
        {
            // ??? should the network send time be recorded
            await context.Response.Body.WriteAsync(responseBytes, context.RequestAborted).ConfigureAwait(false);
        }
        catch (OperationCanceledException ex)
        {
            ThreadLocalLogger.Current.Warn(
                Field.String("path"u8, context.Request.Path.Value ?? ""),
                Field.String("method"u8, context.Request.Method),
                Field.String("protocol"u8, context.Request.Protocol),
                Field.String(
                    (context.Request.HttpContext.Connection.RemoteIpAddress?.AddressFamily == System.Net.Sockets.AddressFamily.InterNetworkV6)
                        ? "client_ipv6"u8 : "client_ipv4"u8,
                    context.Request.HttpContext.Connection.RemoteIpAddress?.ToString() ?? ""),
                Field.Int64("error_code"u8, 65535),
                Field.String("message"u8, ex.Message),
                Field.String("exception"u8, "OperationCanceledException")
            );
            Interlocked.Increment(ref ContextBase.Counters.SendErrorsTotal);
            return;
        }
        // todo: call interceptors
    }
}
{{end}}
{{template "compat/service" (rpcModel .)}}
