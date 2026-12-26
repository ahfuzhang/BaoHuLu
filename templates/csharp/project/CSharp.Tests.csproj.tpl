{{with csModel .}}
<Project Sdk="Microsoft.NET.Sdk">

  <PropertyGroup>
    <TargetFramework>net10.0</TargetFramework>
    <Nullable>enable</Nullable>
    <ImplicitUsings>enable</ImplicitUsings>
    <IsPackable>false</IsPackable>
    <AssemblyName>{{.BaseFileName}}.Tests</AssemblyName>
    <RootNamespace>{{.BaseFileName}}.Tests</RootNamespace>
  </PropertyGroup>

  <ItemGroup>
    <PackageReference Include="Microsoft.NET.Test.Sdk" Version="17.*" />
    <PackageReference Include="xunit" Version="2.*" />
    <PackageReference Include="xunit.runner.visualstudio" Version="2.*">
      <IncludeAssets>runtime; build; native; contentfiles; analyzers; buildtransitive</IncludeAssets>
      <PrivateAssets>all</PrivateAssets>
    </PackageReference>
    <PackageReference Include="YamlDotNet" Version="*" />
    <PackageReference Include="coverlet.collector" Version="6.*">
      <IncludeAssets>runtime; build; native; contentfiles; analyzers; buildtransitive</IncludeAssets>
      <PrivateAssets>all</PrivateAssets>
    </PackageReference>
  </ItemGroup>

  <ItemGroup>
    <ProjectReference Include="..\\{{.FileBase}}.csproj" />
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
