package manifold

/*
#include <manifold/manifoldc.h>

extern void goManifoldWarp2(double*, size_t, void*);
*/
import "C"

import (
	"runtime"
	"unsafe"

	"gitlab.com/bytewright/gmath/math64"
)

type CrossSection struct {
	p       *C.ManifoldCrossSection
	cleanup runtime.Cleanup
}

func newCrossSection(p *C.ManifoldCrossSection) *CrossSection {
	cs := &CrossSection{p: p}
	cs.cleanup = runtime.AddCleanup(cs, deleteCrossSection, p)
	return cs
}

func deleteCrossSection(p *C.ManifoldCrossSection) {
	C.manifold_delete_cross_section(p)
}

func (cs *CrossSection) c() *C.ManifoldCrossSection {
	if cs.p == nil {
		panic("manifold: CrossSection used after Close")
	}
	return cs.p
}

func (cs *CrossSection) Close() {
	if cs.p == nil {
		return
	}
	cs.cleanup.Stop()
	C.manifold_delete_cross_section(cs.p)
	cs.p = nil
}

func EmptyCrossSection() *CrossSection {
	return newCrossSection(C.manifold_cross_section_empty())
}

func NewCrossSection(polygons []math64.Path2, fill FillRule) *CrossSection {
	ps := cPolygons(polygons)
	defer C.manifold_delete_polygons(ps)
	switch fill {
	case FillPositive:
		return newCrossSection(C.manifold_cross_section_of_polygons(ps))
	case FillEvenOdd:
		return newCrossSection(C.manifold_cross_section_even_odd_polygons(ps))
	case FillNonZero:
		return newCrossSection(C.manifold_cross_section_non_zero_polygons(ps))
	}
	panic("manifold: unknown FillRule")
}

func crossSectionFromPolygons(ps *C.ManifoldPolygons) *CrossSection {
	defer C.manifold_delete_polygons(ps)
	return newCrossSection(C.manifold_cross_section_of_polygons(ps))
}

func Square(size math64.Vec2, center bool) *CrossSection {
	return newCrossSection(C.manifold_cross_section_square(C.double(size.X), C.double(size.Y), cBool(center)))
}

func Circle(radius float64, q Quality) *CrossSection {
	return newCrossSection(C.manifold_cross_section_circle(C.double(radius), q.c()))
}

func HullPolygons(polygons []math64.Path2) *CrossSection {
	ps := cPolygons(polygons)
	defer C.manifold_delete_polygons(ps)
	return newCrossSection(C.manifold_cross_section_hull_polygons(ps))
}

func BatchBooleanCrossSections(op Op, css ...*CrossSection) *CrossSection {
	v := crossSectionVec(css)
	defer C.manifold_delete_cross_section_vec(v)
	return newCrossSection(C.manifold_cross_section_batch_boolean(v, op.c()))
}

func BatchHullCrossSections(css ...*CrossSection) *CrossSection {
	v := crossSectionVec(css)
	defer C.manifold_delete_cross_section_vec(v)
	return newCrossSection(C.manifold_cross_section_batch_hull(v))
}

func crossSectionVec(css []*CrossSection) *C.ManifoldCrossSectionVec {
	v := C.manifold_cross_section_empty_vec()
	C.manifold_cross_section_vec_reserve(v, C.size_t(len(css)))
	for _, cs := range css {
		C.manifold_cross_section_vec_push_back(v, cs.c())
		runtime.KeepAlive(cs)
	}
	return v
}

func (cs *CrossSection) Boolean(o *CrossSection, op Op) *CrossSection {
	defer runtime.KeepAlive(cs)
	defer runtime.KeepAlive(o)
	return newCrossSection(C.manifold_cross_section_boolean(cs.c(), o.c(), op.c()))
}

func (cs *CrossSection) Union(o *CrossSection) *CrossSection {
	return cs.Boolean(o, OpAdd)
}

func (cs *CrossSection) Subtract(o *CrossSection) *CrossSection {
	return cs.Boolean(o, OpSubtract)
}

func (cs *CrossSection) Intersect(o *CrossSection) *CrossSection {
	return cs.Boolean(o, OpIntersect)
}

func (cs *CrossSection) Hull() *CrossSection {
	defer runtime.KeepAlive(cs)
	return newCrossSection(C.manifold_cross_section_hull(cs.c()))
}

