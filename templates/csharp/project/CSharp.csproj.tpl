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
