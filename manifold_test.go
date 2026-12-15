package manifold_test

import (
	"math"
	"runtime"
	"testing"

	"github.com/byte-wright/expect"
	"github.com/byte-wright/go-manifold"
	"gitlab.com/bytewright/gmath/math64"
)

func v3(x, y, z float64) math64.Vec3 {
	return math64.Vec3{X: x, Y: y, Z: z}
}

func box3(fx, fy, fz, tx, ty, tz float64) math64.Box3 {
	return math64.Box3{From: v3(fx, fy, fz), To: v3(tx, ty, tz)}
}

func TestVersion(t *testing.T) {
	major, minor, patch := manifold.Version()
	expect.Value(t, "version", [3]int{major, minor, patch}).ToBe([3]int{4, 0, 0})
}

func TestCubeProperties(t *testing.T) {
	c := manifold.Cube(v3(1, 2, 3), false)

	expect.Value(t, "status", c.Status()).ToBe(nil)
	expect.Value(t, "volume", c.Volume()).ToBeAbout(6.0, expect.FloatDelta(1e-9))
	expect.Value(t, "surface area", c.SurfaceArea()).ToBeAbout(22.0, expect.FloatDelta(1e-9))
	expect.Value(t, "vertices", c.NumVert()).ToBe(8)
	expect.Value(t, "triangles", c.NumTri()).ToBe(12)
	expect.Value(t, "genus", c.Genus()).ToBe(0)
	expect.Value(t, "empty", c.IsEmpty()).ToBe(false)
	expect.Value(t, "bounds", c.BoundingBox()).ToBe(box3(0, 0, 0, 1, 2, 3))
	expect.Value(t, "empty manifold", manifold.Empty().IsEmpty()).ToBe(true)
}

func TestBooleans(t *testing.T) {
	a := manifold.Cube(v3(2, 2, 2), false)
	b := a.Translate(v3(1, 0, 0))

	expect.Value(t, "union", a.Union(b).Volume()).ToBeAbout(12.0, expect.FloatDelta(1e-9))
	expect.Value(t, "subtract", a.Subtract(b).Volume()).ToBeAbout(4.0, expect.FloatDelta(1e-9))
	expect.Value(t, "intersect", a.Intersect(b).Volume()).ToBeAbout(4.0, expect.FloatDelta(1e-9))

	c := a.Translate(v3(0, 1, 0))
	expect.Value(t, "batch union", manifold.BatchBoolean(manifold.OpAdd, a, b, c).Volume()).ToBeAbout(16.0, expect.FloatDelta(1e-9))
	expect.Value(t, "batch subtract", manifold.BatchBoolean(manifold.OpSubtract, a, b, c).Volume()).ToBeAbout(2.0, expect.FloatDelta(1e-9))
}

func TestCubeMinusSphere(t *testing.T) {
	r := manifold.Cube(v3(2, 2, 2), true).Subtract(manifold.Sphere(1.2, manifold.Segments(128)))

	capVolume := math.Pi * 0.2 * 0.2 * (3*1.2 - 0.2) / 3
	exact := 8 - (4.0/3*math.Pi*1.2*1.2*1.2 - 6*capVolume)
	expect.Value(t, "volume", r.Volume()).ToBeAbout(exact, expect.FloatDelta(0.01))
	expect.Value(t, "pieces", len(r.Decompose())).ToBe(1)
	expect.Value(t, "genus", r.Genus()).ToBe(5)
}

func TestTransforms(t *testing.T) {
	c := manifold.Cube(v3(1, 2, 3), false)
	delta := expect.FloatDelta(1e-9)

	expect.Value(t, "translate", c.Translate(v3(1, 1, 1)).BoundingBox()).ToBeAbout(box3(1, 1, 1, 2, 3, 4), delta)
	expect.Value(t, "scale", c.Scale(v3(2, 2, 2)).BoundingBox()).ToBeAbout(box3(0, 0, 0, 2, 4, 6), delta)
	expect.Value(t, "rotate", c.Rotate(v3(0, 0, 90)).BoundingBox()).ToBeAbout(box3(-2, 0, 0, 0, 1, 3), delta)
	expect.Value(t, "mirror", c.Mirror(v3(1, 0, 0)).BoundingBox()).ToBeAbout(box3(-1, 0, 0, 0, 2, 3), delta)

	scaleThenMove := math64.Translate3(v3(10, 20, 30)).Mul4(math64.Scale3(v3(2, 3, 4)))
	expect.Value(t, "transform", c.Transform(scaleThenMove).BoundingBox()).ToBeAbout(box3(10, 20, 30, 12, 26, 42), delta)

	rotation := math64.Rotate3(v3(0, 0, 1), math.Pi/2)
	expect.Value(t, "transform rotation", c.Transform(rotation).BoundingBox()).ToBeAbout(c.Rotate(v3(0, 0, 90)).BoundingBox(), delta)
}

