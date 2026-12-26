{{with csModel .}}
<Project Sdk="Microsoft.NET.Sdk">

  <PropertyGroup>
    <TargetFramework>net10.0</TargetFramework>
    <Nullable>enable</Nullable>
    <ImplicitUsings>enable</ImplicitUsings>
    <AssemblyName>{{.BaseFileName}}</AssemblyName>
    <RootNamespace>{{.BaseFileName}}</RootNamespace>
  </PropertyGroup>

  <ItemGroup>
    <Compile Remove="Tests/**/*.cs" />
    <Compile Remove="Benchmarks/**/*.cs" />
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
