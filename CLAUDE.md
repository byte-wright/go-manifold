# go-manifold

cgo bindings for [Manifold](https://github.com/elalish/manifold) (pinned v4.0.0)
over its C API (`manifoldc.h`), with gmath `math64` types in the public API.

## Commands

- Build / test: `go build ./...`, `go test ./...` (cold build ~8s on 24 cores)
- Vet / format: `go vet ./...`, `gofmt -l .`
- Pointer-rule check: `GOEXPERIMENT=cgocheck2 go test ./...`; also run `-race`
  and `GOGC=1` after touching lifetime or callback code.
- Update upstream: change the tag in [internal/native/native.go](internal/native/native.go),
  then `go generate ./internal/native`. Never edit `internal/native/upstream/` or the
  generated `src_*.cpp` / `cbind_*.cpp` / `vendor.go` / `keep.go` by hand.

## Layout

- Root package `manifold`: the whole public API. Its cgo preambles only
  `#include <manifold/manifoldc.h>`.
- [internal/native/](internal/native/): compiles the C++. Holds the vendored
  upstream tree and one stub per upstream `.cpp`, because cgo only compiles files
  in the package directory. The root package blank-imports it and the C symbols
  resolve at link time.

## Gotchas

- `MANIFOLD_PAR` must be defined (`-1` = sequential). It is set inside each stub,
  because cgo's flag allowlist rejects `-DMANIFOLD_PAR=-1`.
- `version.h` is normally produced by cmake; the sync script writes it.
- `go mod vendor` only copies directories of imported packages. `vendor.go` and the
  `keep.go` files (build tag `gomanifold_vendor`, never built) make vendoring pull
  in the upstream sources. Removing them breaks consumers who vendor.
- Lifetime: wrappers free their pointer with `runtime.AddCleanup`. Every method
  must `defer runtime.KeepAlive(x)` for each wrapper whose pointer it passes to C,
  or the cleanup can free it mid-call. Loops that hand wrappers to C call
  `runtime.KeepAlive` per element.
- Go memory passed to C must not contain Go pointers: `FromMesh` pins its slices
  with `runtime.Pinner` because the options struct points at them.
- Callbacks go through `//export` functions in [callbacks.go](callbacks.go) with a
  `cgo.Handle` as the C `void* ctx`. Panics are caught there and raised again in
  `invoke` after C returns; they must never unwind through C++ frames.
- Prefer upstream's `*_batch` C variants (one call with all points) over per-point
  callbacks.
- math64 `Vec2`/`Vec3` are passed to C in place; [types.go](types.go) asserts their
  size matches `ManifoldVec2`/`ManifoldVec3` at compile time.
- gmath matrices are `A<row><col>`, column-major. The C transform functions take
  columns, so `Transform` passes `A00,A10,A20, A01,…, A03,A13,A23`.
- All upstream `throw`s are behind `MANIFOLD_DEBUG`; errors come back as
  `ManifoldError` status codes, mapped to the `Error` type.

## Conventions

- No comments unless they explain a non-obvious why.
- Tests use `github.com/byte-wright/expect`, in package `manifold_test`.
