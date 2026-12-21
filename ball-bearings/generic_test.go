package ballbearings_test

import (
	"testing"

	sc "github.com/paulvollmer/solidcraft-go"
	"github.com/paulvollmer/solidcraft-go/design"

	ballbearings "github.com/paulvollmer/solidcraft-go-bearings/ball-bearings"
)

func TestBuildGeneric(t *testing.T) {
	spec := ballbearings.Spec{
		Description:       "test",
		Bore:              5.0,
		OutsideDiameter:   16.0,
		Width:             5.0,
		Chamfer:           0.3,
		BallPitchDiameter: 10.5,
		BallDiameter:      3.19,
		NumberOfBalls:     6,
	}

	t.Run("with balls", func(t *testing.T) {
		genericBearing := ballbearings.BearingGeneric(spec, ballbearings.WithBalls(true))

		err := design.Build(genericBearing, "./generic.sc")
		if err != nil {
			t.Errorf("failed to build BearingGeneric %v", err)
		}

		err = sc.Render(genericBearing, "./generic.png", &sc.RenderOptions{Width: 960, Height: 600})
		if err != nil {
			t.Errorf("failed to render BearingGeneric %v", err)
		}
	})

	t.Run("without balls", func(t *testing.T) {
		genericBearing := ballbearings.BearingGeneric(spec, ballbearings.WithBalls(false), ballbearings.WithChamfer(false))

		err := design.Build(genericBearing, "./generic-without-balls.sc")
		if err != nil {
			t.Errorf("failed to build BearingGeneric %v", err)
		}

		err = sc.Render(genericBearing, "./generic-without-balls.png", &sc.RenderOptions{Width: 960, Height: 600})
		if err != nil {
			t.Errorf("failed to render BearingGeneric %v", err)
		}
	})
}
