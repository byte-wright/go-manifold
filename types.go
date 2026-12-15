package manifold

/*
#cgo CFLAGS: -I${SRCDIR}/internal/native/upstream/bindings/c/include
#include <manifold/manifoldc.h>
*/
import "C"

import (
	"unsafe"

	_ "github.com/byte-wright/go-manifold/internal/native"
	"gitlab.com/bytewright/gmath/math64"
)

// math64 vectors are handed to C in place, so their layout must match.
var (
	_ [unsafe.Sizeof(math64.Vec3{}) - unsafe.Sizeof(C.ManifoldVec3{})]struct{}
	_ [unsafe.Sizeof(C.ManifoldVec3{}) - unsafe.Sizeof(math64.Vec3{})]struct{}
	_ [unsafe.Sizeof(math64.Vec2{}) - unsafe.Sizeof(C.ManifoldVec2{})]struct{}
	_ [unsafe.Sizeof(C.ManifoldVec2{}) - unsafe.Sizeof(math64.Vec2{})]struct{}
)

type Op int

const (
	OpAdd Op = iota
	OpSubtract
	OpIntersect
)

func (op Op) c() C.ManifoldOpType {
	switch op {
	case OpAdd:
		return C.MANIFOLD_ADD
	case OpSubtract:
		return C.MANIFOLD_SUBTRACT
	case OpIntersect:
		return C.MANIFOLD_INTERSECT
	}
	panic("manifold: unknown Op")
}

type JoinType int

const (
	JoinSquare JoinType = iota
	JoinRound
	JoinMiter
	JoinBevel
)

func (j JoinType) c() C.ManifoldJoinType {
	switch j {
	case JoinSquare:
		return C.MANIFOLD_JOIN_TYPE_SQUARE
	case JoinRound:
		return C.MANIFOLD_JOIN_TYPE_ROUND
	case JoinMiter:
		return C.MANIFOLD_JOIN_TYPE_MITER
	case JoinBevel:
		return C.MANIFOLD_JOIN_TYPE_BEVEL
	}
	panic("manifold: unknown JoinType")
}

type FillRule int

const (
	FillPositive FillRule = iota
	FillEvenOdd
	FillNonZero
)

type Quality struct {
	Segments      int
	MinAngle      float64
	MinEdgeLength float64
}

func Segments(n int) Quality {
	return Quality{Segments: n}
}

func (q Quality) SegmentsFor(radius float64) int {
	return int(C.manifold_circular_quality_segments_for(C.double(radius), q.c()))
}

func (q Quality) c() *C.ManifoldCircularQuality {
	return &C.ManifoldCircularQuality{
		segments:        C.int(q.Segments),
		min_angle:       C.double(q.MinAngle),
		min_edge_length: C.double(q.MinEdgeLength),
	}
}

type RayHit struct {
	OriginalID int
	FaceID     int
	Distance   float64
	Position   math64.Vec3
	Normal     math64.Vec3
	Crossing   int
}

func Version() (major, minor, patch int) {
	var v [3]C.int
	C.manifold_version(&v[0])
	return int(v[0]), int(v[1]), int(v[2])
}

func cBool(b bool) C.int {
	if b {
		return 1
	}
	return 0
}

func vec3(v C.ManifoldVec3) math64.Vec3 {
	return math64.Vec3{X: float64(v.x), Y: float64(v.y), Z: float64(v.z)}
}

func vec2(v C.ManifoldVec2) math64.Vec2 {
	return math64.Vec2{X: float64(v.x), Y: float64(v.y)}
}

func vec3Ptr(vs []math64.Vec3) *C.ManifoldVec3 {
	if len(vs) == 0 {
		return nil
	}
	return (*C.ManifoldVec3)(unsafe.Pointer(&vs[0]))
}

func vec2Ptr(vs []math64.Vec2) *C.ManifoldVec2 {
	if len(vs) == 0 {
		return nil
	}
	return (*C.ManifoldVec2)(unsafe.Pointer(&vs[0]))
}

func view[T any](p unsafe.Pointer, n int) []T {
	if n == 0 || p == nil {
		return nil
	}
	return unsafe.Slice((*T)(p), n)
}
