package manifold

/*
#include <manifold/manifoldc.h>
*/
import "C"

type Error int

const (
	ErrNonFiniteVertex              Error = C.MANIFOLD_NON_FINITE_VERTEX
	ErrNotManifold                  Error = C.MANIFOLD_NOT_MANIFOLD
	ErrVertexOutOfBounds            Error = C.MANIFOLD_VERTEX_OUT_OF_BOUNDS
	ErrPropertiesWrongLength        Error = C.MANIFOLD_PROPERTIES_WRONG_LENGTH
	ErrMissingPositionProperties    Error = C.MANIFOLD_MISSING_POSITION_PROPERTIES
	ErrMergeVectorsDifferentLengths Error = C.MANIFOLD_MERGE_VECTORS_DIFFERENT_LENGTHS
	ErrMergeIndexOutOfBounds        Error = C.MANIFOLD_MERGE_INDEX_OUT_OF_BOUNDS
	ErrTransformWrongLength         Error = C.MANIFOLD_TRANSFORM_WRONG_LENGTH
	ErrRunIndexWrongLength          Error = C.MANIFOLD_RUN_INDEX_WRONG_LENGTH
	ErrFaceIDWrongLength            Error = C.MANIFOLD_FACE_ID_WRONG_LENGTH
	ErrInvalidConstruction          Error = C.MANIFOLD_INVALID_CONSTRUCTION
	ErrResultTooLarge               Error = C.MANIFOLD_RESULT_TOO_LARGE
	ErrInvalidTangents              Error = C.MANIFOLD_INVALID_TANGENTS
	ErrCancelled                    Error = C.MANIFOLD_CANCELLED
)

func (e Error) Error() string {
	return "manifold: " + C.GoString(C.manifold_error_string(C.ManifoldError(e)))
}

func statusError(s C.ManifoldError) error {
	if s == C.MANIFOLD_NO_ERROR {
		return nil
	}
	return Error(s)
}
