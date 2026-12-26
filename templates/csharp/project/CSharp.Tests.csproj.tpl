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

  <!-- QiWa.Common runtime from NuGet. To build against a local QiWa.Common checkout instead,
       pass -p:QiWaCommonProject=<path to QiWa.Common.csproj>. -->
  <ItemGroup Condition="'$(QiWaCommonProject)' == ''">
    <PackageReference Include="QiWa.Common" Version="0.3.0" /><!-- 0.3.0 adds QiWa.Common.Json (JsonReader) used by FromJSON -->
  </ItemGroup>
  <ItemGroup Condition="'$(QiWaCommonProject)' != ''">
    <ProjectReference Include="$(QiWaCommonProject)" />
  </ItemGroup>

</Project>
{{end}}
