package native

//go:generate ./sync-upstream.sh v4.0.0

// #cgo CXXFLAGS: -std=c++17 -DNDEBUG -w
// #cgo CXXFLAGS: -I${SRCDIR}/upstream/include -I${SRCDIR}/upstream/src
// #cgo CXXFLAGS: -I${SRCDIR}/upstream/bindings/c -I${SRCDIR}/upstream/bindings/c/include
import "C"
