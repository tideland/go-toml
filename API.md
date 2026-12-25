# Tideland Go TOML - API Reference

This document is the reference for the Tideland Go TOML package API. For an overview see the [README](README.md), for runnable usage examples the [package documentation](https://pkg.go.dev/tideland.dev/go/toml) (`examples_test.go`).

## Table of Contents

- [Parsing](#parsing)
- [Configuration](#configuration)
- [Document](#document)
- [Section](#section)
- [Path Syntax](#path-syntax)
- [Values](#values)
- [Error Handling](#error-handling)
- [Lexer](#lexer)

---

## Parsing

### `toml.Parse(filepath string) (*Document, error)`

Reads and parses a TOML file.

**Returns:** the `*Document`, or a `*ParseError` with code `ErrIO` if the file cannot be read, or `ErrSyntax` for invalid content.

```go
doc, err := toml.Parse("config.toml")
if err != nil {
    log.Fatal(err)
}
```

### `toml.ParseString(input, filepath string) (*Document, error)`

Parses TOML from memory. `filepath` is only used as the document's name in `Document.Path()` and in error messages.

```go
doc, err := toml.ParseString("answer = 42\n", "inline")
```

### `toml.ParseWithConfig(filepath string, cfg *Config) (*Document, error)`

Parses a file with the given configuration. A `nil` configuration uses the defaults. An invalid configuration returns a `*ParseError` with code `ErrInvalid`.

### `toml.ParseStringWithConfig(input, filepath string, cfg *Config) (*Document, error)`

Like `ParseWithConfig`, but parses from memory.

---

## Configuration

### `toml.NewConfig() *Config`

Creates a configuration with the defaults: strict `false`, duplicate keys not allowed, maximum depth `100`.

### Builder Methods

All setters return the `*Config` for chaining.

| Method | Description |
|---|---|
| `SetStrict(strict bool)` | Additionally rejects trailing commas in inline tables. |
| `SetAllowDuplicateKeys(allow bool)` | Whether later duplicate keys, redefined tables and key/table conflicts are accepted instead of reported as `ErrDuplicate`. Strict mode ignores this. |
| `SetMaxDepth(depth int)` | Maximum nesting of arrays, inline tables and table paths. Values below `1` are recorded as a configuration error. |

### Accessors

`Strict() bool`, `AllowDuplicateKeys() bool`, `MaxDepth() int`.

### `.Validate() error` / `.Error() error`

Return the accumulated configuration errors, or `nil`. `Error` is an alias of `Validate`.

```go
cfg := toml.NewConfig().SetStrict(true).SetMaxDepth(50)
if err := cfg.Validate(); err != nil {
    log.Fatal(err)
}
doc, err := toml.ParseWithConfig("config.toml", cfg)
```

---

## Document

`*Document` is the result of parsing. It resolves dot-notation paths from the root and also exposes the top-level structure.

| Method | Description |
|---|---|
| `Path() string` | The source path given to the parser. |
| `Root() *Section` | The root section. |
| `Has(path string) bool` | Whether the path resolves to a value. |
| `Lookup(parts ...string) (*Value, error)` | Value by explicit key parts; reaches keys containing dots or empty keys. |
| `HasKeys(parts ...string) bool` | Whether the key parts resolve. |
| `Keys() []string` | Sorted top-level keys. |
| `Sections() []string` | Sorted top-level section names. Table arrays are not listed here. |
| `Section(name string) (*Section, error)` | A top-level section. |
| `TableArray(name string) ([]*Section, error)` | A top-level array of tables. |
| `GetString(path string) (string, error)` | String value. |
| `GetInt(path string) (int64, error)` | Integer value. |
| `GetFloat(path string) (float64, error)` | Float value. |
| `GetBool(path string) (bool, error)` | Boolean value. |
| `GetTime(path string) (time.Time, error)` | Datetime value. |
| `GetArray(path string) ([]*Value, error)` | Array value; elements keep their kind. |

**Errors:** `ErrInvalidPath` for an empty path or an invalid index, `ErrNotFound` for a missing section or key, `ErrType` if the value has another type.

```go
host, err := doc.GetString("server.host")
port, err := doc.GetInt("server.port")
```

---

## Section

`*Section` is a table inside the document, including the elements of table arrays.

| Method | Description |
|---|---|
| `Name() string` | The section name (empty for the root). |
| `FullPath() []string` | Names from the root to this section. |
| `Parent() *Section` | The parent section (`nil` for the root). |
| `Has(key string) bool` | Whether the key exists in this section. |
| `Keys() []string` | Sorted keys of this section. |
| `Sections() []string` | Sorted names of subsections. |
| `Section(name string) (*Section, error)` | A subsection. |
| `TableArray(name string) ([]*Section, error)` | An array of tables in this section. |
| `TableArrays() []string` | Sorted names of table arrays in this section. |
| `Get(key string) (*Value, error)` | The raw `*Value` of a key. |
| `GetString/GetInt/GetFloat/GetBool/GetTime/GetArray(key string)` | Typed access by plain key (no dots). |

```go
server, _ := doc.Section("server")
timeout, _ := server.GetInt("timeout")

backends, _ := doc.TableArray("backends")
for _, b := range backends {
    name, _ := b.GetString("name")
    fmt.Println(name)
}
```

---

## Path Syntax

Paths are keys separated by dots. All parts but the last name sections, the last part names the key:

```
server.tls.enabled
```

Dotted keys such as `a.b = 1` and tables such as `[a.b]` both create sections, so `a.b` is addressed the same way. Paths also descend into inline tables, and numeric parts index table arrays and arrays:

```
backends.1.name
```

Keys that contain dots or are empty cannot be written as a dot path. Use `Document.Lookup` with explicit parts, e.g. `doc.Lookup("dotted", "a.b")`.

---

## Values

TOML types map to Go types as follows:

| TOML | `ValueKind` | Go type |
|---|---|---|
| String (all four forms) | `KindString` | `string` |
| Integer (decimal, hex, octal, binary) | `KindInteger` | `int64` |
| Float (including `inf`, `nan`) | `KindFloat` | `float64` |
| Boolean | `KindBoolean` | `bool` |
| Datetime (offset, local) | `KindDatetime` | `time.Time` |
| Array | `KindArray` | `[]*Value` |
| Inline table | `KindTable` | `map[string]*Value` |

### `toml.Value`

`Value` carries a kind and a raw value.

| Function / Method | Description |
|---|---|
| `NewValue(kind, raw)` | Creates a value of the given kind. |
| `NewLocalDatetimeValue(t, dk)` | Creates a datetime value of the given `DatetimeKind`. |
| `NewStringValue`, `NewIntegerValue`, `NewFloatValue`, `NewBooleanValue`, `NewDatetimeValue`, `NewArrayValue`, `NewTableValue` | Typed constructors. |
| `Kind() ValueKind` | The kind of the value. |
| `DatetimeKind() DatetimeKind` | For datetimes: `OffsetDatetime`, `LocalDatetime`, `LocalDate` or `LocalTime`. Local values use UTC in the `time.Time`. |
| `Raw() any` | The raw Go value. |
| `String()`, `Int()`, `Float()`, `Bool()`, `Time()`, `Array()`, `Table()` | Typed access, `ErrType` on mismatch. `Array` returns `[]*Value`. |

`DatetimeKind.String()` returns `"offset datetime"`, `"local datetime"`, `"local date"` or `"local time"`. `ValueKind.String()` returns `"string"`, `"integer"`, `"float"`, `"boolean"`, `"datetime"`, `"array"` or `"table"`.

---

## Error Handling

### `toml.ParseError`

Errors returned by the package are `*ParseError` values (as `error`); use `errors.As` to inspect them.

| Field | Description |
|---|---|
| `Op` | The failed operation, e.g. `parse`, `get`, `resolve`, `section`. |
| `Path` | File path or TOML path where it happened. |
| `Line`, `Col` | Location in the input, `0` if not applicable. |
| `Err` | The underlying error (`Unwrap` returns it). |
| `Code` | The `ErrorCode`. |

Constructors: `NewError(op, err, code)`, `NewErrorWithPath(op, path, err, code)`, `NewErrorWithLocation(op, path, line, col, err, code)`.

### `toml.ErrorCode`

| Code | `String()` | Meaning |
|---|---|---|
| `ErrNone` | `none` | No error. |
| `ErrSyntax` | `syntax` | Invalid TOML. |
| `ErrType` | `type` | Value has another type than requested. |
| `ErrNotFound` | `not found` | Key, section or table array missing. |
| `ErrDuplicate` | `duplicate` | Duplicate key, redefined table or key/table conflict, unless `AllowDuplicateKeys` is set. |
| `ErrInvalidPath` | `invalid path` | Empty or unsupported path. |
| `ErrIO` | `io` | File could not be read. |
| `ErrInvalid` | `invalid` | Invalid configuration. |

```go
doc, err := toml.Parse("bad.toml")
var perr *toml.ParseError
if errors.As(err, &perr) {
    fmt.Printf("%s:%d:%d: %v (%v)\n", perr.Path, perr.Line, perr.Col, perr.Err, perr.Code)
}
```

---

## Lexer

The tokenizer used by the parser is public.

### `toml.NewLexer(input string) *Lexer`

### `(*Lexer).NextToken() (Token, error)`

Returns the next token; `Kind` is `TokenEOF` at the end of the input. Lexical errors are returned as `*ParseError`.

`Token` has the fields `Kind TokenKind`, `Value string`, `Line int` and `Col int`.

`TokenKind` values: `TokenEOF`, `TokenKey`, `TokenEquals`, `TokenString`, `TokenInteger`, `TokenFloat`, `TokenBoolean`, `TokenDatetime`, `TokenLeftBracket`, `TokenRightBracket`, `TokenLeftBrace`, `TokenRightBrace`, `TokenComma`, `TokenDot`, `TokenNewline`.
