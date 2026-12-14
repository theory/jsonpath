package spec

//go:generate stringer -linecomment -output op_string.go -type CompOp

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"unsafe"
)

// CompOp defines the JSONPath [filter comparison operators].
//
// [filter comparison operators]: https://www.rfc-editor.org/rfc/rfc9535.html#name-comparisons
type CompOp uint8

const (
	// EqualTo is the == operator.
	EqualTo CompOp = iota + 1 // ==
	// NotEqualTo is the != operator.
	NotEqualTo // !=
	// LessThan is the < operator.
	LessThan // <
	// GreaterThan is the > operator.
	GreaterThan // >
	// LessThanEqualTo is the <= operator.
	LessThanEqualTo // <=
	// GreaterThanEqualTo is the >= operator.
	GreaterThanEqualTo // >=
)

// CompVal defines the interface for comparable values in filter
// expressions. Implemented by:
//
//   - [LiteralArg]
//   - [SingularQueryExpr]
//   - [FuncExpr]
type CompVal interface {
	stringWriter
	// asValue returns the value to be compared.
	asValue(current, root any) PathValue
}

// CompExpr is a filter expression that compares two values, which themselves
// may themselves be the output of expressions. Interfaces implemented:
//
//   - [BasicExpr]
//   - [fmt.Stringer]
type CompExpr struct {
	left  CompVal
	op    CompOp
	right CompVal
}

// Comparison creates and returns a new [CompExpr] that uses op to compare
// left and right.
func Comparison(left CompVal, op CompOp, right CompVal) *CompExpr {
	return &CompExpr{left, op, right}
}

// Left returns the left operand of the comparison.
func (ce *CompExpr) Left() CompVal { return ce.left }

// Op returns the comparison operator.
func (ce *CompExpr) Op() CompOp { return ce.op }

// Right returns the right operand of the comparison.
func (ce *CompExpr) Right() CompVal { return ce.right }

// writeTo writes a string representation of ce to buf. Defined by
// [stringWriter].
func (ce *CompExpr) writeTo(buf *strings.Builder) {
	ce.left.writeTo(buf)
	fmt.Fprintf(buf, " %v ", ce.op)
	ce.right.writeTo(buf)
}

// String returns the string representation of ce.
func (ce *CompExpr) String() string {
	var buf strings.Builder
	ce.writeTo(&buf)
	return buf.String()
}

// testFilter uses ce.Op to compare the values returned by ce.Left and
// ce.Right relative to current and root. Defined by [BasicExpr].
func (ce *CompExpr) testFilter(current, root any) bool {
	left, ok := toComparable(ce.left.asValue(current, root))
	if !ok {
		return false
	}
	right, ok := toComparable(ce.right.asValue(current, root))
	if !ok {
		return false
	}

	switch ce.op {
	case EqualTo:
		return equalTo(left, right)
	case NotEqualTo:
		return !equalTo(left, right)
	case LessThan:
		return lessThan(left, right) == ltTrue
	case GreaterThan:
		return lessThan(left, right) == ltFalse && !equalTo(left, right)
	case LessThanEqualTo:
		return lessThan(left, right) == ltTrue || equalTo(left, right)
	case GreaterThanEqualTo:
		return lessThan(left, right) == ltFalse || equalTo(left, right)
	default:
		panic(fmt.Sprintf("Unknown operator %v", ce.op))
	}
}

