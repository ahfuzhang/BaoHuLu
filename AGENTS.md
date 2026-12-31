# AGENTS.md

Rules for coding agents (and people) who change BaoHuLu.

## Correctness first, then performance

> 不能为了提升性能而牺牲格式校验的严谨性。一定要正确，在正确的基础上提升性能。
>
> Never trade validation strictness for speed. Be correct first, then make it fast.

Every decoder that BaoHuLu ships or generates (Go, C#, Rust; JSON, protobuf, YAML,
URL-encoded) must reject every input that is invalid for its format, and must return the
exact value for every valid input. Speed is only gained on top of that.

- **The specification is the reference, not another library.** For JSON that is RFC 8259;
  for field values it is the protobuf JSON mapping plus the extensions BaoHuLu documents.
  "Behaves like fastjson / encoding/json / X" is not a correctness argument: libraries have
  their own leniencies. valyala/fastjson, for example, accepts `1.`, `.5`, `01`, `+inf`,
  invalid escapes, raw control characters and invalid UTF-8, and never checks the numbers
  of the values it skips.
- **A fast path takes only input that is certainly valid.** It accepts a subset of what the
  full grammar accepts, with the same result; everything else, valid or not, goes to the
  checked path. A shortcut must never be the thing that decides input is valid.
- **Skipped data is validated too.** Unknown members and other skipped values are checked
  with the full grammar (strings, escapes, UTF-8, numbers, structure, depth), not only
  scanned for their end.
- **No silent coercion.** An integer out of the field range is an error, never truncated.
  A finite number too large for a float field is an error, never Inf. A fraction for an
  integer field is an error. Floats are rounded correctly to the field type: no
  `mantissa * 10^exp` approximations, no decimal -> float64 -> float32 double rounding.
- **Extensions are explicit and minimal.** A non-standard form is accepted only if
  BaoHuLu itself writes it (for example bare `NaN`, `+Inf`, `-Inf` from Go ToJSON), only in
  that exact spelling, and it is documented in the decoder's package comment.
- **Tests prove strictness, not only parity.**
  - A table of invalid inputs that must be rejected: number grammar, literals, strings
    (escapes, control bytes, UTF-8), structure, ranges. Test each one as a field value, as
    an unknown member and nested in an array.
  - A differential test and a fuzz target against an independent reference written from
    the specification. Where possible, check the reference itself against the standard
    library (for example `encoding/json` plus `utf8.Valid`).
  - For every fast path, put the lenient variant in on purpose (mutation) and confirm a
    test fails, then take it out.
- **Performance numbers come with the correctness evidence:** which tests and how long a
  fuzz run passed.

`dependencies/golang/jsonscan` (its package comment and `jsonscan_test.go`) shows the
pattern.

### Known gaps

- The Go FromJSON path built on `dependencies/golang/fastjson` and `fastfloat` (every
  message that is not a value-type message, and value-type messages nested inside them)
  still has the fastjson leniencies listed above, plus int32/uint32/enum truncation and
  inexact exponent parsing. Do not copy its behavior; fix it to the rules above.
