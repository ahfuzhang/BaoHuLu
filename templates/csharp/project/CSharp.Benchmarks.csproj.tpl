{{with csModel .}}
<Project Sdk="Microsoft.NET.Sdk">

  <PropertyGroup>
    <OutputType>Exe</OutputType>
    <TargetFramework>net10.0</TargetFramework>
    <Nullable>enable</Nullable>
    <ImplicitUsings>enable</ImplicitUsings>
    <AllowUnsafeBlocks>true</AllowUnsafeBlocks>
    <AssemblyName>{{.BaseFileName}}.Benchmarks</AssemblyName>
    <RootNamespace>{{.BaseFileName}}.Benchmarks</RootNamespace>
  </PropertyGroup>

  <!-- Exclude the GrpcGen sub-project's sources; they are compiled into GrpcGen.dll separately. -->
  <ItemGroup>
    <Compile Remove="GrpcGen/**/*.cs" />
  </ItemGroup>

  <ItemGroup>
    <PackageReference Include="BenchmarkDotNet" Version="0.14.*" />
  </ItemGroup>

  <ItemGroup>
    <!-- BaoHuLu-generated types -->
    <ProjectReference Include="..\\{{.FileBase}}.csproj" />
    <!-- Grpc.Tools-compiled types in the .GrpcProto sub-namespace (no conflict) -->
    <ProjectReference Include="GrpcGen\\GrpcGen.csproj" />
  </ItemGroup>

  <!-- QiWa.Common is referenced from source so that runtime changes need no NuGet release.
       Override the path with -p:QiWaCommonProject=<path to QiWa.Common.csproj>.
       When the file does not exist (e.g. on another machine), the NuGet package is used instead. -->
  <PropertyGroup>
    <QiWaCommonProject Condition="'$(QiWaCommonProject)' == ''">/Users/ahfu/code/github.com/ahfuzhang/QiWa.Common/QiWa.Common.csproj</QiWaCommonProject>
  </PropertyGroup>
  <ItemGroup Condition="Exists('$(QiWaCommonProject)')">
    <ProjectReference Include="$(QiWaCommonProject)" />
  </ItemGroup>
  <ItemGroup Condition="!Exists('$(QiWaCommonProject)')">
    <PackageReference Include="QiWa.Common" Version="0.3.0" /><!-- 0.3.0 adds QiWa.Common.Json (JsonReader) used by FromJSON -->
  </ItemGroup>

</Project>
{{end}}
