package manifold_test

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"github.com/byte-wright/expect"
	"github.com/byte-wright/go-manifold"
	"gitlab.com/bytewright/gmath/math64"
)

func TestMeshRoundTrip(t *testing.T) {
	mesh := manifold.Cube(v3(1, 2, 3), false).Mesh()
	expect.Value(t, "vertices", len(mesh.Vertices)).ToBe(8)
	expect.Value(t, "triangles", len(mesh.Triangles)).ToBe(12)
	expect.Value(t, "properties", mesh.PropertyCount).ToBe(0)

	back, err := manifold.FromMesh(mesh)
	expect.Value(t, "error", err).ToBe(nil)
	expect.Value(t, "volume", back.Volume()).ToBeAbout(6.0, expect.FloatDelta(1e-9))
}

func TestMeshWithProperties(t *testing.T) {
	colored := manifold.Cube(v3(1, 1, 1), false).SetProperties(2, func(newProps []float64, p math64.Vec3, _ []float64) {
		newProps[0] = p.X
		newProps[1] = p.Z * 10
	})
	mesh := colored.Mesh()
	expect.Value(t, "property count", mesh.PropertyCount).ToBe(2)
	expect.Value(t, "properties", len(mesh.Properties)).ToBe(2 * len(mesh.Vertices))
	for i, v := range mesh.Vertices {
		expect.Value(t, "first property", mesh.Properties[i*2]).ToBe(v.X)
		expect.Value(t, "second property", mesh.Properties[i*2+1]).ToBe(v.Z * 10)
	}

	back, err := manifold.FromMesh(mesh)
	expect.Value(t, "error", err).ToBe(nil)
	expect.Value(t, "round trip properties", back.NumProp()).ToBe(2)
	expect.Value(t, "round trip volume", back.Volume()).ToBeAbout(1.0, expect.FloatDelta(1e-9))
}

func TestFromMeshErrors(t *testing.T) {
	single := &manifold.Mesh{
		Vertices:  []math64.Vec3{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0)},
		Triangles: [][3]int{{0, 1, 2}},
	}
	_, err := manifold.FromMesh(single)
	expect.Value(t, "open mesh", err).ToBe(manifold.ErrNotManifold)

	outOfBounds := manifold.Tetrahedron().Mesh()
	outOfBounds.Triangles[0][2] = 99
	_, err = manifold.FromMesh(outOfBounds)
	expect.Value(t, "out of bounds", err).ToBe(manifold.ErrVertexOutOfBounds)

	badProps := &manifold.Mesh{Vertices: single.Vertices, Triangles: single.Triangles, PropertyCount: 1}
	_, err = manifold.FromMesh(badProps)
	expect.Value(t, "properties", err).ToBe(manifold.ErrPropertiesWrongLength)

	badMerge := &manifold.Mesh{Vertices: single.Vertices, Triangles: single.Triangles, MergeFrom: []int{1}}
	_, err = manifold.FromMesh(badMerge)
	expect.Value(t, "merge", err).ToBe(manifold.ErrMergeVectorsDifferentLengths)
}

func TestOBJRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	err := manifold.Cube(v3(1, 2, 3), false).WriteOBJ(&buf)
	expect.Value(t, "write error", err).ToBe(nil)
	expect.Value(t, "has vertices", strings.Count(buf.String(), "\nv ") >= 7).ToBe(true)

	back, err := manifold.ReadOBJ(&buf)
	expect.Value(t, "read error", err).ToBe(nil)
	expect.Value(t, "volume", back.Volume()).ToBeAbout(6.0, expect.FloatDelta(1e-9))
}

func TestReadOBJError(t *testing.T) {
	_, err := manifold.ReadOBJ(strings.NewReader("v 0 0 0\nv 1 0 0\nv 0 1 0\nf 1 2 3\n"))
	expect.Value(t, "error", err).ToBe(manifold.ErrNotManifold)
}

func TestLevelSet(t *testing.T) {
	sphere := func(p math64.Vec3) float64 { return 1 - p.Len() }
	bounds := box3(-1.5, -1.5, -1.5, 1.5, 1.5, 1.5)
	m := manifold.LevelSet(sphere, bounds, 0.05, 0, -1)

	expect.Value(t, "status", m.Status()).ToBe(nil)
	expect.Value(t, "volume", m.Volume()).ToBeAbout(4.0/3*math.Pi, expect.FloatDelta(0.02))
}

func TestWarp(t *testing.T) {
	c := manifold.Cube(v3(1, 1, 1), false)
	stretched := c.Warp(func(p math64.Vec3) math64.Vec3 { return v3(p.X*2, p.Y, p.Z+p.X) })

	expect.Value(t, "volume", stretched.Volume()).ToBeAbout(2.0, expect.FloatDelta(1e-9))
	expect.Value(t, "bounds", stretched.BoundingBox()).ToBeAbout(box3(0, 0, 0, 2, 1, 2), expect.FloatDelta(1e-9))
}

func TestCallbackPanicsReachTheCaller(t *testing.T) {
	c := manifold.Cube(v3(1, 1, 1), false)

	expect.Value(t, "warp", recovered(func() {
		c.Warp(func(math64.Vec3) math64.Vec3 { panic("warp failed") })
	})).ToBe("warp failed")

	calls := 0
	expect.Value(t, "level set", recovered(func() {
		manifold.LevelSet(func(math64.Vec3) float64 {
			calls++
			panic("sdf failed")
		}, box3(-1, -1, -1, 1, 1, 1), 0.1, 0, -1)
	})).ToBe("sdf failed")
	expect.Value(t, "sdf calls after panic", calls).ToBe(1)

	expect.Value(t, "properties", recovered(func() {
		c.SetProperties(1, func([]float64, math64.Vec3, []float64) { panic("props failed") })
	})).ToBe("props failed")
}