func TestSplitAndTrim(t *testing.T) {
	c := manifold.Cube(v3(2, 2, 2), true)

	inside, outside := c.Split(manifold.Cube(v3(1, 4, 4), false).Translate(v3(0, -2, -2)))
	expect.Value(t, "inside", inside.Volume()).ToBeAbout(4.0, expect.FloatDelta(1e-9))
	expect.Value(t, "outside", outside.Volume()).ToBeAbout(4.0, expect.FloatDelta(1e-9))

	above, below := c.SplitByPlane(v3(0, 0, 1), 0.5)
	expect.Value(t, "above", above.Volume()).ToBeAbout(2.0, expect.FloatDelta(1e-9))
	expect.Value(t, "below", below.Volume()).ToBeAbout(6.0, expect.FloatDelta(1e-9))

	expect.Value(t, "trim", c.TrimByPlane(v3(0, 0, 1), 0.5).Volume()).ToBeAbout(2.0, expect.FloatDelta(1e-9))
}

func TestHulls(t *testing.T) {
	pts := []math64.Vec3{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1), v3(0.1, 0.1, 0.1)}
	expect.Value(t, "points", manifold.HullPoints(pts).Volume()).ToBeAbout(1.0/6, expect.FloatDelta(1e-9))

	a := manifold.Cube(v3(1, 1, 1), false)
	b := a.Translate(v3(2, 0, 0))
	expect.Value(t, "batch", manifold.BatchHull(a, b).Volume()).ToBeAbout(3.0, expect.FloatDelta(1e-9))
	expect.Value(t, "self", a.Union(b).Hull().Volume()).ToBeAbout(3.0, expect.FloatDelta(1e-9))
}

func TestMinkowskiSum(t *testing.T) {
	a := manifold.Cube(v3(1, 1, 1), false)
	b := manifold.Cube(v3(1, 1, 1), true)
	expect.Value(t, "sum", a.MinkowskiSum(b).Volume()).ToBeAbout(8.0, expect.FloatDelta(1e-9))
}

func TestSliceAndProject(t *testing.T) {
	c := manifold.Cube(v3(1, 2, 3), false)
	expect.Value(t, "slice", c.Slice(1).Area()).ToBeAbout(2.0, expect.FloatDelta(1e-9))
	expect.Value(t, "project", c.Rotate(v3(90, 0, 0)).Project().Area()).ToBeAbout(3.0, expect.FloatDelta(1e-9))
}

func TestQueries(t *testing.T) {
	c := manifold.Cube(v3(2, 2, 2), true)

	expect.Value(t, "inside", c.WindingNumber(v3(0, 0, 0))).ToBe(1)
	expect.Value(t, "outside", c.WindingNumber(v3(5, 0, 0))).ToBe(0)

	hits := c.RayCast(v3(-2, 0, 0), v3(2, 0, 0))
	expect.Value(t, "hits", len(hits)).ToBe(2)
	expect.Value(t, "entry", hits[0].Position).ToBeAbout(v3(-1, 0, 0), expect.FloatDelta(1e-9))
	expect.Value(t, "entry crossing", hits[0].Crossing).ToBe(1)
	expect.Value(t, "exit crossing", hits[1].Crossing).ToBe(-1)

	far := c.Translate(v3(3, 0, 0))
	expect.Value(t, "gap", c.MinGap(far, 2)).ToBeAbout(1.0, expect.FloatDelta(1e-9))
}

func TestRefineAndNormals(t *testing.T) {
	s := manifold.Sphere(1, manifold.Segments(16))

	expect.Value(t, "refined triangles", s.Refine(2).NumTri()).ToBe(4 * s.NumTri())

	n := s.CalculateNormals(60)
	expect.Value(t, "normal properties", n.NumProp()).ToBe(3)
	expect.Value(t, "smoothed", n.SmoothByNormals().Refine(2).Status()).ToBe(nil)
}

func TestCloseThenUsePanics(t *testing.T) {
	c := manifold.Cube(v3(1, 1, 1), false)
	c.Close()
	c.Close()
	expect.Value(t, "panic", recovered(func() { c.Volume() })).ToBe("manifold: Manifold used after Close")
}

func TestGarbageCollectedManifoldsStayValid(t *testing.T) {
	result := manifold.Empty()
	for i := range 200 {
		result = result.Union(manifold.Cube(v3(1, 1, 1), false).Translate(v3(float64(i)*2, 0, 0)))
		if i%20 == 0 {
			runtime.GC()
		}
	}
	runtime.GC()
	expect.Value(t, "volume", result.Volume()).ToBeAbout(200.0, expect.FloatDelta(1e-6))
}

func recovered(fn func()) (r any) {
	defer func() { r = recover() }()
	fn()
	return nil
}
