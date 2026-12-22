English | [中文](./TODO_cn.md)

* Importing a public.proto from within a proto file
  - Command-line argument support for -include=   => not planned ❌
  - How should cross-namespace type references be supported?
* Where should the common library that the C# code depends on live?
  - Should QiWa.framework be published first?   ✅
* Testing
  - Code coverage testing
    - Generate Go test code ✅
    - C# code coverage
  - Benchmark testing
    - Comparison tests against various existing tools
    - protobuf comparison ✅
    - C# comparison ✅
    - Benchmarks on linux + amd64 ✅
  - Go
    - After running a test, automatically output benchmark results in my preferred format  ✅  
    - Object lifetime tests, memory corruption (stomping) tests
  - C#
    - Run a lint tool over the generated C# code
      - Run a lint tool over it
      - Disable lint warnings that are definitely not errors
  - Further increase code coverage
  - Strive for 100% code coverage  
  - Performance test report  50%
  - Pick more popular libraries for performance comparison tests
  - Binary compatibility testing
    - Google's official implementation
  - Load-testing program; add xx times / s  ✅
  - Libraries to compare against:
    - https://github.com/goccy/go-json
    - simd json
* Should batch input of multiple proto files be supported?
  - Should input by directory be supported?   => not planned ❌
* How should each language's namespace be handled?
  - Go package name; Go go.mod ✅
  - C# namespace  ✅
* Extension syntax (Extensions)
  - Provide documentation   ✅
  - Implement support   ✅
  - Extension syntax for the rpc part   ✅
  - Support the decimal data type => meaningless ❌ => needs serious consideration, otherwise support for the financial domain will be limited  ✅
  - Allow @path to be used multiple times  ✅
  - @decimal=round:5   support the decimal data type with 5 decimal places  ✅
  - rewrite datatype option:
    - Allow int64 to be rewritten as fixed64 during encoding: when the value is greater than or equal to 1<<49, store it as fixed64, which saves space and improves performance
    - Consequence: encoders/decoders implemented by other tools cannot interoperate with this binary format.
    - Essence: trading binary format compatibility for performance
  - protobuf cannot support a type like this:  `repeated map<string, string> data = 2;`   ✅
    - `// @AsMap`   ✅
  - protobuf cannot support a type like this: `map<string, repeated string> key_to_many_value = 3;`   ✅
    - Supported via extension: `// @AsArray`
  - json decode: strings use the cache inside fastjson; they must be copied out here, otherwise problems occur after Parser Reset().  
  - Severe bug caused by lifetimes:   ✅  => solved by introducing strArena; all strings are copied out into an arena
    - During json decode:
      - Unescaped json strings: may be overwritten because the request buffer is Reset()
      - Escaped json strings: overwritten because the parser is Reset()
    - During protobuf decode:
      - Because strings are not copied out, if the request buffer is reset, all subsequent strings will inevitably be overwritten. => any use of strings carries this major hidden risk

* Go
  - `var jsonParserPool fastjson.ParserPool`: this breaks when there are multiple proto files in the same directory ✅
    - Let the user pass in the Parser object   ✅
  - Does not follow Go naming conventions   ✅

    ```go
    type Status int32

    const (
      STATUS_UNSPECIFIED Status = 0
      STATUS_ACTIVE Status = 1
      STATUS_DISABLED Status = 2
    )
    ```
  - ToJSON() serializes only valid fields ✅
  - In the Clone method: are integer array types byte-aligned? ✅
  - Performance comparison with Go 1.26 json/v2 ✅
  - Implement FromProtobufVT() ✅
    - Two versions are currently used together; need to decide which one is ultimately exposed ✅,  the two ToProtobuf() versions coexist. Simple types use ToProtobufVT(), complex types use ToProtobufAppend()
  - vtprotobuf
    - Add unit tests
    - Add comparison tests
    - Add benchmarks
  - Try PGO optimization  
  - Map values of type bytes were not handled ✅
  - Map values of type enum were not handled ✅
  - Memory corruption issue after deserializing map types
  - Memory corruption issue after deserializing array types
