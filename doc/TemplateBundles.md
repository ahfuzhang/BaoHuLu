English | [中文](./TemplateBundles_cn.md)

# Template Bundle Protocol v1

## Pipeline and Directories

`cmd/hulu` only parses generic arguments; `protofile.Parse` parses once and performs the internal check; `schema` resolves forward references and analyzes dependencies; `codegen` loads the configuration, plans output, renders everything, verifies ownership and then commits. `templates/embed.go` only provides resources.

There are no Go/C# generator packages, language View structs, language switches, project source strings or cross-run type manifests. File-level switches and language-neutral protocol facts are stored in the Schema; target naming, types, Wrappers, literals, struct layout dimensions and so on are computed by templates.

A template bundle must have a `tpl_config.yaml`, which only allows the following keys:

```yaml
message: types/message.txt.tpl
enum: types/enum.txt.tpl
json:
  FromJSON: methods/from.txt.tpl
  ToJSON: methods/to.txt.tpl
protobuf:
  FromProtobuf: methods/from-proto.txt.tpl
  ToProtobuf: methods/to-proto.txt.tpl
yaml:
  FromYAML: methods/from-yaml.txt.tpl
  ToYAML: methods/to-yaml.txt.tpl
url_values:
  FromURLValues: methods/from-url.txt.tpl
  ToURLValues: methods/to-url.txt.tpl
lifecycle:
  Reset: methods/reset.txt.tpl
  Clone: methods/clone.txt.tpl
tests:
  "{message}.test.txt": tests/message.txt.tpl
benchmarks:
  "{file}.bench-support.txt": benchmarks/support.txt.tpl
project:
  "{file}.project": project/project.tpl
module:
  "mod.txt": module/mod.txt.tpl
service: service/server.txt.tpl
rpc: method/context.txt.tpl
```

Every section may be omitted; values cannot be empty or null. Unknown keys, duplicate YAML keys, multiple YAML documents, unknown method keys, missing files, duplicate non-empty defines and out-of-bounds paths are rejected. Explicitly referenced files and all `.tpl` files under `partials/` are loaded; the whole directory is never output automatically. Symlinks are not allowed inside a bundle.

Type output is `original type name + template extension`; method output is `TypeName.MethodName + extension`. For service/RPC file names see section 9.2 of the plan. Keys under tests/benchmarks/project/module are relative output paths, and only `{file}` and `{message}` are substituted; the former is the basename of the input file without extension.

`module` lists file-level outputs that are always generated and overwritten like any other generated file, independent of `@gen_project_file` (project files are create-only). It is for module roots that tie the per-type files together, such as the Rust `mod.rs`; Go and C# do not need it.

Enums run only the enum template; only messages that are not deprecated and have active fields run the message/codec templates. YAML propagates to all local message references; URL Values does not propagate to map values. Empty types are not generated; when referenced by other fields/RPCs a diagnostic is reported instead of emitting a missing type.

Output ordering is deterministic. Cross-platform case conflicts, Windows reserved names, path escapes and file/directory conflicts are reported as errors before writing. When a template renders only whitespace nothing is output, and a previously generated file with the same name is not automatically deleted.

## RenderContext

Every entry point receives the same `internal/codegen.RenderContext`:

| Field | Content |
| --- | --- |
| Schema, File | Complete neutral model; raw source, package, options, imports, switches, annotations |
| Message / Enum | The single non-nil type pointer for the corresponding type entry point; both are nil for shared support/project entry points |
| Service / RPC | The service entry point has only Service; the rpc entry point has both, and does not masquerade as a Message |
| TypeRef | The current type reference, explicitly set by withTypeRef |
| Analysis | Ordered direct/value dependencies, dependency order, YAML/URL closures |
| Options | Source, TemplateDir, OutputDir, Version; not language-specific configuration |
| Args | Ordered arguments for template functions; empty for ordinary entry points |

`internal/schema/schema.go` is authoritative for the exact fields. Original field names, original reference names, full symbol IDs, source positions, comments and annotations are all preserved; computed results such as GoType/MapKeyCS are not included.

