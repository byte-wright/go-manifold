package manifold

/*
#include <stdlib.h>
#include <manifold/manifoldc.h>

extern void goManifoldWriteOBJ(char*, void*);
*/
import "C"

import (
	"io"
	"runtime"
	"unsafe"
)

func ReadOBJ(r io.Reader) (*Manifold, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	src := C.CString(string(data))
	defer C.free(unsafe.Pointer(src))
	m := newManifold(C.manifold_read_obj(src))
	if err := m.Status(); err != nil {
		m.Close()
		return nil, err
	}
	return m, nil
}

func (m *Manifold) WriteOBJ(w io.Writer) error {
	defer runtime.KeepAlive(m)
	ow := &objWriter{w: w}
	invoke(ow, func(ctx unsafe.Pointer) {
		C.manifold_write_obj(m.c(), (*[0]byte)(C.goManifoldWriteOBJ), ctx)
	})
	return ow.err
}
