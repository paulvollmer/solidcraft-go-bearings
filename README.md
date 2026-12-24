# solidcraft-go-bearings

[![Go Reference](https://pkg.go.dev/badge/github.com/paulvollmer/solidcraft-go-bearings.svg)](https://pkg.go.dev/github.com/paulvollmer/solidcraft-go-bearings)

Deep-groove ball bearings for [`solidcraft-go`](https://github.com/paulvollmer/solidcraft-go). Each catalog designation is one function that returns a [`*design.Design`](https://pkg.go.dev/github.com/paulvollmer/solidcraft-go/design): an inner ring, an outer ring, and a rubber seal on each face. Balls are omitted unless `WithBalls(true)` is passed to `BearingGeneric`.

Sizes are millimetres. The bearing axis is Z.

![](./ballbearings/generic.png)

## Requirements

- Go 1.27.3 or newer (`go.mod`)
- [`solidcraft-cli`](https://github.com/paulvollmer/solidcraft-go) on `PATH` to build a design or run the tests

## Install

```bash
go get github.com/paulvollmer/solidcraft-go-bearings
```

## Use

`Bearing608` is the 8 × 22 × 7 mm bearing. `design.Build` writes a SolidCraft script when the path ends in `.sc`, and an export such as STEP for other extensions.

```go
package main

import (
	"log"

	"github.com/paulvollmer/solidcraft-go-bearings/ballbearings"
	"github.com/paulvollmer/solidcraft-go/design"
)

func main() {
	bearing := ballbearings.Bearing608()
	if err := design.Build(bearing, "608.sc"); err != nil {
		log.Fatal(err)
	}
}
```

A size that is not in the catalog uses `BearingGeneric` with a `Spec`. Dimensions are millimetres. `NumberOfBalls` is the count of balls placed on `BallPitchDiameter` when balls are enabled. `WithBalls(true)` adds the spheres. Without that option the rings and seals are built alone.

```go
part := ballbearings.BearingGeneric(ballbearings.Spec{
	Description:       "custom",
	Bore:              8,
	OutsideDiameter:   22,
	Width:             7,
	Chamfer:           0.3,
	BallPitchDiameter: 15,
	BallDiameter:      4.06,
	NumberOfBalls:     7,
}, ballbearings.WithBalls(true))
```

A catalog size uses the same function. `Bearing608` passes `Spec608` to `BearingGeneric`:

```go
bearing := ballbearings.BearingGeneric(ballbearings.Spec608(), ballbearings.WithBalls(true))
```

The function name is `Bearing` plus the designation: `625` is `Bearing625`, `6204` is `Bearing6204`.

`Spec` plus the designation returns those catalog dimensions as a copy. Another assembly reads bore, outside diameter, or width from that value, then builds the part with `Bearing`:

```go
width := ballbearings.Spec6908().Width
bore := ballbearings.Spec6908().Bore
bearing := ballbearings.Bearing6908()
```

## Model

Rings and balls use `metals.Steel1045`. Both seals use `polymers.RubberNbr`. The document revision is `solidcraftgobearings.Version` (`v0.1.0`).

With `WithBalls(true)`, ball centres lie on `BallPitchDiameter`, in the mid-plane. Ring lands are derived from `(Bore + OutsideDiameter) / 2` and leave 0.15 mm of radial gap to the balls, so the plain tubes do not cut the spheres. That gap is not the bearing's internal clearance. The lands are sized the same way when the balls are omitted. Each seal is a 0.4 mm disc, set 0.3 mm in from the face, with 0.15 mm of radial gap to the lands.

`Chamfer` is a 45 degree bevel on all four circular edges of the inner ring and the outer ring. The seals stay sharp. `WithChamfer(false)` leaves those edges square. The bevel stays on when the option is omitted.

Bore, outside diameter, width, and chamfer follow the ISO 15 / JIS B 1512 sizes used by the [Orinovate ball-bearing generator](https://quote.orinovate.com/library/en/3d/bearing). Ball pitch diameter is `(D + d) / 2`. Ball diameter is `min(0.29 × (D − d), 0.75 × B)`, and the ball count is `max(3, floor(π × Dpw / (1.6 × Dw)))`. Those two values are estimates for a visual model. A real bearing of the same number can use a different ball size and count.

## Spec fields

`internal/gen/specs.yaml` is the catalog. One list entry is one designation.

| Field | Unit | Meaning |
| --- | --- | --- |
| `name` | | Designation. Becomes the file `ballbearings/<name>.go`, `Spec<name>`, and `Bearing<name>`. |
| `description` | | Label such as `625 (5 × 16 × 5)`. The generated function stores `name` in `Spec.Description`. |
| `bore` | mm | Shaft diameter, `d`. |
| `outside_diameter` | mm | Outside diameter, `D`. |
| `width` | mm | Width, `B`. |
| `chamfer` | mm | Corner size `r`. A 45 degree bevel on both rings. |
| `ball_pitch_diameter` | mm | Diameter of the circle through the ball centres. |
| `ball_diameter` | mm | Estimated ball diameter. |
| `number_of_balls` | | Estimated ball count. |

## Layout

```
internal/gen/specs.yaml      catalog
internal/gen/main.go         generator
ballbearings/<name>.go      generated constructor; do not edit
ballbearings/<name>_test.go
ballbearings/generic.go     shared model; edit this
ballbearings/generic_test.go
version.go                   module version written into document metadata
```

## Regenerate

```bash
make gen
```

That builds `internal/gen` and rewrites one constructor and one test per catalog entry. The same command is `go run ./internal/gen`. Generated files start with `// Code generated by internal/gen. DO NOT EDIT.`

`make clear` deletes the `internal/gen/gen` binary, every generated constructor, and every generated test. `generic.go` and `generic_test.go` stay.

`make test` runs `go test -count=1 ./...`. Each variant test builds `ballbearings/<name>.sc` and `ballbearings/<name>-without-balls.sc`, and renders the matching `.png` files. The generic test writes `generic.sc`, `generic-without-balls.sc`, and the matching `.png` files. Those tests need `solidcraft-cli`. On a pull request, CI writes `report.md`, references each `.png` from that report, and attaches the file.

## Add a bearing

1. Add an entry to `internal/gen/specs.yaml`. `name` must be a safe file name and unique in the file. Fill every numeric field.
2. Run `make gen`.
3. Commit the spec together with `ballbearings/<name>.go` and `ballbearings/<name>_test.go`.

## Inventory

79 deep-groove ball bearings. Sizes are bore × outside diameter × width.

### 60 miniature (6)

| Designation | Size (d × D × B) | Function |
| --- | --- | --- |
| `604` | 4 × 12 × 4 mm | `Bearing604` |
| `605` | 5 × 14 × 5 mm | `Bearing605` |
| `606` | 6 × 17 × 6 mm | `Bearing606` |
| `607` | 7 × 19 × 6 mm | `Bearing607` |
| `608` | 8 × 22 × 7 mm | `Bearing608` |
| `609` | 9 × 24 × 7 mm | `Bearing609` |

### 62 miniature (6)

| Designation | Size (d × D × B) | Function |
| --- | --- | --- |
| `623` | 3 × 10 × 4 mm | `Bearing623` |
| `624` | 4 × 13 × 5 mm | `Bearing624` |
| `625` | 5 × 16 × 5 mm | `Bearing625` |
| `626` | 6 × 19 × 6 mm | `Bearing626` |
| `627` | 7 × 22 × 7 mm | `Bearing627` |
| `629` | 9 × 26 × 8 mm | `Bearing629` |

### 63 miniature (2)

| Designation | Size (d × D × B) | Function |
| --- | --- | --- |
| `634` | 4 × 16 × 5 mm | `Bearing634` |
| `635` | 5 × 19 × 6 mm | `Bearing635` |

### 68 extra-thin miniature (7)

| Designation | Size (d × D × B) | Function |
| --- | --- | --- |
| `683` | 3 × 7 × 3 mm | `Bearing683` |
| `684` | 4 × 9 × 4 mm | `Bearing684` |
| `685` | 5 × 11 × 5 mm | `Bearing685` |
| `686` | 6 × 13 × 5 mm | `Bearing686` |
| `687` | 7 × 14 × 5 mm | `Bearing687` |
| `688` | 8 × 16 × 5 mm | `Bearing688` |
| `689` | 9 × 17 × 5 mm | `Bearing689` |

### 69 thin miniature (7)

| Designation | Size (d × D × B) | Function |
| --- | --- | --- |
| `693` | 3 × 8 × 4 mm | `Bearing693` |
| `694` | 4 × 11 × 4 mm | `Bearing694` |
| `695` | 5 × 13 × 4 mm | `Bearing695` |
| `696` | 6 × 15 × 5 mm | `Bearing696` |
| `697` | 7 × 17 × 5 mm | `Bearing697` |
| `698` | 8 × 19 × 6 mm | `Bearing698` |
| `699` | 9 × 20 × 6 mm | `Bearing699` |

### 6000 extra-light (11)

| Designation | Size (d × D × B) | Function |
| --- | --- | --- |
| `6000` | 10 × 26 × 8 mm | `Bearing6000` |
| `6001` | 12 × 28 × 8 mm | `Bearing6001` |
| `6002` | 15 × 32 × 9 mm | `Bearing6002` |
| `6003` | 17 × 35 × 10 mm | `Bearing6003` |
| `6004` | 20 × 42 × 12 mm | `Bearing6004` |
| `6005` | 25 × 47 × 12 mm | `Bearing6005` |
| `6006` | 30 × 55 × 13 mm | `Bearing6006` |
| `6007` | 35 × 62 × 14 mm | `Bearing6007` |
| `6008` | 40 × 68 × 15 mm | `Bearing6008` |
| `6009` | 45 × 75 × 16 mm | `Bearing6009` |
| `6010` | 50 × 80 × 16 mm | `Bearing6010` |

### 6200 light (11)

| Designation | Size (d × D × B) | Function |
| --- | --- | --- |
| `6200` | 10 × 30 × 9 mm | `Bearing6200` |
| `6201` | 12 × 32 × 10 mm | `Bearing6201` |
| `6202` | 15 × 35 × 11 mm | `Bearing6202` |
| `6203` | 17 × 40 × 12 mm | `Bearing6203` |
| `6204` | 20 × 47 × 14 mm | `Bearing6204` |
| `6205` | 25 × 52 × 15 mm | `Bearing6205` |
| `6206` | 30 × 62 × 16 mm | `Bearing6206` |
| `6207` | 35 × 72 × 17 mm | `Bearing6207` |
| `6208` | 40 × 80 × 18 mm | `Bearing6208` |
| `6209` | 45 × 85 × 19 mm | `Bearing6209` |
| `6210` | 50 × 90 × 20 mm | `Bearing6210` |

### 6300 medium (11)

| Designation | Size (d × D × B) | Function |
| --- | --- | --- |
| `6300` | 10 × 35 × 11 mm | `Bearing6300` |
| `6301` | 12 × 37 × 12 mm | `Bearing6301` |
| `6302` | 15 × 42 × 13 mm | `Bearing6302` |
| `6303` | 17 × 47 × 14 mm | `Bearing6303` |
| `6304` | 20 × 52 × 15 mm | `Bearing6304` |
| `6305` | 25 × 62 × 17 mm | `Bearing6305` |
| `6306` | 30 × 72 × 19 mm | `Bearing6306` |
| `6307` | 35 × 80 × 21 mm | `Bearing6307` |
| `6308` | 40 × 90 × 23 mm | `Bearing6308` |
| `6309` | 45 × 100 × 25 mm | `Bearing6309` |
| `6310` | 50 × 110 × 27 mm | `Bearing6310` |

### 6800 extra-thin (9)

| Designation | Size (d × D × B) | Function |
| --- | --- | --- |
| `6800` | 10 × 19 × 5 mm | `Bearing6800` |
| `6801` | 12 × 21 × 5 mm | `Bearing6801` |
| `6802` | 15 × 24 × 5 mm | `Bearing6802` |
| `6803` | 17 × 26 × 5 mm | `Bearing6803` |
| `6804` | 20 × 32 × 7 mm | `Bearing6804` |
| `6805` | 25 × 37 × 7 mm | `Bearing6805` |
| `6806` | 30 × 42 × 7 mm | `Bearing6806` |
| `6807` | 35 × 47 × 7 mm | `Bearing6807` |
| `6808` | 40 × 52 × 7 mm | `Bearing6808` |

### 6900 thin (9)

| Designation | Size (d × D × B) | Function |
| --- | --- | --- |
| `6900` | 10 × 22 × 6 mm | `Bearing6900` |
| `6901` | 12 × 24 × 6 mm | `Bearing6901` |
| `6902` | 15 × 28 × 7 mm | `Bearing6902` |
| `6903` | 17 × 30 × 7 mm | `Bearing6903` |
| `6904` | 20 × 37 × 9 mm | `Bearing6904` |
| `6905` | 25 × 42 × 9 mm | `Bearing6905` |
| `6906` | 30 × 47 × 9 mm | `Bearing6906` |
| `6907` | 35 × 55 × 10 mm | `Bearing6907` |
| `6908` | 40 × 62 × 12 mm | `Bearing6908` |

## License

[MIT](LICENSE-MIT) or [Apache 2.0](LICENSE-APACHE), at your option.
