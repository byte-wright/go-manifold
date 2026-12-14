package manifold

/*
#include <manifold/manifoldc.h>

extern double goManifoldSdf(double, double, double, void*);
extern void goManifoldWarp3(double*, size_t, void*);
extern void goManifoldSetProperties(double*, ManifoldVec3, double*, void*);
*/
import "C"

import (
	"runtime"
	"unsafe"

	"gitlab.com/bytewright/gmath/math64"
)

type Manifold struct {
	p       *C.ManifoldManifold
	cleanup runtime.Cleanup
}

func newManifold(p *C.ManifoldManifold) *Manifold {
	m := &Manifold{p: p}
	m.cleanup = runtime.AddCleanup(m, deleteManifold, p)
	return m
}

func deleteManifold(p *C.ManifoldManifold) {
	C.manifold_delete_manifold(p)
}

func (m *Manifold) c() *C.ManifoldManifold {
	if m.p == nil {
		panic("manifold: Manifold used after Close")
	}
	return m.p
}

// The garbage collector does not see native memory, so code producing many
// large meshes may need to free them before the collector gets to them.
func (m *Manifold) Close() {
	if m.p == nil {
		return
	}
	m.cleanup.Stop()
	C.manifold_delete_manifold(m.p)
	m.p = nil
}

func Empty() *Manifold {
	return newManifold(C.manifold_empty())
}

func Tetrahedron() *Manifold {
	return newManifold(C.manifold_tetrahedron())
}

func Cube(size math64.Vec3, center bool) *Manifold {
	return newManifold(C.manifold_cube(C.double(size.X), C.double(size.Y), C.double(size.Z), cBool(center)))
}

func Cylinder(height, radiusLow, radiusHigh float64, center bool, q Quality) *Manifold {
	return newManifold(C.manifold_cylinder(C.double(height), C.double(radiusLow), C.double(radiusHigh), q.c(), cBool(center)))
}

func Sphere(radius float64, q Quality) *Manifold {
	return newManifold(C.manifold_sphere(C.double(radius), q.c()))
}

func Extrude(cs *CrossSection, height float64) *Manifold {
	return ExtrudeTwisted(cs, height, 0, 0, math64.Vec2{X: 1, Y: 1})
}

func ExtrudeTwisted(cs *CrossSection, height float64, slices int, twistDegrees float64, scaleTop math64.Vec2) *Manifold {
	defer runtime.KeepAlive(cs)
	ps := C.manifold_cross_section_to_polygons(cs.c())
	defer C.manifold_delete_polygons(ps)
	return newManifold(C.manifold_extrude(ps, C.double(height), C.int(slices), C.double(twistDegrees), C.double(scaleTop.X), C.double(scaleTop.Y)))
}

func Revolve(cs *CrossSection, degrees float64, q Quality) *Manifold {
	defer runtime.KeepAlive(cs)
	ps := C.manifold_cross_section_to_polygons(cs.c())
	defer C.manifold_delete_polygons(ps)
	return newManifold(C.manifold_revolve(ps, q.c(), C.double(degrees)))
}

func LevelSet(sdf func(math64.Vec3) float64, bounds math64.Box3, edgeLength, level, tolerance float64) *Manifold {
	box := C.manifold_box(
		C.double(bounds.From.X), C.double(bounds.From.Y), C.double(bounds.From.Z),
		C.double(bounds.To.X), C.double(bounds.To.Y), C.double(bounds.To.Z))
	defer C.manifold_delete_box(box)
	var m *Manifold
	invoke(sdf, func(ctx unsafe.Pointer) {
		m = newManifold(C.manifold_level_set_seq(C.ManifoldSdf(C.goManifoldSdf), box, C.double(edgeLength), C.double(level), C.double(tolerance), ctx))
	})
	return m
}

func HullPoints(points []math64.Vec3) *Manifold {
	return newManifold(C.manifold_hull_pts(vec3Ptr(points), C.size_t(len(points))))
}

