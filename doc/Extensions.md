English | [中文](./Extensions_cn.md)


# Extension Syntax

This document defines the extension syntax used in proto files.

* Extension syntax is written inside comments
  - It therefore remains compatible with the traditional protoc tool.
* The comment format is as follows:

```
// @KeyWord=Value
```

* The comment must be on a line of its own
* A number of KeyWords are predefined
  - Each KeyWord has its own specific set of values
  - KeyWords are case-insensitive
  - The `@` symbol must immediately precede the KeyWord
  - Whitespace around `=` is ignored
  - Whitespace around `Value` is ignored

# Details

## File-level generation switches

These must be placed at the top of the file, before `syntax`. Names are case-insensitive; values must be lowercase `on` or `off`.
Each switch may be declared at most once. A missing value, an invalid value, a duplicate declaration, or a misplaced declaration is an error.

```protobuf
// @gen_test_code=on
// @gen_benchmark_code=on
// @gen_project_file=on
syntax = "proto3";
```

| extension | Default | Effect |
| --- | --- | --- |
| `@gen_test_code` | `off` | Expands the tests mapping of the current template bundle |
| `@gen_benchmark_code` | `off` | Expands the benchmarks mapping; does not implicitly enable tests |
| `@gen_project_file` | `on` | Creates the project scaffolding provided by the template bundle, including Go `go.mod`, C# `.csproj`, and `.gitignore` |

Test/benchmark project files additionally require the corresponding code switch to be on. Existing project files are always preserved; turning a switch off does not delete them.
Explicitly setting a switch to on when the template bundle lacks the corresponding mapping is an error. The implicit default project=on allows a template bundle to have no project mapping.
Switches do not propagate to import/external files; removing the declaration restores the default value. The command line no longer provides corresponding switches.

Unknown annotations are kept in Schema.Annotations and are not interpreted automatically; `@formName` and `@method` are still not implemented generation features.

## message extension syntax

### @Deprecated

When this extension is present on a message, it is as if the message does not exist; the message is skipped during code generation.

### @UrlValues

When this tag is present, URL-encoding serialization and deserialization support is provided for the type.
* The ${message_name} type supports a ToURLValues() method
  - Fields are formatted one by one
  - The key name is the same as the JSON name
  - The value is formatted as a string
    - For bytes, the value is base64-encoded
    - For arrays, the value is written as multiple consecutive keys: k1=value1&k1=value2
    - For maps, all key-value pairs are first converted into a string like `k1=v1&k2=v2`; that whole string is then URL-encoded and assigned to the key as its value
* The Readonly${message_name} type supports a FromURLValues() method
  - The data is URL-decoded
  - Fields are assigned one by one to the fields of Readonly${message_name}
  - For array types, data with repeated keys is treated as an array
  - For map types: the value is URL-decoded and then written in key-value format
  - For nested message types: the value is used as input to the sub-type's FromPostForm() method.
  - For bytes, the content is assumed to be base64-encoded

### @yaml

When this tag is present, YAML serialization and deserialization is provided for the type.
* The ${message_name} type supports a ToYAML() method
  - The function signature is: `func (t *TypeName) ToYAML(dst []byte, indent int) []byte`
    - The indent parameter is the number of spaces of indentation
  - Indentation is two spaces; each nested level adds two more spaces to the previous level's indentation
  - Fields are appended to dst one by one, without using any YAML library
* The Readonly${message_name} type supports a FromYAML() method
  - The function signature is: `func (t *ReadonlyTypeName) FromYAML(src []byte) error`
  - Input is read line by line and parsed level by level based on leading spaces
  - No YAML library is used

### @AsMap

When this tag is present, the whole message is interpreted as a map.
This mainly addresses:
* protobuf does not support definitions like: `repeated map<string, string> data = 2;`
* The following definition is reinterpreted because of the `@AsMap` tag

```protobuf
// @AsMap
message MapType {
  map<string, string> labels = 1;
}

message Series {
  repeated MapType data = 1;
}
```

