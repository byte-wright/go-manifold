# go-manifold

Go bindings for [Manifold](https://github.com/elalish/manifold), a library for
robust boolean operations on triangle meshes. Vectors, boxes, matrices and paths
are [gmath](https://gitlab.com/bytewright/gmath) `math64` types.

The bindings call Manifold's C API through cgo. Manifold's sources are vendored in
the module and compiled by `go build`, so there is nothing to install besides a
C++17 compiler with cgo enabled. The first build compiles about a minute of CPU
time worth of C++; after that the Go build cache makes it instant.

Bundled upstream version: **v4.0.0**, sequential (no TBB).

```go
body := manifold.Cube(math64.Vec3{X: 20, Y: 20, Z: 10}, true)
hole := manifold.Cylinder(12, 4, 4, true, manifold.Segments(64))
part := body.Subtract(hole)

profile := manifold.Circle(3, manifold.Quality{}).Subtract(manifold.Square(math64.Vec2{X: 2, Y: 2}, true))
part = part.Union(manifold.Extrude(profile, 5).Translate(math64.Vec3{Z: 5}))

if err := part.Status(); err != nil {
	return err
}
mesh := part.Mesh() // Vertices []math64.Vec3, Triangles [][3]int, ...
```

## API overview

- **Manifold (3D):** `Cube`, `Sphere`, `Cylinder`, `Tetrahedron`, `Extrude`,
  `ExtrudeTwisted`, `Revolve`, `LevelSet`, `HullPoints`, `FromMesh`, `ReadOBJ`;
  booleans (`Union`, `Subtract`, `Intersect`, `BatchBoolean`), `Split`,
  `SplitByPlane`, `TrimByPlane`, `MinkowskiSum`, hulls; transforms (`Translate`,
  `Rotate` in degrees, `Scale`, `Mirror`, `Transform` with a `math64.Mat4`,
  `Warp`); `Refine*`, `Simplify`, `CalculateNormals`, `SmoothByNormals`,
  `SetProperties`; queries such as `Volume`, `BoundingBox`, `RayCast`,
  `WindingNumber`, `MinGap`, `Slice`, `Project`; `Mesh`, `WriteOBJ`.
- **CrossSection (2D):** `Square`, `Circle`, `NewCrossSection` with a fill rule,
  `HullPolygons`; booleans, `Offset`, `Simplify`, transforms (`Transform` with a
  `math64.Mat3`), `Warp`, `Area`, `Bounds`, `Polygons`, `Decompose`.
- **Triangulate** for plain polygons.

Circle resolution is set with `Quality`. Its zero value is upstream's default;
`manifold.Segments(n)` fixes the segment count.

## Things to know

- **Values are immutable.** Every operation returns a new object, and operations
  are evaluated lazily. Invalid input shows up as an error from `Status()` (or
  from `FromMesh`/`ReadOBJ`); compare it with `errors.Is` against the `Err*`
  constants.
- **Memory.** Native memory is freed when the garbage collector collects the Go
  object. The collector cannot see how large the native side is, so code that
  churns through many big meshes should call `Close()` on what it no longer
  needs. Using an object after `Close()` panics.
- **Callbacks** (`LevelSet`, `Warp`, `SetProperties`) run synchronously on the
  calling goroutine. A panic inside one is raised again from the calling function.
  `Warp` hands all vertices over in a single call. `LevelSet` and `SetProperties`
  cross from C into Go once per sample/vertex, which costs noticeably more than a
  plain Go call.
- **gmath's 2D conventions differ from Manifold's.** `math64.Rotate2` with a
  positive angle turns clockwise in Manifold's y-up frame (unlike `math64.Rotate3`
  and `CrossSection.Rotate`), and `math64.Path2.Area` is negative for Manifold's
  counterclockwise outer contours.
- `CGO_ENABLED=0` builds and cross-compiling without a C++ cross toolchain are not
  supported.

## Updating Manifold

The upstream release is pinned in the `go:generate` line of
[internal/native/native.go](internal/native/native.go). Change the tag there and run

```sh
go generate ./internal/native
go test ./...
```

The script fetches the tag, replaces `internal/native/upstream/`, and regenerates
the build stubs.

## License

Apache 2.0, see [LICENSE](LICENSE). The bundled Manifold sources are Apache 2.0 as
well, see [internal/native/upstream/LICENSE](internal/native/upstream/LICENSE).
