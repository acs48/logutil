# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
While the version is below 1.0.0, the public API may still change; every
breaking change is recorded here explicitly.

## [Unreleased]

## [0.1.2] - 2026-12-12

### Added

- This changelog.

### Changed

- `go` directive in `go.mod` lowered to `go 1.22` to widen the toolchain
  range that can consume the module; CI now also builds and tests against
  Go 1.22.x.

## [0.1.1] - 2026-12-12

### Added

- `Llongfile` / `Lshortfile` flags now emit the caller's `file:line` in the
  std-style header; `Lshortfile` wins when both are set, as in the standard
  package.
- CI workflow (GitHub Actions): gofmt check, `go vet`, `go build` and
  `go test -race` on Ubuntu and Windows.
- `.gitattributes` normalizing line endings (LF stored; LF for Go sources).

## [0.1.0] - 2026-12-12

### Fixed

- The std-compatible layer no longer captures the global logger at program
  start; it resolves `GetGlobalLogger()` at call time, so `SetGlobalLogger`
  works whenever the application configures it (previously, std-style logs
  were silently discarded).
- Loggers with their own output writer no longer mutate the shared backend's
  output; they write directly to their writer (stdlib semantics).
- `SetLevel` now takes effect for the Print/Fatal/Panic families.

### Added

- `SetSource` (per logger) and `SetGlobalStdSource` (package level) to label
  std-style log entries routed through the pipeline.
- Sample sub-packages in `examples/` (native and std-compatible) and a
  concurrent goroutine phase, verified clean under `-race`.

### Changed

- The package-level std logger now starts with no header flags (`flags == 0`)
  because the logutil backend already stamps timestamp, level and source;
  `New()` continues to use exactly the flags passed to it.

## [0.0.1] - 2026-12-12

### Added

- Initial public release as a Go module
  (`github.com/acs48/logutil`).
- Core single-pipeline design: sub-packages emit source-tagged messages
  through the global logger; only the application configures output,
  minimum level and per-source filtering.
- `Logger` interface with `SimpleLogger`, `BufferLogger` and
  `CallbackLogger` backends; levels, filters and package-level helpers.
- Standard-`log` compatibility layer (shipped experimental; fixed in 0.1.0).
- Unit tests for the native API and the compatibility layer, race-clean.

[Unreleased]: https://github.com/acs48/logutil/compare/v0.1.2...HEAD
[0.1.2]: https://github.com/acs48/logutil/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/acs48/logutil/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/acs48/logutil/compare/v0.0.1...v0.1.0
[0.0.1]: https://github.com/acs48/logutil/releases/tag/v0.0.1
