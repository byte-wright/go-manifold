package manifold

/*
#include <manifold/manifoldc.h>
*/
import "C"

import (
	"runtime"
	"unsafe"

	"gitlab.com/bytewright/gmath/math64"
)

// Mesh mirrors upstream's MeshGL64, with positions split out of the property
// array. Properties holds PropertyCount values per vertex after the position.
type Mesh struct {
	Vertices      []math64.Vec3
	Triangles     [][3]int
	PropertyCount int
	Properties    []float64
	MergeFrom     []int
	MergeTo       []int
	RunIndex      []int
	RunOriginalID []int
	FaceID        []int
}

func FromMesh(mesh *Mesh) (*Manifold, error) {
	if len(mesh.Properties) != len(mesh.Vertices)*mesh.PropertyCount {
		return nil, ErrPropertiesWrongLength
	}
	if len(mesh.MergeFrom) != len(mesh.MergeTo) {
		return nil, ErrMergeVectorsDifferentLengths
	}
	if len(mesh.FaceID) != 0 && len(mesh.FaceID) != len(mesh.Triangles) {
		return nil, ErrFaceIDWrongLength
	}

	numProp := 3 + mesh.PropertyCount
	props := make([]float64, len(mesh.Vertices)*numProp)
	for i, v := range mesh.Vertices {
		row := props[i*numProp : (i+1)*numProp]
		row[0], row[1], row[2] = v.X, v.Y, v.Z
		copy(row[3:], mesh.Properties[i*mesh.PropertyCount:(i+1)*mesh.PropertyCount])
	}
	tris := make([]uint64, len(mesh.Triangles)*3)
	for i, t := range mesh.Triangles {
		tris[i*3], tris[i*3+1], tris[i*3+2] = uint64(t[0]), uint64(t[1]), uint64(t[2])
	}

	var pin runtime.Pinner
	defer pin.Unpin()
	opts := C.manifold_meshgl64_options_init()
	opts.run_indices = (*C.uint64_t)(pinned(&pin, toUints[uint64](mesh.RunIndex)))
	opts.run_indices_length = C.size_t(len(mesh.RunIndex))
	opts.run_original_ids = (*C.uint32_t)(pinned(&pin, toUints[uint32](mesh.RunOriginalID)))
	opts.run_original_ids_length = C.size_t(len(mesh.RunOriginalID))
	opts.merge_from_vert = (*C.uint64_t)(pinned(&pin, toUints[uint64](mesh.MergeFrom)))
	opts.merge_to_vert = (*C.uint64_t)(pinned(&pin, toUints[uint64](mesh.MergeTo)))
	opts.merge_verts_length = C.size_t(len(mesh.MergeFrom))
	opts.face_id = (*C.uint64_t)(pinned(&pin, toUints[uint64](mesh.FaceID)))

	g := C.manifold_meshgl64_w_options(
		(*C.double)(pinned(&pin, props)), C.size_t(len(mesh.Vertices)), C.size_t(numProp),
		(*C.uint64_t)(pinned(&pin, tris)), C.size_t(len(mesh.Triangles)),
		&opts)
	defer C.manifold_delete_meshgl64(g)

	m := newManifold(C.manifold_of_meshgl64(g))
	if err := m.Status(); err != nil {
		m.Close()
		return nil, err
	}
	return m, nil
}

func (m *Manifold) Mesh() *Mesh {
	defer runtime.KeepAlive(m)
	g := C.manifold_get_meshgl64(m.c())
	defer C.manifold_delete_meshgl64(g)

	numProp := int(C.manifold_meshgl64_num_prop(g))
	numVert := int(C.manifold_meshgl64_num_vert(g))
	numTri := int(C.manifold_meshgl64_num_tri(g))
	props := view[float64](unsafe.Pointer(C.manifold_meshgl64_vert_properties(g)), numVert*numProp)
	tris := view[uint64](unsafe.Pointer(C.manifold_meshgl64_tri_verts(g)), numTri*3)

	mesh := &Mesh{
		Vertices:      make([]math64.Vec3, numVert),
		Triangles:     make([][3]int, numTri),
		PropertyCount: numProp - 3,
	}
	if mesh.PropertyCount > 0 {
		mesh.Properties = make([]float64, 0, numVert*mesh.PropertyCount)
	}
	for i := range mesh.Vertices {
		row := props[i*numProp : (i+1)*numProp]
		mesh.Vertices[i] = math64.Vec3{X: row[0], Y: row[1], Z: row[2]}
		mesh.Properties = append(mesh.Properties, row[3:]...)
	}
	for i := range mesh.Triangles {
		mesh.Triangles[i] = [3]int{int(tris[i*3]), int(tris[i*3+1]), int(tris[i*3+2])}
	}

	mesh.MergeFrom = toInts(view[uint64](unsafe.Pointer(C.manifold_meshgl64_merge_from_vert(g)), int(C.manifold_meshgl64_merge_length(g))))
	mesh.MergeTo = toInts(view[uint64](unsafe.Pointer(C.manifold_meshgl64_merge_to_vert(g)), int(C.manifold_meshgl64_merge_length(g))))
	mesh.RunIndex = toInts(view[uint64](unsafe.Pointer(C.manifold_meshgl64_run_index(g)), int(C.manifold_meshgl64_run_index_length(g))))
	mesh.RunOriginalID = toInts(view[uint32](unsafe.Pointer(C.manifold_meshgl64_run_original_id(g)), int(C.manifold_meshgl64_run_original_id_length(g))))
	mesh.FaceID = toInts(view[uint64](unsafe.Pointer(C.manifold_meshgl64_face_id(g)), int(C.manifold_meshgl64_face_id_length(g))))
	return mesh
}

func pinned[T any](pin *runtime.Pinner, s []T) unsafe.Pointer {
	if len(s) == 0 {
		return nil
	}
	pin.Pin(&s[0])
	return unsafe.Pointer(&s[0])
}

func toUints[U uint32 | uint64](s []int) []U {
	if len(s) == 0 {
		return nil
	}
	r := make([]U, len(s))
	for i, v := range s {
		r[i] = U(v)
	}
	return r
}

func toInts[U uint32 | uint64](s []U) []int {
	if len(s) == 0 {
		return nil
	}
	r := make([]int, len(s))
	for i, v := range s {
		r[i] = int(v)
	}
	return r
}