func (cs *CrossSection) Decompose() []*CrossSection {
	defer runtime.KeepAlive(cs)
	v := C.manifold_cross_section_decompose(cs.c())
	defer C.manifold_delete_cross_section_vec(v)
	parts := make([]*CrossSection, int(C.manifold_cross_section_vec_length(v)))
	for i := range parts {
		parts[i] = newCrossSection(C.manifold_cross_section_vec_get(v, C.size_t(i)))
	}
	return parts
}

func (cs *CrossSection) Translate(v math64.Vec2) *CrossSection {
	defer runtime.KeepAlive(cs)
	return newCrossSection(C.manifold_cross_section_translate(cs.c(), C.double(v.X), C.double(v.Y)))
}

func (cs *CrossSection) Rotate(degrees float64) *CrossSection {
	defer runtime.KeepAlive(cs)
	return newCrossSection(C.manifold_cross_section_rotate(cs.c(), C.double(degrees)))
}

func (cs *CrossSection) Scale(v math64.Vec2) *CrossSection {
	defer runtime.KeepAlive(cs)
	return newCrossSection(C.manifold_cross_section_scale(cs.c(), C.double(v.X), C.double(v.Y)))
}

func (cs *CrossSection) Mirror(axis math64.Vec2) *CrossSection {
	defer runtime.KeepAlive(cs)
	return newCrossSection(C.manifold_cross_section_mirror(cs.c(), C.double(axis.X), C.double(axis.Y)))
}

func (cs *CrossSection) Transform(t math64.Mat3) *CrossSection {
	defer runtime.KeepAlive(cs)
	return newCrossSection(C.manifold_cross_section_transform(cs.c(),
		C.double(t.A00), C.double(t.A10),
		C.double(t.A01), C.double(t.A11),
		C.double(t.A02), C.double(t.A12)))
}

func (cs *CrossSection) Warp(fn func(math64.Vec2) math64.Vec2) *CrossSection {
	defer runtime.KeepAlive(cs)
	var r *CrossSection
	invoke(fn, func(ctx unsafe.Pointer) {
		r = newCrossSection(C.manifold_cross_section_warp_batch(cs.c(), (*[0]byte)(C.goManifoldWarp2), ctx))
	})
	return r
}

func (cs *CrossSection) Simplify(epsilon float64) *CrossSection {
	defer runtime.KeepAlive(cs)
	return newCrossSection(C.manifold_cross_section_simplify(cs.c(), C.double(epsilon)))
}

func (cs *CrossSection) Offset(delta float64, join JoinType, miterLimit float64, q Quality) *CrossSection {
	defer runtime.KeepAlive(cs)
	return newCrossSection(C.manifold_cross_section_offset(cs.c(), C.double(delta), join.c(), C.double(miterLimit), q.c()))
}

func (cs *CrossSection) Area() float64 {
	defer runtime.KeepAlive(cs)
	return float64(C.manifold_cross_section_area(cs.c()))
}

func (cs *CrossSection) NumVert() int {
	defer runtime.KeepAlive(cs)
	return int(C.manifold_cross_section_num_vert(cs.c()))
}

func (cs *CrossSection) NumContour() int {
	defer runtime.KeepAlive(cs)
	return int(C.manifold_cross_section_num_contour(cs.c()))
}

func (cs *CrossSection) IsEmpty() bool {
	defer runtime.KeepAlive(cs)
	return C.manifold_cross_section_is_empty(cs.c()) != 0
}

func (cs *CrossSection) WindingNumber(p math64.Vec2) int {
	defer runtime.KeepAlive(cs)
	return int(C.manifold_cross_section_winding_number(cs.c(), C.double(p.X), C.double(p.Y)))
}

func (cs *CrossSection) Bounds() math64.Box2 {
	defer runtime.KeepAlive(cs)
	r := C.manifold_cross_section_bounds(cs.c())
	defer C.manifold_delete_rect(r)
	return math64.Box2{From: vec2(C.manifold_rect_min(r)), To: vec2(C.manifold_rect_max(r))}
}

func (cs *CrossSection) Polygons() []math64.Path2 {
	defer runtime.KeepAlive(cs)
	ps := C.manifold_cross_section_to_polygons(cs.c())
	defer C.manifold_delete_polygons(ps)
	return goPolygons(ps)
}