func BatchBoolean(op Op, ms ...*Manifold) *Manifold {
	v := manifoldVec(ms)
	defer C.manifold_delete_manifold_vec(v)
	return newManifold(C.manifold_batch_boolean(v, op.c()))
}

func BatchHull(ms ...*Manifold) *Manifold {
	v := manifoldVec(ms)
	defer C.manifold_delete_manifold_vec(v)
	return newManifold(C.manifold_batch_hull(v))
}

func manifoldVec(ms []*Manifold) *C.ManifoldManifoldVec {
	v := C.manifold_manifold_empty_vec()
	C.manifold_manifold_vec_reserve(v, C.size_t(len(ms)))
	for _, m := range ms {
		C.manifold_manifold_vec_push_back(v, m.c())
		runtime.KeepAlive(m)
	}
	return v
}

func manifoldsFromVec(v *C.ManifoldManifoldVec) []*Manifold {
	defer C.manifold_delete_manifold_vec(v)
	ms := make([]*Manifold, int(C.manifold_manifold_vec_length(v)))
	for i := range ms {
		ms[i] = newManifold(C.manifold_manifold_vec_get(v, C.size_t(i)))
	}
	return ms
}

func (m *Manifold) Boolean(o *Manifold, op Op) *Manifold {
	defer runtime.KeepAlive(m)
	defer runtime.KeepAlive(o)
	return newManifold(C.manifold_boolean(m.c(), o.c(), op.c()))
}

func (m *Manifold) Union(o *Manifold) *Manifold {
	return m.Boolean(o, OpAdd)
}

func (m *Manifold) Subtract(o *Manifold) *Manifold {
	return m.Boolean(o, OpSubtract)
}

func (m *Manifold) Intersect(o *Manifold) *Manifold {
	return m.Boolean(o, OpIntersect)
}

func (m *Manifold) Split(cutter *Manifold) (inside, outside *Manifold) {
	defer runtime.KeepAlive(m)
	defer runtime.KeepAlive(cutter)
	pair := C.manifold_split(m.c(), cutter.c())
	return newManifold(pair.first), newManifold(pair.second)
}

func (m *Manifold) SplitByPlane(normal math64.Vec3, offset float64) (above, below *Manifold) {
	defer runtime.KeepAlive(m)
	pair := C.manifold_split_by_plane(m.c(), C.double(normal.X), C.double(normal.Y), C.double(normal.Z), C.double(offset))
	return newManifold(pair.first), newManifold(pair.second)
}

func (m *Manifold) TrimByPlane(normal math64.Vec3, offset float64) *Manifold {
	defer runtime.KeepAlive(m)
	return newManifold(C.manifold_trim_by_plane(m.c(), C.double(normal.X), C.double(normal.Y), C.double(normal.Z), C.double(offset)))
}

func (m *Manifold) MinkowskiSum(o *Manifold) *Manifold {
	defer runtime.KeepAlive(m)
	defer runtime.KeepAlive(o)
	return newManifold(C.manifold_minkowski_sum(m.c(), o.c()))
}

func (m *Manifold) MinkowskiDifference(o *Manifold) *Manifold {
	defer runtime.KeepAlive(m)
	defer runtime.KeepAlive(o)
	return newManifold(C.manifold_minkowski_difference(m.c(), o.c()))
}

func (m *Manifold) Hull() *Manifold {
	defer runtime.KeepAlive(m)
	return newManifold(C.manifold_hull(m.c()))
}

func (m *Manifold) Slice(height float64) *CrossSection {
	defer runtime.KeepAlive(m)
	return crossSectionFromPolygons(C.manifold_slice(m.c(), C.double(height)))
}

func (m *Manifold) Project() *CrossSection {
	defer runtime.KeepAlive(m)
	return crossSectionFromPolygons(C.manifold_project(m.c()))
}

func (m *Manifold) Decompose() []*Manifold {
	defer runtime.KeepAlive(m)
	return manifoldsFromVec(C.manifold_decompose(m.c()))
}

