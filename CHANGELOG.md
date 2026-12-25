# Changelog

All notable changes to Tideland Go TOML are documented here, newest first.
The format follows [Keep a Changelog](https://keepachangelog.com/) and the
project uses [Semantic Versioning](https://semver.org/).

## Unreleased

### Breaking changes

- `Value.Array`, `Section.GetArray`, `Document.GetArray` return `[]*Value`
  instead of `[]any`; `NewArrayValue` takes `[]*Value`. Array elements keep
  their kind, inline tables in arrays are `KindTable` values.
- `ParseWithConfig` moved from `config.go` to `parser.go` and now honors the
  configuration. Duplicate keys, redefined tables and key/table conflicts
  are errors (`ErrDuplicate`) unless `AllowDuplicateKeys` is set.
- Bare keys are ASCII only (`A-Za-z0-9_-`), as the TOML spec demands.
- `MaxDepth` is enforced (default 100) for arrays, inline tables and table
  paths.

### Added

- `API.md`: complete API reference.
- `examples_test.go`: runnable examples shown in the package documentation.
- `ParseStringWithConfig`.
- `DatetimeKind` (`OffsetDatetime`, `LocalDatetime`, `LocalDate`,
  `LocalTime`), `Value.DatetimeKind`, `NewLocalDatetimeValue`.
- `Document.Lookup`, `Document.HasKeys` for keys that dot paths cannot
  address (dots in keys, empty keys); `Document.Root`, `Section.Get`,
  `Section.TableArrays`.
- Dot paths descend into table array elements (`items.1.name`), inline
  tables and arrays.
- Dotted keys in inline tables.
- Strict mode rejects trailing commas in inline tables.
- Fuzz tests (`FuzzParseString`, `FuzzLexer`) and negative tests.

### Fixed

- `\uXXXX` / `\UXXXXXXXX` escapes were not decoded.
- Date-times with a space separator, strict date-time validation.
- `+inf` / `-inf`, bare keys like `1234`, `1.2`, `-key`, `2001-02-03`.
- Missing separators (`a=1 b=2`, `[1 2]`, `{x=1 y=2}`) were accepted.
- Leading zeros, bad underscores, empty `0x`, signed hex were accepted.
- Control characters in strings and comments, bare CR and invalid UTF-8
  were accepted.
- Multi-line strings: quotes before the closing delimiter, CRLF, backslash
  followed by blanks at a line end.
- `[ [t]]` and `[[t] ]` were accepted.
- Deeply nested input could overflow the stack.
- Lexer errors lacked the file path; table array elements had no name.

### Removed

- `HOWTO.md`, replaced by `API.md` and the examples.

## v0.1.0 — 2026-01-05

Initial release.

### Added

- Read-only parser for TOML v1.0.0: `Parse` reads a file, `ParseString`
  parses a string, `ParseWithConfig` applies a `Config`.
- Support for all TOML data types, tables, inline tables, arrays of tables
  and arrays.
- Navigable `Document` and `Section` types with flat dot-notation access
  (`doc.GetString("server.host")`) and hierarchical access (`Section`,
  `TableArray`, `Keys`, `Sections`, `Has`).
- Type-safe accessors `GetString`, `GetInt`, `GetFloat`, `GetBool`,
  `GetTime` and `GetArray` that return errors on missing keys or type
  mismatches.
- `Config` with strict mode, duplicate key handling and a maximum nesting
  depth.
- Error reporting with `ParseError`, including error codes, the file path
  and line and column for parse errors; errors support `errors.Is` and
  `errors.As`.
- Public `Lexer` and token types.
- `README.md`, `HOWTO.md` and package documentation; BSD license; Makefile.
- No external runtime dependencies; unit tests with more than 90 % coverage.
