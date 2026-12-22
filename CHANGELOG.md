# Changelog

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
