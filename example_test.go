package manifold_test

import (
	"fmt"

	"github.com/byte-wright/go-manifold"
	"gitlab.com/bytewright/gmath/math64"
)

func Example() {
	body := manifold.Cube(math64.Vec3{X: 20, Y: 20, Z: 10}, true)
	hole := manifold.Cylinder(12, 4, 4, true, manifold.Segments(64))
	part := body.Subtract(hole)

	profile := manifold.Circle(3, manifold.Quality{}).Subtract(manifold.Square(math64.Vec2{X: 2, Y: 2}, true))
	peg := manifold.Extrude(profile, 5).Translate(math64.Vec3{X: 0, Y: 0, Z: 5})
	part = part.Union(peg)

	if err := part.Status(); err != nil {
		panic(err)
	}
	mesh := part.Mesh()
	fmt.Printf("volume %.1f, %d pieces, %d triangles\n", part.Volume(), len(part.Decompose()), len(mesh.Triangles))
	// Output: volume 3617.2, 2 pieces, 368 triangles
}
