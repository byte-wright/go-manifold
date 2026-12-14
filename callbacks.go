package manifold

/*
#include <string.h>
#include <manifold/manifoldc.h>
*/
import "C"

import (
	"io"
	"runtime/cgo"
	"unsafe"

	"gitlab.com/bytewright/gmath/math64"
)

// A panic must not unwind through the C++ frames between the C call and the Go
// callback, so it is caught in the callback and raised again once C returns.
type callback[F any] struct {
	fn         F
	panicked   bool
	panicValue any
}

func (cb *callback[F]) catch() {
	if r := recover(); r != nil {
		cb.panicked = true
		cb.panicValue = r
	}
}

func invoke[F any](fn F, call func(ctx unsafe.Pointer)) {
	cb := &callback[F]{fn: fn}
	h := cgo.NewHandle(cb)
	defer h.Delete()
	call(unsafe.Pointer(&h))
	if cb.panicked {
		panic(cb.panicValue)
	}
}

func callbackFrom[F any](ctx unsafe.Pointer) *callback[F] {
	return (*(*cgo.Handle)(ctx)).Value().(*callback[F])
}

//export goManifoldSdf
func goManifoldSdf(x, y, z C.double, ctx unsafe.Pointer) C.double {
	cb := callbackFrom[func(math64.Vec3) float64](ctx)
	if cb.panicked {
		return 0
	}
	defer cb.catch()
	return C.double(cb.fn(math64.Vec3{X: float64(x), Y: float64(y), Z: float64(z)}))
}

//export goManifoldWarp3
func goManifoldWarp3(xyz *C.double, count C.size_t, ctx unsafe.Pointer) {
	cb := callbackFrom[func(math64.Vec3) math64.Vec3](ctx)
	defer cb.catch()
	pts := view[math64.Vec3](unsafe.Pointer(xyz), int(count))
	for i, p := range pts {
		pts[i] = cb.fn(p)
	}
}

//export goManifoldWarp2
func goManifoldWarp2(xy *C.double, count C.size_t, ctx unsafe.Pointer) {
	cb := callbackFrom[func(math64.Vec2) math64.Vec2](ctx)
	defer cb.catch()
	pts := view[math64.Vec2](unsafe.Pointer(xy), int(count))
	for i, p := range pts {
		pts[i] = cb.fn(p)
	}
}

type propertyFunc struct {
	fn     func(newProps []float64, position math64.Vec3, oldProps []float64)
	numNew int
	numOld int
}

//export goManifoldSetProperties
func goManifoldSetProperties(newProps *C.double, position C.ManifoldVec3, oldProps *C.double, ctx unsafe.Pointer) {
	cb := callbackFrom[propertyFunc](ctx)
	if cb.panicked {
		return
	}
	defer cb.catch()
	cb.fn.fn(
		view[float64](unsafe.Pointer(newProps), cb.fn.numNew),
		vec3(position),
		view[float64](unsafe.Pointer(oldProps), cb.fn.numOld),
	)
}

type objWriter struct {
	w   io.Writer
	err error
}

//export goManifoldWriteOBJ
func goManifoldWriteOBJ(data *C.char, ctx unsafe.Pointer) {
	cb := callbackFrom[*objWriter](ctx)
	defer cb.catch()
	_, cb.fn.err = cb.fn.w.Write(view[byte](unsafe.Pointer(data), int(C.strlen(data))))
}