func (m *Manifold) Translate(v math64.Vec3) *Manifold {
	defer runtime.KeepAlive(m)
	return newManifold(C.manifold_translate(m.c(), C.double(v.X), C.double(v.Y), C.double(v.Z)))
}

func (m *Manifold) Rotate(degrees math64.Vec3) *Manifold {
	defer runtime.KeepAlive(m)
	return newManifold(C.manifold_rotate(m.c(), C.double(degrees.X), C.double(degrees.Y), C.double(degrees.Z)))
}

func (m *Manifold) Scale(v math64.Vec3) *Manifold {
	defer runtime.KeepAlive(m)
	return newManifold(C.manifold_scale(m.c(), C.double(v.X), C.double(v.Y), C.double(v.Z)))
}

func (m *Manifold) Mirror(normal math64.Vec3) *Manifold {
	defer runtime.KeepAlive(m)
	return newManifold(C.manifold_mirror(m.c(), C.double(normal.X), C.double(normal.Y), C.double(normal.Z)))
}

func (m *Manifold) Transform(t math64.Mat4) *Manifold {
	defer runtime.KeepAlive(m)
	return newManifold(C.manifold_transform(m.c(),
		C.double(t.A00), C.double(t.A10), C.double(t.A20),
		C.double(t.A01), C.double(t.A11), C.double(t.A21),
		C.double(t.A02), C.double(t.A12), C.double(t.A22),
		C.double(t.A03), C.double(t.A13), C.double(t.A23)))
}

func (m *Manifold) Warp(fn func(math64.Vec3) math64.Vec3) *Manifold {
	defer runtime.KeepAlive(m)
	var r *Manifold
	invoke(fn, func(ctx unsafe.Pointer) {
		r = newManifold(C.manifold_warp_batch(m.c(), (*[0]byte)(C.goManifoldWarp3), ctx))
	})
	return r
}

func (m *Manifold) SetProperties(numProps int, fn func(newProps []float64, position math64.Vec3, oldProps []float64)) *Manifold {
	defer runtime.KeepAlive(m)
	pf := propertyFunc{fn: fn, numNew: numProps, numOld: m.NumProp()}
	var r *Manifold
	invoke(pf, func(ctx unsafe.Pointer) {
		r = newManifold(C.manifold_set_properties(m.c(), C.int(numProps), (*[0]byte)(C.goManifoldSetProperties), ctx))
	})
	return r
}

func (m *Manifold) CalculateNormals(minSharpAngle float64) *Manifold {
	defer runtime.KeepAlive(m)
	return newManifold(C.manifold_calculate_normals(m.c(), C.double(minSharpAngle)))
}

func (m *Manifold) CalculateCurvature(gaussianIndex, meanIndex int) *Manifold {
	defer runtime.KeepAlive(m)
	return newManifold(C.manifold_calculate_curvature(m.c(), C.int(gaussianIndex), C.int(meanIndex)))
}

func (m *Manifold) SmoothByNormals() *Manifold {
	defer runtime.KeepAlive(m)
	return newManifold(C.manifold_smooth_by_normals(m.c()))
}

func (m *Manifold) Refine(n int) *Manifold {
	defer runtime.KeepAlive(m)
	return newManifold(C.manifold_refine(m.c(), C.int(n)))
}

func (m *Manifold) RefineToLength(length float64) *Manifold {
	defer runtime.KeepAlive(m)
	return newManifold(C.manifold_refine_to_length(m.c(), C.double(length)))
}

func (m *Manifold) RefineToTolerance(tolerance float64) *Manifold {
	defer runtime.KeepAlive(m)
	return newManifold(C.manifold_refine_to_tolerance(m.c(), C.double(tolerance)))
}

func (m *Manifold) Simplify(tolerance float64) *Manifold {
	defer runtime.KeepAlive(m)
	return newManifold(C.manifold_simplify(m.c(), C.double(tolerance)))
}

func (m *Manifold) RemoveDegenerates() *Manifold {
	defer runtime.KeepAlive(m)
	return newManifold(C.manifold_remove_degenerates(m.c()))
}

