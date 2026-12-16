{{define "compat/method"}}
#pragma warning disable CS1591 // Missing XML comment for publicly visible type or member

namespace {{.CsharpNamespace}};

using System.Text;
using QiWa.Common;
using QiWa.KestrelWrap;

class {{.MethodName}}Context : ContextBase, QiWa.Common.IResettable
{
    public Readonly{{.RequestType}} Request;
    public {{.ResponseType}} Response;
    //todo: define the local variables used by the business logic here, to ultimately achieve 0 alloc

    public new void Reset()
    {
        base.Reset();
        Request.Reset();
        Response.Reset();
        //todo: reset the local variables here
    }

    public async ValueTask<Error> Run()
    {
        ref readonly var req = ref Request;
        ref var rsp = ref Response;
        // todo: write your bussiness logic code here
        rsp.Code = 0;
        var buf = new RentedBuffer(1024);
        string j;
        try
        {
            {{.RequestType}} temp = req.Clone();
            temp.ToJSON(ref buf);
            j = Encoding.UTF8.GetString(buf.AsSpan());
        }
        finally
        {
            buf.Dispose();
        }
        rsp.Message = $"success. req={j}";
        return default;
    }
}
{{end}}
{{template "compat/method" (rpcModel .)}}
