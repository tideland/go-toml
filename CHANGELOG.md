# Changelog

All notable changes to Tideland Go TOML are documented here, newest first.
The format follows [Keep a Changelog](https://keepachangelog.com/) and the
project uses [Semantic Versioning](https://semver.org/).

## Unreleased

### Added

- `API.md`: complete API reference.
- `examples_test.go`: runnable examples shown in the package documentation.

### Changed

- README: removed the Go Report Card badge; added a documentation section.
- Package documentation and README now state that `Config` settings are
  validated but do not yet affect parsing and that `ErrDuplicate` is not yet
  reported; error inspection examples use `errors.As`.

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
