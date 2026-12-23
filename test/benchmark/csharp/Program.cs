using System.Reflection;
using BenchmarkDotNet.Running;
using BenchCs.Common;

// Usage:
//   dotnet run -c Release -- verify                 # correctness checks for every library
//   dotnet run -c Release -- verify --sizes-out f.json  # also dump each library's encoded output sizes
//   dotnet run -c Release -- --filter '*'           # BenchmarkDotNet (any BDN arguments)
// The suite is defined for .NET 10 (see global.json / net10.0); refuse to run on anything else.
if (Environment.Version.Major != 10)
{
    Console.Error.WriteLine($"This benchmark requires .NET 10, but is running on .NET {Environment.Version}.");
    return 2;
}

var libraries = typeof(Program).Assembly.GetTypes()
    .Where(t => t.IsClass && !t.IsAbstract && typeof(ILibraryBenchmarks).IsAssignableFrom(t))
    .OrderBy(t => t.Name)
    .ToArray();

if (args.Length > 0 && args[0] == "verify")
{
    // verify [--sizes-out <file>] [Library...]
    string sizesOut = null;
    var rest = args.Skip(1).ToList();
    var idx = rest.IndexOf("--sizes-out");
    if (idx >= 0) { sizesOut = rest[idx + 1]; rest.RemoveRange(idx, 2); }
    var only = rest.ToHashSet(StringComparer.OrdinalIgnoreCase);
    var failed = 0;
    foreach (var t in libraries)
    {
        var name = t.Name.Replace("Benchmarks", "");
        if (only.Count > 0 && !only.Contains(name)) continue;
        Check.CurrentLibrary = name;
        try
        {
            t.GetMethod("Verify", BindingFlags.Public | BindingFlags.Static)!.Invoke(null, null);
            Console.WriteLine($"ok   {name}");
        }
        catch (TargetInvocationException ex)
        {
            failed++;
            Console.WriteLine($"FAIL {name}: {ex.InnerException?.GetType().Name}: {ex.InnerException?.Message}");
        }
    }
    if (sizesOut != null)
        File.WriteAllText(sizesOut, System.Text.Json.JsonSerializer.Serialize(Check.Sizes,
            new System.Text.Json.JsonSerializerOptions { WriteIndented = true }));
    return failed == 0 ? 0 : 1;
}

BenchmarkSwitcher.FromTypes(libraries).Run(args);
return 0;