* CSharp
  - Add attributes on members to support native JSON encoding/decoding ✅
  - Generate tests ✅
  - Generate benchmarks ✅
  - Is readonly used in enough places? ✅
  - Is code coverage sufficient?
  - Performance comparison against the fairly fast protogen tool has not been done yet
  - How does C# pull in dependent libraries?
    - Solve it with git clone
    - Solve it via NuGet    ✅
  - C# rpc
    - Generate server-side code for the QiWa framework  50%
    - Generate client-side code for the QiWa framework  => WIP
      - Is a client context needed?
    - Support extension syntax on rpc  ✅
    - The Clone() method is not good enough: how to reuse objects?  ✅
    - Support the @path=/xx extension  ✅
    - The generated Grpc.Tools folder breaks compilation
    - Support proxy mode, generating a DemoProxy.cs file
    - Support getting the raw request content  50%
  - Support parsing form submissions  ✅  => the implementation should still be checked more thoroughly
  - Implement fastjson.cs modeled after fastjson (implement fastjson.cs to replace the json utf8 reader)
  - Support @AsMap  ✅
  - Support @AsArray  ✅
  - Provide decimal support for map values: Dictionary<int, decimal>

* JSON
  - Numeric values longer than 53 bits
    - Go ✅
* Write documentation explaining special handling logic:
  - bool-typed keys ✅
  - Support for the bytes type ✅
* Command line supports passing in template files, allowing custom code generation logic ✅
* proto files
  - Recursive definitions  ✅
  - Messages used as various sub-types  ✅
  - Map values that are message types, where the message is recursive  ✅
* Go performance optimization
  - Generate assembly code
  - For reads (deserialization):
    - When the map key is bool, allocate a fixed-length array of size 2
    - When the number of map keys is less than n, put all keys in an array and use linear search instead of hash lookup
      - ? how should the API be designed
      - Use SIMD to accelerate the search
    - Use arena memory allocation
    - Put all arrays into one large arena
    - Implement a hashbrown to provide high-performance lookups on read-only maps
  - For json deserialization
    - Implement an AVX version of fastjson
    - Implement a zero-copy version of fastjson =>   ❌ counterproductive, performance dropped slightly
  - For map types, be able to count the number of keys
  - For array types, be able to count the number of items
  - json serialization:
    - Precompute the length, then fill an array from back to front to improve performance  =>  ❌ counterproductive, no improvement
  - FromProtobuf performance is less than half of ToProtobuf. By comparison, optimizing pb deserialization is worth doing
  - Array type optimizations:
    - `r._ValuesArr = append(r._ValuesArr, ReadonlyValueTypes{})`
    - Count the number of elements first
    - Pre-grow to the required size
    - Use slicing to obtain a member instead of append
* In the check feature: verify that keys contain no special characters  ✅
* Support viewing the version number
  - hulu --version  ✅
* Programming language support
  - Support pb serialization/deserialization for JS
  - Support TypeScript
* Format support
  - Consider supporting the YAML format
    - In FromYAML(), use a perfect hash for maps to give reads extremely high performance
  - YAML format  ✅
    - Put comments from the proto file into the YAML to improve its readability  ✅
    - Add YAML format to the C# code  ✅
    - Go: @yamlName must affect the generated YAML  ✅
    - Support @AsMap  ✅
    - Support @AsArray  ✅
  - URL encode format      ✅
    - Support for form names; otherwise the names from the proto are used directly      ✅
* Promotion
  - Integrate into the buf ecosystem; otherwise it will be hard to reach a large user base
  - Integrate into the protoc toolchain
  - Bilingual Chinese/English documentation
* Issues
  - A proto file can only have one service
  - bug: ToURLValues() should be contagious: if a parent type has this marker, child types should have it too
  - Need to support a RawJson type, because in some business cases the detailed definition may be unknown
  - Empty message types need to be handled properly
  - bug: why is there json serialization logic inside ToURLValues()?
* Libraries to compare against
  - https://github.com/go-faster/jx
  - https://github.com/goccy/go-json
* Simplification
  - Go / C#: use the same set of metadata structs; only the template files differ