The proto above can describe the following JSON data:

```json
{
  "data":[
    {"label1":"value1", "label2":"value2"}
  ]
}
```

The struct layout stays the same; only JSON serialization and deserialization are handled specially:

```go
type MapType struct {
  Labels map[string]string
}

type Series struct {
  Data []MapType
}
```

* Note: this only affects the behavior of FromJSON() and ToJSON(); everything else is unchanged

### @AsArray

When this tag is present, the whole message is interpreted as an array.
This mainly addresses:
* protobuf does not support definitions like: `map<string, []string> data = 2;`
* The following definition is reinterpreted because of the `@AsArray` tag

```protobuf
// @AsArray
message ArrayType {
  repeated string items = 1;
}

message OneToMany {
  map<string, ArrayType> one_to_many = 2;
}
```

The proto above can describe the following JSON data:

```json
{
  "one_to_many": {
    "key1":["item1", "item2"],
    "key2":["item3", "item4"]
  }
}
```

The struct layout stays the same; only JSON serialization and deserialization are handled specially:

```go
type ArrayType struct {
  Items []string
}

type OneToMany struct {
  OneToMany map[string]*ArrayType
}
```

* Note: this only affects the behavior of FromJSON() and ToJSON(); everything else is unchanged


## field extension syntax

### @Deprecated

When this extension is present on a field, it is as if the field does not exist; the field is skipped during code generation.

### @VarName

* Tells the code generator to use the given variable name when generating the type's member

For example:

```protobuf
message Child{
    int32 child_id = 1;
}
```

Normally the following code is generated:

```go
type Child struct{
    ChildId int32
}
```

However, `Id` does not conform to Go lint conventions; `ID` should be used instead.
In this case you can write:

```protobuf
message Child{
    // @VarName=ChildID
    int32 child_id = 1;
}
```

When the code generator finds a comment like `// @VarName=ChildID`, it uses the value after VarName as the member name.

### @jsonName

* This extension redefines the key name used for JSON serialization and deserialization.
* When `// @jsonName=xxx` is present:
  - The JSON name constant definitions use the name from the comment. (Name uniqueness is checked; a non-unique name is an error.)
  - In the corresponding Go struct, each member's tag uses the name from the extension syntax

### @yamlName

* This extension defines the key name used for YAML serialization and deserialization
* As soon as a message contains a @yamlName extension, an additional set of string constants `NameOfYamlField${XX}` is defined for easy reference.
* For Go, YAML tag information is appended to each struct member: `json:"${XX},omitempty", yaml:"${XX}"`

### @tag

* This extension defines an arbitrary tag
* The syntax is: `// @tag=${Name}:${value}`
* For Go:
  - For each struct member, the tag is added after the json tag: `json:"${XX},omitempty", ${Name}:"${Value}"`

### @formName

* This extension defines the form field name used for `application/x-www-form-urlencoded` encoding

### @decimal

* This extension makes it convenient to use a decimal type for monetary amounts in the financial domain
* The syntax is `// @decimal=round:5`
* Restriction: it must be placed above a field of type double
* For Go:
  - The decimal type from the library github.com/govalues/decimal is used. The code template replaces double with decimal
* For C#
  - The built-in C# decimal type is used
* Precision handling:
  - `round:5` means the maximum number of decimal places is 5
  - On serialization: the value is rounded (half up) at the number of decimal places specified by round, then serialized as a double
  - On deserialization: the value is first deserialized as a double, then rounded to the precision required by round, and then assigned to the decimal type.

## method extension syntax

### @path

On an rpc, @path can be used to specify the API access path.

```protobuf
service Demo {
  // @path=/api/v1/login
  rpc Login(LoginRequest) returns (LoginResponse) {}
  rpc GetUserInfo(GetUserInfoRequest) returns (GetUserInfoResponse) {}
  rpc SetUserTags(SetUserTagsRequest) returns (SetUserTagsResponse) {}
}
```

When service code is generated, the path specified in `@path` becomes the dispatch path.