`File.OptionValues` stores the raw byte ranges of file-level option values (Start inclusive, End exclusive); combined with the raw Source and the standard `slice`, you can replace only the target option without accidentally changing other options or comments with the same value. The namespace copy for the C# benchmark uses this neutral fact; the core does not concatenate target-language source code.

TypeRef.Kind is scalar/message/enum/external. A local reference's Message/Enum points to the unique object in the Schema; external has only the raw name and identifier, produces a warning before generation, and does no import file resolution or symbol scanning. The Schema is read-only during rendering; templates may only modify dicts/lists they created themselves.

Service.Methods keeps declaration order; ReferencedTypes is deduplicated in method order request→response, collects only direct references, and does not replace the Schema's complete type table.

```gotemplate
{{range .Service.Methods}}
  {{render "rpc.signature" (withRPC $ .)}}
{{end}}
{{define "rpc.signature"}}
  {{.Service.Name}}.{{.RPC.Name}}:
  {{render "type.name" (withTypeRef . .RPC.Request)}}
{{end}}
{{define "type.name"}}{{.TypeRef.RawName}}{{end}}
```

`withRPC` returns a shallow copy, setting Service/RPC and clearing Message/Enum/TypeRef; `withTypeRef` only replaces TypeRef. `render` still passes the unified context and does not compute language names. There is no types.manifest.

## Template Functions and Compatibility with Original Template Bodies

In addition to Go text/template built-in functions, language-rule-free utilities are provided, such as render, withRPC, withTypeRef, dict/list/get/has/set/append, string and integer operations, reverse/sortBy, matches, reachable, tagBytes and layout; see `internal/codegen/functions.go` for full signatures.

`layout` takes template-specified Size/Align/Ptrdata/Number integer descriptors, sorts them stably and returns Fields/Size/Ptrdata; the core knows nothing about the size of any target type. The built-in bundles keep the old 64-bit layout estimation.

To avoid rewriting the old method bodies, a bundle may define `fn/name`. The engine binds it as a function of the same name; the input is still the RenderContext, and actual arguments are placed in Args. Plain text output returns a string; calling `return` can return typed values such as bool/list/dict, without going through an intermediate JSON file.

```gotemplate
{{define "fn/enabled"}}{{return false}}{{end}}
{{define "fn/label"}}{{.Message.Name}}/{{index .Args 0}}{{end}}
{{if enabled}}enabled{{end}}
{{label "writer"}}
```

`return` may only be called once within a template function; it records the result but does not terminate execution early, and cannot be combined with non-whitespace text output. Function/recursive render is limited to 64 levels, a single output is limited to 64 MiB, and unknown fields use missingkey=error. There are no shell, network or arbitrary file read/write functions. `template` calls to ordinary named templates follow standard library semantics.

`memo "functionName"` is an explicitly opted-in file-level computation cache and can only call fn/* within the bundle. During computation only Schema/File/Analysis/Options are passed; other selectors and Args are empty. Within the same Render, results are reused for the same file/Schema/Options, and the cache is cleared on the next Render. Results must be treated as read-only, and callers must not set/append to modify shared objects; if each output needs mutable attributes, create a separate dict. Recursive caching and overriding built-in function names are errors. The built-in bundles only use it to cache the fully built file-level model; message selection still happens in each own context, and arbitrary helpers are not cached implicitly.

The old attribute dictionaries returned by the built-in `model`/`csModel` functions exist only inside templates; field names follow the old template bodies as a compatibility wrapper, not a second Go data model. The old `$` root of RPC is rebound via named templates.

## Minimal External Template Bundle

Create `tpl_config.yaml` with the content `message: message.txt.tpl`, and `message.txt.tpl` with the content:

```gotemplate
{{.File.Package}}.{{.Message.Name}}: {{len .Message.ActiveFields}} fields
```

Run `hulu -src=input.proto -template.dir=<that directory> -out=<new directory>` and you are done; no language identifier is required, and no project mapping is needed. As long as the input does not explicitly enable a capability that the bundle does not provide, the file-level defaults can be used as-is.
