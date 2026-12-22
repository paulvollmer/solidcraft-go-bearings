package ballbearings

import (
	"fmt"
	"math"

	sc "github.com/paulvollmer/solidcraft-go"
	"github.com/paulvollmer/solidcraft-go-materials/metals"
	"github.com/paulvollmer/solidcraft-go-materials/polymers"
	"github.com/paulvollmer/solidcraft-go/commands/document"
	"github.com/paulvollmer/solidcraft-go/commands/material"
	"github.com/paulvollmer/solidcraft-go/commands/solid"
	"github.com/paulvollmer/solidcraft-go/design"

	solidcraftgobearings "github.com/paulvollmer/solidcraft-go-bearings"
)

type Spec struct {
	// Description of the bearing specification
	Description string

	// Bore in mm
	Bore float64

	// OutsideDiameter in mm
	OutsideDiameter float64

	// Width in mm
	Width float64

	// Chamfer in mm. A 45 degree bevel on both faces of the inner and outer rings.
	Chamfer float64

	// BallPitchDiameter in mm
	BallPitchDiameter float64

	// BallDiameter in mm
	BallDiameter float64

	// NumberOfBalls of the bearing
	NumberOfBalls int
}

func BearingGeneric(spec Spec, opts ...Option) *design.Design {
	cfg := newOptions(opts...)

	steel := metals.Steel1045()
	nbr := polymers.RubberNbr()

	half := spec.Width / 2

	// landClearance is the radial gap from a ball to each ring land.
	// It keeps the plain tubes off the balls. It is not the bearing's
	// internal clearance.
	landClearance := 0.15

	// pitchDiameter is (d + D) / 2. The ball centres lie on this circle,
	// in the mid-plane of the bearing.
	pitchDiameter := (spec.Bore + spec.OutsideDiameter) / 2

	// innerOuterDiameter is the inner ring's outside land.
	innerOuterDiameter := pitchDiameter - spec.BallDiameter - 2*landClearance

	// outerInnerDiameter is the outer ring's inside land.
	outerInnerDiameter := pitchDiameter + spec.BallDiameter + 2*landClearance

	// sealLandClearance is the radial gap from a seal to each ring land.
	sealLandClearance := 0.15

	// sealInnerDiameter and sealOuterDiameter leave that gap on both lands.
	sealInnerDiameter := innerOuterDiameter + 2*sealLandClearance
	sealOuterDiameter := outerInnerDiameter - 2*sealLandClearance

	// sealThickness is the disc thickness of each rubber seal.
	sealThickness := 0.4

	// sealInset is how far the outer face of a seal sits inside the bearing face.
	sealInset := 0.3

	part := design.NewDesign().
		DocumentMetadataSet(document.MetadataSet{
			Values: map[string]any{
				"description": fmt.Sprintf("Ball Bearing %s", spec.Description),
				"revision":    solidcraftgobearings.Version,
			},
		}).
		MaterialCreate(steel).
		MaterialCreate(nbr)

	ringChamfer := 0.0
	if cfg.chamfer {
		ringChamfer = spec.Chamfer
	}

	// outer ring
	nameOuterRing := "outer-ring"
	part = addRing(part, nameOuterRing, spec.OutsideDiameter, outerInnerDiameter, -half, spec.Width, ringChamfer)

	// inner ring
	nameInnerRing := "inner-ring"
	part = addRing(part, nameInnerRing, innerOuterDiameter, spec.Bore, -half, spec.Width, ringChamfer)

	// seal wing positive
	nameSealPos := "seal-pos"
	part = addRing(part, nameSealPos, sealOuterDiameter, sealInnerDiameter, half-sealInset-sealThickness, sealThickness, 0)

	// seal wing negative
	nameSealNeg := "seal-neg"
	part = addRing(part, nameSealNeg, sealOuterDiameter, sealInnerDiameter, -half+sealInset, sealThickness, 0)

	steelBodies := []string{nameOuterRing, nameInnerRing}
	if cfg.balls {
		radius := spec.BallPitchDiameter / 2
		for i := 0; i < spec.NumberOfBalls; i++ {
			name := fmt.Sprintf("ball-%d", i+1)
			angle := 2 * math.Pi * float64(i) / float64(spec.NumberOfBalls)
			part = part.SolidSphere(solid.Sphere{
				Name:     name,
				BodyName: name,
				Center:   sc.Pt3MM(radius*math.Cos(angle), radius*math.Sin(angle), 0),
				Diameter: sc.MM(spec.BallDiameter),
			})
			steelBodies = append(steelBodies, name)
		}
	}

	part.
		MaterialAssign(material.Assign{
			Bodies:   sc.Names(steelBodies...),
			Material: steel.Name,
		}).
		MaterialAssign(material.Assign{
			Bodies:   sc.Names(nameSealPos, nameSealNeg),
			Material: nbr.Name,
		})

	return part
}

// addRing makes a tube along Z. The bore cutter runs past both faces and
// cuts only this body. A positive chamfer bevels all four circular edges.
func addRing(part *design.Design, body string, od, id, z, height, chamfer float64) *design.Design {
	const over = 0.2

	part = part.
		SolidCylinder(solid.Cylinder{
			Name:     body + "-stock",
			BodyName: body,
			Base:     sc.Pt3MM(0, 0, z),
			Diameter: sc.MM(od),
			Height:   sc.MM(height),
		}).
		SolidCylinder(solid.Cylinder{
			Name:      body + "-bore",
			Base:      sc.Pt3MM(0, 0, z-over),
			Diameter:  sc.MM(id),
			Height:    sc.MM(height + 2*over),
			Operation: solid.OperationCut,
			Targets:   sc.Names(body),
		})

	if chamfer <= 0 {
		return part
	}

	return part.SolidChamfer(solid.Chamfer{
		Name:     body + "-chamfer",
		Body:     body,
		Distance: sc.MM(chamfer),
		Edges:    ringEdges(od, id, z, height),
	})
}

// ringEdges picks one point on each circular edge, off the cylinder seam.
func ringEdges(od, id, z, height float64) []sc.Edge {
	const ang = math.Pi / 4
	c, s := math.Cos(ang), math.Sin(ang)
	at := func(diameter, zz float64) sc.Edge {
		r := diameter / 2
		return sc.Pt3MM(r*c, r*s, zz)
	}
	return []sc.Edge{
		at(od, z),
		at(od, z+height),
		at(id, z),
		at(id, z+height),
	}
}
