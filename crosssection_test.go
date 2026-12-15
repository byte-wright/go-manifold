package manifold_test

import (
	"math"
	"testing"

	"github.com/byte-wright/expect"
	"github.com/byte-wright/go-manifold"
	"gitlab.com/bytewright/gmath/math64"
)

func v2(x, y float64) math64.Vec2 {
	return math64.Vec2{X: x, Y: y}
}

func TestCrossSectionShapes(t *testing.T) {
	sq := manifold.Square(v2(2, 3), false)
	expect.Value(t, "square area", sq.Area()).ToBeAbout(6.0, expect.FloatDelta(1e-9))
	expect.Value(t, "square bounds", sq.Bounds()).ToBe(math64.Box2{From: v2(0, 0), To: v2(2, 3)})
	expect.Value(t, "square vertices", sq.NumVert()).ToBe(4)

	c := manifold.Circle(1, manifold.Segments(64))
	expect.Value(t, "circle vertices", c.NumVert()).ToBe(64)
	expect.Value(t, "circle area", c.Area()).ToBeAbout(math.Pi, expect.FloatDelta(0.01))

	expect.Value(t, "empty", manifold.EmptyCrossSection().IsEmpty()).ToBe(true)
}

func TestCrossSectionFillRules(t *testing.T) {
	outer := math64.Path2{v2(0, 0), v2(4, 0), v2(4, 4), v2(0, 4)}
	inner := math64.Path2{v2(1, 1), v2(3, 1), v2(3, 3), v2(1, 3)}

	expect.Value(t, "positive", manifold.NewCrossSection([]math64.Path2{outer, inner}, manifold.FillPositive).Area()).ToBeAbout(16.0, expect.FloatDelta(1e-9))
	expect.Value(t, "even odd", manifold.NewCrossSection([]math64.Path2{outer, inner}, manifold.FillEvenOdd).Area()).ToBeAbout(12.0, expect.FloatDelta(1e-9))
	expect.Value(t, "non zero", manifold.NewCrossSection([]math64.Path2{outer, inner}, manifold.FillNonZero).Area()).ToBeAbout(16.0, expect.FloatDelta(1e-9))
}

func TestCrossSectionBooleans(t *testing.T) {
	a := manifold.Square(v2(2, 2), false)
	b := a.Translate(v2(1, 0))

	expect.Value(t, "union", a.Union(b).Area()).ToBeAbout(6.0, expect.FloatDelta(1e-9))
	expect.Value(t, "subtract", a.Subtract(b).Area()).ToBeAbout(2.0, expect.FloatDelta(1e-9))
	expect.Value(t, "intersect", a.Intersect(b).Area()).ToBeAbout(2.0, expect.FloatDelta(1e-9))
	expect.Value(t, "batch", manifold.BatchBooleanCrossSections(manifold.OpAdd, a, b, a.Translate(v2(0, 5))).Area()).ToBeAbout(10.0, expect.FloatDelta(1e-9))

	parts := a.Union(a.Translate(v2(5, 0))).Decompose()
	expect.Value(t, "parts", len(parts)).ToBe(2)
}

func TestCrossSectionTransforms(t *testing.T) {
	sq := manifold.Square(v2(1, 2), false)
	delta := expect.FloatDelta(1e-9)

	expect.Value(t, "rotate", sq.Rotate(90).Bounds()).ToBeAbout(math64.Box2{From: v2(-2, 0), To: v2(0, 1)}, delta)
	expect.Value(t, "scale", sq.Scale(v2(2, 3)).Bounds()).ToBeAbout(math64.Box2{From: v2(0, 0), To: v2(2, 6)}, delta)
	expect.Value(t, "mirror", sq.Mirror(v2(1, 0)).Bounds()).ToBeAbout(math64.Box2{From: v2(-1, 0), To: v2(0, 2)}, delta)

	moved := sq.Transform(math64.Translate2(v2(5, 6)))
	expect.Value(t, "transform", moved.Bounds()).ToBeAbout(math64.Box2{From: v2(5, 6), To: v2(6, 8)}, delta)
	// math64.Rotate2 turns clockwise in manifold's y-up frame, unlike math64.Rotate3.
	expect.Value(t, "transform rotation", sq.Transform(math64.Rotate2(math.Pi/2)).Bounds()).ToBeAbout(sq.Rotate(-90).Bounds(), delta)

	warped := sq.Warp(func(p math64.Vec2) math64.Vec2 { return v2(p.X*3, p.Y) })
	expect.Value(t, "warp", warped.Area()).ToBeAbout(6.0, delta)
}

func TestOffsetAndHull(t *testing.T) {
	sq := manifold.Square(v2(2, 2), true)

	expect.Value(t, "square offset", sq.Offset(1, manifold.JoinMiter, 2, manifold.Quality{}).Area()).ToBeAbout(16.0, expect.FloatDelta(1e-9))
	expect.Value(t, "round offset", sq.Offset(1, manifold.JoinRound, 0, manifold.Segments(256)).Area()).ToBeAbout(12+math.Pi, expect.FloatDelta(0.01))

	tri := math64.Path2{v2(0, 0), v2(2, 0), v2(0, 2), v2(0.5, 0.5)}
	expect.Value(t, "hull polygons", manifold.HullPolygons([]math64.Path2{tri}).Area()).ToBeAbout(2.0, expect.FloatDelta(1e-9))
	expect.Value(t, "hull", sq.Union(sq.Translate(v2(4, 0))).Hull().Area()).ToBeAbout(12.0, expect.FloatDelta(1e-9))
}

func TestPolygonsRoundTrip(t *testing.T) {
	path := math64.Path2{v2(0, 0), v2(3, 0), v2(3, 1), v2(0, 1)}
	polys := manifold.NewCrossSection([]math64.Path2{path}, manifold.FillPositive).Polygons()

	expect.Value(t, "contours", len(polys)).ToBe(1)
	// math64.Path2.Area is negative for manifold's counterclockwise outer contours.
	expect.Value(t, "area", polys[0].Area()).ToBeAbout(-3.0, expect.FloatDelta(1e-9))
}

func TestExtrudeAndRevolve(t *testing.T) {
	sq := manifold.Square(v2(1, 2), false)

	expect.Value(t, "extrude", manifold.Extrude(sq, 3).Volume()).ToBeAbout(6.0, expect.FloatDelta(1e-9))
	expect.Value(t, "tapered", manifold.ExtrudeTwisted(sq, 3, 0, 0, v2(0, 0)).Volume()).ToBeAbout(2.0, expect.FloatDelta(1e-9))

	ring := manifold.Revolve(manifold.Square(v2(1, 1), false).Translate(v2(1, 0)), 360, manifold.Segments(512))
	expect.Value(t, "revolve", ring.Volume()).ToBeAbout(3*math.Pi, expect.FloatDelta(0.01))
}

func TestTriangulate(t *testing.T) {
	square := math64.Path2{v2(0, 0), v2(1, 0), v2(1, 1), v2(0, 1)}
	expect.Value(t, "triangles", len(manifold.Triangulate([]math64.Path2{square}, -1))).ToBe(2)
}