// toFloat converts val to a float64 if it is a numeric value, setting ok to
// true. Otherwise it returns false for ok.
func toFloat(val any) (float64, bool) {
	switch val := val.(type) {
	case int:
		return float64(val), true
	case int8:
		return float64(val), true
	case int16:
		return float64(val), true
	case int32:
		return float64(val), true
	case int64:
		return float64(val), true
	case uint:
		return float64(val), true
	case uint8:
		return float64(val), true
	case uint16:
		return float64(val), true
	case uint32:
		return float64(val), true
	case uint64:
		return float64(val), true
	case float32:
		return float64(val), true
	case float64:
		return val, true
	case json.Number:
		f, err := val.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

// equalTo returns true if left and right are equal.
func equalTo(x, y any) bool {
	if x == nil || y == nil {
		return x == y
	}
	return deepEqual(reflect.ValueOf(x), reflect.ValueOf(y), make(map[visit]bool))
}

// pointerFor returns an [unsafe.Pointer] for v. Its [reflect.Value.Kind] must
// be one of:
//   - [reflect.Slice]
//   - [reflect.Map]
//   - [reflect.Interface]
//   - [reflect.Pointer]
func pointerFor(v reflect.Value) unsafe.Pointer {
	switch v.Kind() {
	case reflect.Interface:
		f := v.Interface()
		// Source - https://stackoverflow.com/a/57698257
		// Posted by Laevus Dexter, modified by community.
		// Retrieved 2026-11-25, License - CC BY-SA 4.0
		type face struct{ typ, ptr unsafe.Pointer }
		//nolint:gosec // disable G103
		return (*face)(unsafe.Pointer(&f)).ptr
	default:
		return v.UnsafePointer()
	}
}

// deepEqual must keep track of in-progress checks comparisons. The algorithm
// assumes that all comparisons in progress are true when it reencounters
// them. Visited comparisons are stored in a map indexed by visit.
type visit struct {
	a1  unsafe.Pointer
	a2  unsafe.Pointer
	typ reflect.Type
}

// seen returns true if v1 and v2 have previously been seen during the
// execution of deepEqual and are equivalent.
func seen(v1, v2 reflect.Value, visited map[visit]bool) bool {
	// Nil pointers cannot be cyclic. Avoid putting them in the visited map.
	if v1.IsNil() || v2.IsNil() {
		return false
	}
	addr1 := pointerFor(v1)
	addr2 := pointerFor(v2)
	if uintptr(addr1) > uintptr(addr2) {
		// Canonicalize order to reduce number of entries in visited.
		// Assumes non-moving garbage collector.
		addr1, addr2 = addr2, addr1
	}

	// Short circuit if references are already seen.
	v := visit{addr1, addr2, v1.Type()}
	if visited[v] {
		return true
	}

	// Remember for later.
	visited[v] = true

	return false
}

// deepEqualArrays recursively compares the values of v1 and v2 for
// equivalence. The [reflect.Value.Kind] of v1 and v2 must be either
// [reflect.Slice] or [reflect.Array]; mixed kinds are acceptable.
func deepEqualArrays(v1, v2 reflect.Value, visited map[visit]bool) bool {
	if v1.Len() != v2.Len() {
		return false
	}
	for i := range v1.Len() {
		if !deepEqual(v1.Index(i), v2.Index(i), visited) {
			return false
		}
	}
	return true
}

// deepEqualMaps recursively compares the values of v1 and v2 for equivalence.
// The [reflect.Value.Kind] of v1 and v2 must be [reflect.Map].
func deepEqualMaps(v1, v2 reflect.Value, visited map[visit]bool) bool {
	if seen(v1, v2, visited) {
		return true
	}
	if v1.Len() != v2.Len() {
		return false
	}
	if v1.UnsafePointer() == v2.UnsafePointer() {
		return true
	}
	iter := v1.MapRange()
	for iter.Next() {
		val1 := iter.Value()
		val2 := v2.MapIndex(iter.Key())
		if !deepEqual(val1, val2, visited) {
			return false
		}
	}
	return true
}

// deepEqualKinds compares v1 and v2 of different [reflect.Value.Kind] values.
// It considers all numerical values comparable by conversion to float64, and
// considers arrays and slices to be comparable.
func deepEqualKinds(v1, v2 reflect.Value, visited map[visit]bool) bool {
	// Numbers must compare as floats.
	if left, ok := toFloat(v1.Interface()); ok {
		if right, ok := toFloat(v2.Interface()); ok {
			return left == right
		}
		return false
	}

	// Can compare any kind of array or slice.
	if (v1.Kind() == reflect.Array || v1.Kind() == reflect.Slice) &&
		(v2.Kind() == reflect.Array || v2.Kind() == reflect.Slice) {
		return deepEqualArrays(v1, v2, visited)
	}

	return false
}

// deepEqual tests for deep equality using reflected types. The visited
// argument tracks comparisons that have already been seen, which allows short
// circuiting on recursive types. Based on [reflect.DeepEqual], but compares
// numerics of any type at any nesting level and compares slices to arrays.
//
//nolint:funlen
func deepEqual(v1, v2 reflect.Value, visited map[visit]bool) bool {
	if !v1.IsValid() || !v2.IsValid() {
		return v1.IsValid() == v2.IsValid()
	}

	// Handle cases where different kinds are acceptable.
	if v1.Kind() != v2.Kind() {
		return deepEqualKinds(v1, v2, visited)
	}

	// Everything else must be the same kind.
	switch v1.Kind() {
	case reflect.Array:
		return deepEqualArrays(v1, v2, visited)
	case reflect.Slice:
		if v1.UnsafePointer() == v2.UnsafePointer() {
			return true
		}
		if seen(v1, v2, visited) {
			return true
		}
		return deepEqualArrays(v1, v2, visited)
	case reflect.Interface:
		if v1.IsNil() || v2.IsNil() {
			return v1.IsNil() == v2.IsNil()
		}
		if seen(v1, v2, visited) {
			return true
		}
		return deepEqual(v1.Elem(), v2.Elem(), visited)
	case reflect.Pointer:
		if v1.UnsafePointer() == v2.UnsafePointer() {
			return true
		}
		if seen(v1, v2, visited) {
			return true
		}
		return deepEqual(v1.Elem(), v2.Elem(), visited)
	case reflect.Struct:
		for i := range v1.NumField() {
			if !deepEqual(v1.Field(i), v2.Field(i), visited) {
				return false
			}
		}
		return true
	case reflect.Map:
		return deepEqualMaps(v1, v2, visited)
	case reflect.String:
		// Handle supported numeric interfaces (json.Number).
		if f64Left, ok := toFloat(v1.Interface()); ok {
			if f64Right, ok := toFloat(v2.Interface()); ok {
				return f64Left == f64Right
			}
			return false
		}
		return v1.String() == v2.String()
	case reflect.Bool:
		return v1.Bool() == v2.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v1.Int() == v2.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v1.Uint() == v2.Uint()
	case reflect.Float32, reflect.Float64:
		return v1.Float() == v2.Float()
	case reflect.Complex64, reflect.Complex128:
		return v1.Complex() == v2.Complex()
	case reflect.Chan, reflect.Func:
		return v1.UnsafePointer() == v2.UnsafePointer()
	default:
		if v1.CanInterface() {
			// Normal equality suffices.
			return v1.Interface() == v2.Interface()
		}
		return false
	}
}

const (
	ltInvalid int8 = -1
	ltFalse   int8 = 0
	ltTrue    int8 = 1
)

// lessThan returns [ltTrue] or [ltFalse] if left and right are both
// numeric values or string values in which left evaluates to less than right.
// Otherwise it returns [ltInvalid].
func lessThan(left, right any) int8 {
	if left, ok := toFloat(left); ok {
		if right, ok := toFloat(right); ok {
			if left < right {
				return ltTrue
			}
			return ltFalse
		}
		return ltInvalid
	}

	if left, ok := left.(string); ok {
		if right, ok := right.(string); ok {
			if left < right {
				return ltTrue
			}
			return ltFalse
		}
	}

	return ltInvalid
}

// nothing represents the special Nothing value defined by the spec, returned
// [toComparable] for a nil [PathValue] or an empty [NodesType].
type nothing struct{}

// toComparable converts val to a valid JSON value. Useful when val is a
// [ValueType], [LogicalType], or [NodesType]. Returns false when the value is
// not comparable, currently when a [NodesType] contains more than a single
// value.
func toComparable(val PathValue) (any, bool) {
	switch val := val.(type) {
	case nil:
		// Always a nil *ValueType, represents the special Nothing value.
		return nothing{}, true
	case *ValueType:
		return val.any, true
	case LogicalType:
		return val.Bool(), true
	case NodesType:
		switch len(val) {
		case 0:
			// Represents the special Nothing value.
			return nothing{}, true
		case 1:
			return val[0], true
		default:
			return nil, false
		}
	default:
		panic(fmt.Sprintf("Unknown PathValue %T", val))
	}
}
