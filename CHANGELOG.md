# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `Spec<name>()` returns the catalog dimensions for that designation as a copy. `Bearing<name>` builds from that spec. Another assembly can read `Spec6908().Bore`, `OutsideDiameter`, or `Width` without rebuilding the part.

### Changed

- The catalog package directory is `ballbearings`. Import `github.com/paulvollmer/solidcraft-go-bearings/ballbearings`.
- The README shows a catalog spec passed to `BearingGeneric`, for example `BearingGeneric(Spec608(), WithBalls(true))`. `Bearing608` is that call.
- Require [solidcraft-go](https://github.com/paulvollmer/solidcraft-go) `v0.0.0-20261224231231-f30b319f173d` and [solidcraft-go-materials](https://github.com/paulvollmer/solidcraft-go-materials) `v0.1.0`.

## [0.1.0] - 2026-12-22

### Added

- Deep-groove ball bearings for [solidcraft-go](https://github.com/paulvollmer/solidcraft-go). Each catalog designation is `Bearing<name>` and returns a `*design.Design`: an inner ring, an outer ring, and a rubber seal on each face. Sizes are millimetres. The bearing axis is Z.
- `BearingGeneric` builds a size that is not in the catalog from a `Spec` (bore, outside diameter, width, chamfer, ball pitch diameter, ball diameter, and ball count).
- `WithBalls(true)` adds the ball spheres. Balls are omitted unless that option is passed.
- `WithChamfer` controls the 45 degree bevel on the four circular edges of both rings. The bevel stays on unless `WithChamfer(false)` is passed. Seals stay sharp.
- Catalog of 79 ISO 15 / JIS B 1512 sizes in `internal/gen/specs.yaml`: 60, 62, and 63 miniature; 68 extra-thin miniature; 69 thin miniature; 6000 extra-light; 6200 light; 6300 medium; 6800 extra-thin; and 6900 thin. Bore, outside diameter, width, and chamfer follow those sizes. Ball pitch diameter is `(D + d) / 2`. Ball diameter and ball count are visual estimates.
- Rings and balls use `metals.Steel1045`. Both seals use `polymers.RubberNbr`. The document revision is `solidcraftgobearings.Version`.
- `make gen` (`go run ./internal/gen`) rewrites one constructor and one test per catalog entry. `make clear` removes the generator binary and those generated files. `make test` runs `go test -count=1 ./...` and needs `solidcraft-cli` on `PATH`.
- GitHub Actions runs the tests on pull requests and publishes the rendered screenshots as artifacts.
- Dual license: [MIT](LICENSE-MIT) or [Apache 2.0](LICENSE-APACHE).

[Unreleased]: https://github.com/paulvollmer/solidcraft-go-bearings/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/paulvollmer/solidcraft-go-bearings/releases/tag/v0.1.0
