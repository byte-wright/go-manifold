package manifold

/*
#include <manifold/manifoldc.h>
*/
import "C"

import (
	"unsafe"

	"gitlab.com/bytewright/gmath/math64"
)

func cPolygons(polygons []math64.Path2) *C.ManifoldPolygons {
	simple := make([]*C.ManifoldSimplePolygon, len(polygons))
	for i, p := range polygons {
		simple[i] = C.manifold_simple_polygon(vec2Ptr(p), C.size_t(len(p)))
	}
	var first **C.ManifoldSimplePolygon
	if len(simple) > 0 {
		first = &simple[0]
	}
	ps := C.manifold_polygons(first, C.size_t(len(simple)))
	for _, s := range simple {
		C.manifold_delete_simple_polygon(s)
	}
	return ps
}

func goPolygons(ps *C.ManifoldPolygons) []math64.Path2 {
	paths := make([]math64.Path2, int(C.manifold_polygons_length(ps)))
	for i := range paths {
		path := make(math64.Path2, int(C.manifold_polygons_simple_length(ps, C.size_t(i))))
		for j := range path {
			path[j] = vec2(C.manifold_polygons_get_point(ps, C.size_t(i), C.size_t(j)))
		}
		paths[i] = path
	}
	return paths
}

// Triangulate returns triangles indexing into the points of all polygons, numbered
// in order as if the polygons were concatenated.
func Triangulate(polygons []math64.Path2, epsilon float64) [][3]int {
	ps := cPolygons(polygons)
	defer C.manifold_delete_polygons(ps)
	t := C.manifold_triangulate(ps, C.double(epsilon))
	defer C.manifold_delete_triangulation(t)
	n := int(C.manifold_triangulation_num_tri(t))
	idx := view[C.int](unsafe.Pointer(C.manifold_triangulation_tri_verts(t)), n*3)
	tris := make([][3]int, n)
	for i := range tris {
		tris[i] = [3]int{int(idx[i*3]), int(idx[i*3+1]), int(idx[i*3+2])}
	}
	return tris
}