func (m *Manifold) AsOriginal() *Manifold {
	defer runtime.KeepAlive(m)
	return newManifold(C.manifold_as_original(m.c(), -1))
}

func (m *Manifold) WithPrecision(relativePrecision float64) *Manifold {
	defer runtime.KeepAlive(m)
	return newManifold(C.manifold_with_precision(m.c(), C.double(relativePrecision)))
}

func (m *Manifold) Status() error {
	defer runtime.KeepAlive(m)
	return statusError(C.manifold_status(m.c()))
}

func (m *Manifold) IsEmpty() bool {
	defer runtime.KeepAlive(m)
	return C.manifold_is_empty(m.c()) != 0
}

func (m *Manifold) NumVert() int {
	defer runtime.KeepAlive(m)
	return int(C.manifold_num_vert(m.c()))
}

func (m *Manifold) NumEdge() int {
	defer runtime.KeepAlive(m)
	return int(C.manifold_num_edge(m.c()))
}

func (m *Manifold) NumTri() int {
	defer runtime.KeepAlive(m)
	return int(C.manifold_num_tri(m.c()))
}

func (m *Manifold) NumProp() int {
	defer runtime.KeepAlive(m)
	return int(C.manifold_num_prop(m.c()))
}

func (m *Manifold) NumPropVert() int {
	defer runtime.KeepAlive(m)
	return int(C.manifold_num_prop_vert(m.c()))
}

func (m *Manifold) Genus() int {
	defer runtime.KeepAlive(m)
	return int(C.manifold_genus(m.c()))
}

func (m *Manifold) Volume() float64 {
	defer runtime.KeepAlive(m)
	return float64(C.manifold_volume(m.c()))
}

func (m *Manifold) SurfaceArea() float64 {
	defer runtime.KeepAlive(m)
	return float64(C.manifold_surface_area(m.c()))
}

func (m *Manifold) Precision() float64 {
	defer runtime.KeepAlive(m)
	return float64(C.manifold_get_precision(m.c()))
}

func (m *Manifold) Epsilon() float64 {
	defer runtime.KeepAlive(m)
	return float64(C.manifold_epsilon(m.c()))
}

func (m *Manifold) OriginalID() int {
	defer runtime.KeepAlive(m)
	return int(C.manifold_original_id(m.c()))
}

func (m *Manifold) BoundingBox() math64.Box3 {
	defer runtime.KeepAlive(m)
	b := C.manifold_bounding_box(m.c())
	defer C.manifold_delete_box(b)
	return math64.Box3{From: vec3(C.manifold_box_min(b)), To: vec3(C.manifold_box_max(b))}
}

func (m *Manifold) MinGap(o *Manifold, searchLength float64) float64 {
	defer runtime.KeepAlive(m)
	defer runtime.KeepAlive(o)
	return float64(C.manifold_min_gap(m.c(), o.c(), C.double(searchLength)))
}

func (m *Manifold) WindingNumber(p math64.Vec3) int {
	defer runtime.KeepAlive(m)
	return int(C.manifold_winding_number(m.c(), C.double(p.X), C.double(p.Y), C.double(p.Z)))
}

func (m *Manifold) RayCast(origin, end math64.Vec3) []RayHit {
	defer runtime.KeepAlive(m)
	v := C.manifold_ray_cast(m.c(), C.double(origin.X), C.double(origin.Y), C.double(origin.Z), C.double(end.X), C.double(end.Y), C.double(end.Z))
	defer C.manifold_delete_ray_hit_vec(v)
	hits := make([]RayHit, int(C.manifold_ray_hit_vec_length(v)))
	for i := range hits {
		h := C.manifold_ray_hit_vec_get(v, C.size_t(i))
		hits[i] = RayHit{
			OriginalID: int(h.original_id),
			FaceID:     int(h.face_id),
			Distance:   float64(h.distance),
			Position:   vec3(h.position),
			Normal:     vec3(h.normal),
			Crossing:   int(h.crossing),
		}
	}
	return hits
}
