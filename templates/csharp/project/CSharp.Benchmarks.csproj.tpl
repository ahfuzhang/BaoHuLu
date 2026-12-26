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
