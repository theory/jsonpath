package spec

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompOp(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		op  CompOp
		str string
	}{
		{EqualTo, "=="},
		{NotEqualTo, "!="},
		{LessThan, "<"},
		{LessThanEqualTo, "<="},
		{GreaterThan, ">"},
		{GreaterThanEqualTo, ">="},
	} {
		assert.Equal(t, tc.str, tc.op.String())
	}
}

type TestInterface interface {
	X()
}

type TestInterfaceImpl struct {
	Num int
}

func (*TestInterfaceImpl) X() {}

//nolint:ireturn
func NilTestInterface() TestInterface { return nil }

//nolint:ireturn
func NumTestInterface(n int) TestInterface { return &TestInterfaceImpl{n} }

func TestEqualTo(t *testing.T) {
	t.Parallel()

	aSlice := []int{0, 1, 4}
	oSlice := []int{0, 1, 4}
	cycle := []any{1, 2, nil}
	cycle[2] = cycle
	pointer := &TestInterfaceImpl{42}
	pointer2 := &TestInterfaceImpl{34}
	pointer3 := &TestInterfaceImpl{42}
	aMap := map[string]int{"hi": 2}
	cycleMap := map[string]any{}
	cycleMap["x"] = cycleMap
	ptr := NumTestInterface(42)
	channel := make(chan int)
	var (
		nilSlice []any
		nilMap   map[string]any
		nilFunc  func()
		nilChan  chan int
		nilPtr   *TestInterfaceImpl
		nilFace  any
		face     any = 1
		face1    any = 1
		face2    any = 2
	)

	for _, tc := range []struct {
		test  string
		left  any
		right any
		exp   bool
	}{
		{"int_zeros", 0, 0, true},
		{"int_ones", 1, 1, true},
		{"int_zero_one", 0, 1, false},
		{"int8_zeros", int8(0), int8(0), true},
		{"int8_ones", int8(1), int8(1), true},
		{"int8_zero_one", int8(0), int8(1), false},
		{"int16_zeros", int16(0), int16(0), true},
		{"int16_ones", int16(1), int16(1), true},
		{"int16_zero_one", int16(0), int16(1), false},
		{"int32_zeros", int32(0), int32(0), true},
		{"int32_ones", int32(1), int32(1), true},
		{"int32_zero_one", int32(0), int32(1), false},
		{"int64_zeros", int64(0), int64(0), true},
		{"int64_ones", int64(1), int64(1), true},
		{"int64_zero_one", int64(0), int64(1), false},
		{"uint_zeros", uint(0), uint(0), true},
		{"uint_ones", uint(1), uint(1), true},
		{"uint_zero_one", uint(0), uint(1), false},
		{"uint8_zeros", uint8(0), uint8(0), true},
		{"uint8_ones", uint8(1), uint8(1), true},
		{"uint8_zero_one", uint8(0), uint8(1), false},
		{"uint16_zeros", uint16(0), uint16(0), true},
		{"uint16_ones", uint16(1), uint16(1), true},
		{"uint16_zero_one", uint16(0), uint16(1), false},
		{"uint32_zeros", uint32(0), uint32(0), true},
		{"uint32_ones", uint32(1), uint32(1), true},
		{"uint32_zero_one", uint32(0), uint32(1), false},
		{"uint64_zeros", uint64(0), uint64(0), true},
		{"uint64_ones", uint64(1), uint64(1), true},
		{"uint64_zero_one", uint64(0), uint64(1), false},
		{"float32_zeros", float32(0), float32(0), true},
		{"float32_ones", float32(1), float32(1), true},
		{"float32_zero_one", float32(0), float32(1), false},
		{"float64_zeros", float64(0), float64(0), true},
		{"float64_ones", float64(1), float64(1), true},
		{"float64_zero_one", float64(0), float64(1), false},
		{"json_number_eq", json.Number("0"), json.Number("0.0"), true},
		{"json_number_ne", json.Number("1024"), json.Number("0.0"), false},
		{"json_number_invalid", json.Number("not a number"), json.Number("0.0"), false},
		{"json_number_invalid_ref", json.Number("0.0"), json.Number("not a number"), false},
		{"int_float_true", int64(10), float64(10), true},
		{"int_float_false", int64(10), float64(11), false},
		{"empty_strings", "", "", true},
		{"strings", "xyz", "xyz", true},
		{"strings_false", "xyz", "abc", false},
		{"unicode_strings", "foü", "foü", true},
		{"emoji_strings", "hi 😀", "hi 😀", true},
		{"trues", true, true, true},
		{"true_false", true, false, false},
		{"slices_equal", []any{1, 2, 3}, []any{1, 2, 3}, true},
		{"slices_ne_len", []any{1, 2, 3}, []any{1, 2, 3, 4}, false},
		{"slices_ne", []any{1, 2, 3}, []any{1, 2, 4}, false},
		{"slice_numbers", []any{1, 2, 3}, []any{1.0, 2, 3.0}, true},
		{"slice_diff_types", []int{1, 2, 3}, []float32{1.0, 2, 3.0}, true},
		{"arrays_equal", [3]any{1, 2, 3}, [3]any{1, 2, 3}, true},
		{"arrays_ne_len", [3]any{1, 2, 3}, [4]any{1, 2, 3, 4}, false},
		{"arrays_ne", [3]any{1, 2, 3}, [3]any{1, 2, 4}, false},
		{"array_numbers", [3]any{1, 2, 3}, [3]any{1.0, 2, 3.0}, true},
		{"array_diff_types", [3]int{1, 2, 3}, [3]float32{1.0, 2, 3.0}, true},
		{"nils", nil, nil, true},
		{"nil_slices", nilSlice, nilSlice, true},
		{"nested_nil_slices", []any{nilSlice, nilSlice}, []any{nilSlice, nilSlice}, true},
		{"typed_slices", []int{1, 2}, []any{1, 2}, true},
		{"nested_repeated_typed_slices", [][]int{aSlice, oSlice}, [][]int{oSlice, aSlice}, true},
		{"nil_maps", nilMap, nilMap, true},
		{"nested_nil_maps", []any{nilMap, nilMap}, []any{nilMap, nilMap}, true},
		{"nil_not_nil", nil, 2, false},
		{"objects_eq", map[string]any{"x": 1, "y": 2}, map[string]any{"x": 1, "y": 2}, true},
		{"object_keys_ne", map[string]any{"x": 1, "y": 2}, map[string]any{"x": 1, "z": 2}, false},
		{"object_vals_ne", map[string]any{"x": 1, "y": 2}, map[string]any{"x": 1, "y": 3}, false},
		{"object_lens_ne", map[string]any{"x": 1, "y": 2}, map[string]any{"x": 1}, false},
		{"object_numbers", map[string]any{"x": 1, "y": 2}, map[string]any{"x": 1.0, "y": 2.0}, true},
		{
			"nested_numbers",
			map[string]any{"x": []int{42, 99}, "y": map[string]int{"a": 6, "b": 7}},
			map[string]any{"x": []float32{42, 99}, "y": map[string]float32{"a": 6.0, "b": 7.0}},
			true,
		},
		{"repeat_slices", []any{aSlice, aSlice}, []any{aSlice, aSlice}, true},
		{"cycle_slices", cycle, cycle, true},
		{"nested_cycles_eq", []any{cycle, cycle}, []any{cycle, cycle}, true},
		{"multi_nested_cycle_slices", map[string]any{"x": cycle}, map[string]any{"x": cycle}, true},
		{"repeat_maps", []any{aMap, aMap}, []any{aMap, aMap}, true},
		{"nested_repeat_maps", []map[string]int{aMap, aMap}, []map[string]int{aMap, aMap}, true},
		{"cycle_maps", cycleMap, cycleMap, true},
		{"nested_cycle_maps", []any{1, cycleMap}, []any{1, cycleMap}, true},
		{"multi_nested_cycle_maps", []any{cycleMap, cycleMap}, []any{cycleMap, cycleMap}, true},
		{"nils", nil, nil, true},
		{"nil_ptrs", NilTestInterface(), NilTestInterface(), true},
		{"one_nil_ptrs", NilTestInterface(), NumTestInterface(1), false},
		{"ptrs", NumTestInterface(1), NumTestInterface(1), true},
		{"ptrs_ne", NumTestInterface(1), NumTestInterface(2), false},
		{"nested_nil_ptrs", []any{NilTestInterface()}, []any{NilTestInterface()}, true},
		{"nested_one_nil_ptrs", []any{NilTestInterface()}, []any{NumTestInterface(1)}, false},
		{"nested_ptrs_eq", []any{NumTestInterface(1)}, []any{NumTestInterface(1)}, true},
		{"same_ptrs", ptr, ptr, true},
		{"same_nested_ptrs", []any{ptr, ptr}, []any{ptr, ptr}, true},
		{"empty_structs", TestInterfaceImpl{}, TestInterfaceImpl{}, true},
		{"same_structs", TestInterfaceImpl{1}, TestInterfaceImpl{1}, true},
		{"diff_structs", TestInterfaceImpl{1}, TestInterfaceImpl{2}, false},
		{"empty_p_structs", &TestInterfaceImpl{}, &TestInterfaceImpl{}, true},
		{"same_p_structs", &TestInterfaceImpl{1}, &TestInterfaceImpl{1}, true},
		{"diff_p_structs", &TestInterfaceImpl{1}, &TestInterfaceImpl{2}, false},
		{"struct_private", reflect.ValueOf(cycle).Index(0), reflect.ValueOf(cycle).Index(0), false},
		{"diff_struct_private", reflect.ValueOf(cycle).Index(0), reflect.ValueOf(cycle).Index(1), false},
		{"same_pointer", pointer, pointer, true},
		{"diff_pointers", pointer, pointer2, false},
		{"equal_pointers", pointer, pointer3, true},
		{"repeat_equal_pointers", []any{pointer, pointer}, []any{pointer3, pointer3}, true},
		{"same_nested_pointer", []*TestInterfaceImpl{pointer}, []*TestInterfaceImpl{pointer}, true},
		{
			"same_nested_pointer_repeated",
			[]*TestInterfaceImpl{pointer, pointer},
			[]*TestInterfaceImpl{pointer, pointer},
			true,
		},
		{
			"diff_nested_pointers_repeated",
			[]*TestInterfaceImpl{pointer, pointer2},
			[]*TestInterfaceImpl{pointer2, pointer},
			false,
		},
		{"repeated_pointer", []any{pointer, pointer}, []any{pointer, pointer}, true},
		{"nil_pointer", nilPtr, nilPtr, true},
		{"pointer_and_nil", pointer, nilPtr, false},
		{"nested_mixed_pointers", []*TestInterfaceImpl{pointer, nilPtr}, []*TestInterfaceImpl{nilPtr, pointer}, false},
		{"pointers_to_equal_slices", &[]int{1}, &[]int{1}, true},
		{"nested_pointers_to_equal_slices", []*[]int{&aSlice, &oSlice}, []*[]int{&oSlice, &aSlice}, true},
		{"same_map", aMap, aMap, true},
		{"string_num", "string", 0, false},
		{"num_string", 0, "string", false},
		{"array_slice_eq", []any{1, true}, [2]any{1, true}, true},
		{"array_slice_ne", []any{1, true}, [2]any{1, false}, false},
		{"array_slice_len_ne", []any{1, true}, [3]any{1, true}, false},
		{"slice_array_eq", [2]any{1, true}, []any{1, true}, true},
		{"slice_array_ne", [2]any{1, true}, []any{1, false}, false},
		{"slice_array_len_ne", [3]any{1, true}, []any{1, true}, false},
		{"complex", complex(22, 3), complex(22, 3), true},
		{"complex_ne", complex(22, 3), complex(22, 2), false},
		{"complex64", complex64(22), complex64(22), true},
		{"complex64_ne", complex64(22), complex64(12), false},
		{"complex128", complex128(22), complex128(22), true},
		{"complex128_ne", complex128(22), complex128(12), false},
		{"nil_funcs", nilFunc, nilFunc, true},
		{"nested_nil_funcs", []any{nilFunc, nilFunc}, []any{nilFunc, nilFunc}, true},
		{"nil_channels", nilChan, nilChan, true},
		{"nested_nil_channels", []any{nilChan, nilChan}, []any{nilChan, nilChan}, true},
		{"same_funcs", TestEqualTo, TestEqualTo, true},
		{"diff_funcs", TestEqualTo, TestCompOp, false},
		{"diff_chans", make(chan int), make(chan int), false},
		{"same_chans", channel, channel, true},
		//nolint:gosec // disable G103
		{"unsafe_pointers_eq", unsafe.Pointer(t), unsafe.Pointer(t), true},
		//nolint:gosec // disable G103
		{"unsafe_pointers_ne", unsafe.Pointer(t), unsafe.Pointer(pointer), false},
		{"nested_repeat_slices", []any{aSlice, aSlice}, []any{aSlice, aSlice}, true},
		{"nil_interfaces", nilFace, nilFace, true},
		{"nested_nil_interfaces", []any{nilFace, nilFace}, []any{nilFace, nilFace}, true},
		{"same_interfaces", face, face, true},
		{"same_nested_interfaces", []any{face, face}, []any{face, face}, true},
		{"dif_nested_interfaces_ne", []any{face, face2}, []any{face, face}, false},
		{"same_nested_interfaces_eq", []any{face, face1}, []any{face, face}, true},
	} {
		t.Run(tc.test, func(t *testing.T) {
			t.Parallel()
			a := assert.New(t)

			a.Equal(tc.exp, equalTo(tc.left, tc.right))
		})
	}

	t.Run("not_comparable", func(t *testing.T) {
		t.Parallel()
		a := assert.New(t)

		a.False(equalTo(42, "x"))
		a.False(equalTo(nil, 42))
	})
}

func TestLessThan(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		test  string
		left  any
		right any
		exp   int8
	}{
		{"int_zeros", 0, 0, ltFalse},
		{"int_zero_one", 0, 1, ltTrue},
		{"int_one_zero", 1, 0, ltFalse},
		{"int8_zeros", 0, 0, ltFalse},
		{"int8_zero_one", 0, 1, ltTrue},
		{"int8_one_zero", 1, 0, ltFalse},
		{"int16_zeros", 0, 0, ltFalse},
		{"int16_zero_one", 0, 1, ltTrue},
		{"int16_one_zero", 1, 0, ltFalse},
		{"int32_zeros", 0, 0, ltFalse},
		{"int32_zero_one", 0, 1, ltTrue},
		{"int32_one_zero", 1, 0, ltFalse},
		{"int64_zeros", 0, 0, ltFalse},
		{"int64_zero_one", 0, 1, ltTrue},
		{"int64_one_zero", 1, 0, ltFalse},
		{"uint_zeros", 0, 0, ltFalse},
		{"uint_zero_one", 0, 1, ltTrue},
		{"uint_one_zero", 1, 0, ltFalse},
		{"uint8_zeros", 0, 0, ltFalse},
		{"uint8_zero_one", 0, 1, ltTrue},
		{"uint8_one_zero", 1, 0, ltFalse},
		{"uint16_zeros", 0, 0, ltFalse},
		{"uint16_zero_one", 0, 1, ltTrue},
		{"uint16_one_zero", 1, 0, ltFalse},
		{"uint32_zeros", 0, 0, ltFalse},
		{"uint32_zero_one", 0, 1, ltTrue},
		{"uint32_one_zero", 1, 0, ltFalse},
		{"uint64_zeros", 0, 0, ltFalse},
		{"uint64_zero_one", 0, 1, ltTrue},
		{"uint64_one_zero", 1, 0, ltFalse},
		{"float32_zeros", 0, 0, ltFalse},
		{"float32_zero_one", 0, 1, ltTrue},
		{"float32_one_zero", 1, 0, ltFalse},
		{"float64_zeros", 0, 0, ltFalse},
		{"float64_zero_one", 0, 1, ltTrue},
		{"float64_one_zero", 1, 0, ltFalse},
		{"int_float_ltTrue", 12, 98.6, ltTrue},
		{"int_float_ltFalse", 99, 98.6, ltFalse},
		{"float_int_ltFalse", 98.6, 98, ltFalse},
		{"float_int_ltTrue", 98.6, 99, ltTrue},
		{"empty_string_sting", "", "x", ltTrue},
		{"empty_strings", "", "", ltFalse},
		{"string_a_b", "a", "b", ltTrue},
		{"string_c_b", "c", "b", ltFalse},
	} {
		t.Run(tc.test, func(t *testing.T) {
			t.Parallel()
			a := assert.New(t)

			a.Equal(tc.exp, lessThan(tc.left, tc.right))
		})
	}

	t.Run("not_comparable", func(t *testing.T) {
		t.Parallel()
		a := assert.New(t)

		a.Equal(ltInvalid, lessThan(42, "x"))
		a.Equal(ltInvalid, lessThan([]any{0}, []any{1}))
	})
}

func TestComparisonExpr(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		test    string
		left    CompVal
		right   CompVal
		root    any
		current any
		expect  []bool
		str     string
		noCmp   bool
	}{
		{
			test:   "literal_numbers_eq",
			left:   Literal(42),
			right:  Literal(42),
			expect: []bool{true, false, false, false, true, true},
			str:    "42 %v 42",
		},
		{
			test:   "literal_numbers_lt",
			left:   Literal(42),
			right:  Literal(43),
			expect: []bool{false, true, true, false, true, false},
			str:    "42 %v 43",
		},
		{
			test:   "literal_numbers_gt",
			left:   Literal(43),
			right:  Literal(42),
			expect: []bool{false, true, false, true, false, true},
			str:    "43 %v 42",
		},
		{
			test:   "literal_strings_eq",
			left:   Literal("x"),
			right:  Literal("x"),
			expect: []bool{true, false, false, false, true, true},
			str:    `"x" %v "x"`,
		},
		{
			test:   "literal_strings_lt",
			left:   Literal("x"),
			right:  Literal("y"),
			expect: []bool{false, true, true, false, true, false},
			str:    `"x" %v "y"`,
		},
		{
			test:   "literal_strings_gt",
			left:   Literal("y"),
			right:  Literal("x"),
			expect: []bool{false, true, false, true, false, true},
			str:    `"y" %v "x"`,
		},
		{
			test:   "query_numbers_eq",
			left:   SingularQuery(true, Name("x")),
			right:  SingularQuery(true, Name("y")),
			root:   map[string]any{"x": 42, "y": 42},
			expect: []bool{true, false, false, false, true, true},
			str:    `$["x"] %v $["y"]`,
		},
		{
			test:    "query_numbers_lt",
			left:    SingularQuery(false, Name("x")),
			right:   SingularQuery(false, Name("y")),
			current: map[string]any{"x": 42, "y": 43},
			expect:  []bool{false, true, true, false, true, false},
			str:     `@["x"] %v @["y"]`,
		},
		{
			test:   "query_string_gt",
			left:   SingularQuery(true, Name("y")),
			right:  SingularQuery(true, Name("x")),
			root:   map[string]any{"x": "x", "y": "y"},
			expect: []bool{false, true, false, true, false, true},
			str:    `$["y"] %v $["x"]`,
		},
		{
			test: "func_numbers_eq",
			left: &FuncExpr{
				args: []FuncExprArg{SingularQuery(true, Name("x"))},
				fn:   newValueFunc(1),
			},
			right: &FuncExpr{
				args: []FuncExprArg{SingularQuery(true, Name("y"))},
				fn:   newValueFunc(1),
			},
			root:   map[string]any{"x": "xx", "y": "yy"},
			expect: []bool{true, false, false, false, true, true},
			str:    `__val($["x"]) %v __val($["y"])`,
		},
		{
			test: "func_numbers_lt",
			left: &FuncExpr{
				args: []FuncExprArg{SingularQuery(true, Name("x"))},
				fn:   newValueFunc(1),
			},
			right: &FuncExpr{
				args: []FuncExprArg{SingularQuery(true, Name("y"))},
				fn:   newValueFunc(2),
			},
			root:   map[string]any{"x": "xx", "y": "yyy"},
			expect: []bool{false, true, true, false, true, false},
			str:    `__val($["x"]) %v __val($["y"])`,
		},
		{
			test: "func_strings_gt",
			left: &FuncExpr{
				args: []FuncExprArg{Query(false, Child(Name("y")))},
				fn:   newValueFunc(42),
			},
			right: &FuncExpr{
				args: []FuncExprArg{Query(false, Child(Name("x")))},
				fn:   newValueFunc(41),
			},
			current: map[string]any{"x": "x", "y": "y"},
			expect:  []bool{false, true, false, true, false, true},
			str:     `__val(@["y"]) %v __val(@["x"])`,
		},
		{
			test:   "nulls",
			left:   Literal(nil),
			right:  Literal(nil),
			expect: []bool{true, false, false, false, true, true},
			str:    "null %v null",
		},
		{
			test:   "empty_lists",
			left:   &FuncExpr{args: []FuncExprArg{}, fn: newNodesFunc()},
			right:  &FuncExpr{args: []FuncExprArg{}, fn: newNodesFunc()},
			expect: []bool{true, false, false, false, true, true},
			str:    "__mk_nodes() %v __mk_nodes()",
		},
		{
			test:   "diff_len_lists_incomparable",
			left:   &FuncExpr{args: []FuncExprArg{}, fn: newNodesFunc()},
			right:  &FuncExpr{args: []FuncExprArg{Literal(42)}, fn: newNodesFunc()},
			expect: []bool{false, true, false, false, false, false},
			str:    "__mk_nodes() %v __mk_nodes(42)",
		},
		{
			test:   "diff_len_lists_incomparable_rev",
			left:   &FuncExpr{args: []FuncExprArg{Literal(42)}, fn: newNodesFunc()},
			right:  &FuncExpr{args: []FuncExprArg{}, fn: newNodesFunc()},
			expect: []bool{false, true, false, false, false, false},
			str:    "__mk_nodes(42) %v __mk_nodes()",
		},
		{
			test:   "single_item_lists",
			left:   &FuncExpr{args: []FuncExprArg{Literal(42)}, fn: newNodesFunc()},
			right:  &FuncExpr{args: []FuncExprArg{Literal(42)}, fn: newNodesFunc()},
			expect: []bool{true, false, false, false, true, true},
			str:    "__mk_nodes(42) %v __mk_nodes(42)",
		},
		{
			test:   "single_item_lists",
			left:   &FuncExpr{args: []FuncExprArg{Literal(42)}, fn: newNodesFunc()},
			right:  &FuncExpr{args: []FuncExprArg{Literal(41)}, fn: newNodesFunc()},
			expect: []bool{false, true, false, true, false, true},
			str:    "__mk_nodes(42) %v __mk_nodes(41)",
		},
		{
			test:   "multi_item_node_lists_incomparable",
			left:   &FuncExpr{args: []FuncExprArg{Literal(42), Literal(42)}, fn: newNodesFunc()},
			right:  &FuncExpr{args: []FuncExprArg{Literal(42), Literal(42)}, fn: newNodesFunc()},
			expect: []bool{false, false, false, false, false, false},
			str:    "__mk_nodes(42, 42) %v __mk_nodes(42, 42)",
			noCmp:  true,
		},
		{
			test:   "second_item_node_lists_incomparable",
			left:   &FuncExpr{args: []FuncExprArg{Literal(42)}, fn: newNodesFunc()},
			right:  &FuncExpr{args: []FuncExprArg{Literal(42), Literal(42)}, fn: newNodesFunc()},
			expect: []bool{false, false, false, false, false, false},
			str:    "__mk_nodes(42) %v __mk_nodes(42, 42)",
			noCmp:  true,
		},
		{
			test:   "true_cmp_true",
			left:   Literal(true),
			right:  Literal(true),
			expect: []bool{true, false, false, false, true, true},
			str:    `true %v true`,
		},
		{
			test:   "false_cmp_false",
			left:   Literal(false),
			right:  Literal(false),
			expect: []bool{true, false, false, false, true, true},
			str:    `false %v false`,
		},
		{
			test:   "true_cmp_false",
			left:   Literal(true),
			right:  Literal(false),
			expect: []bool{false, true, false, false, false, false},
			str:    `true %v false`,
		},
		{
			test:   "single_node_list_true",
			left:   &FuncExpr{args: []FuncExprArg{Literal(true)}, fn: newNodesFunc()},
			right:  &FuncExpr{args: []FuncExprArg{Literal(true)}, fn: newNodesFunc()},
			expect: []bool{true, false, false, false, true, true},
			str:    `__mk_nodes(true) %v __mk_nodes(true)`,
		},
		{
			test:   "nothings",
			left:   SingularQuery(true, Name("x")),
			right:  SingularQuery(true, Name("y")),
			root:   map[string]any{},
			expect: []bool{true, false, false, false, true, true},
			str:    `$["x"] %v $["y"]`,
		},
		{
			test:   "nothing_null",
			left:   SingularQuery(true, Name("x")),
			right:  SingularQuery(true, Name("y")),
			root:   map[string]any{"y": nil},
			expect: []bool{false, true, false, false, false, false},
			str:    `$["x"] %v $["y"]`,
		},
		{
			test:   "logical_true",
			left:   &FuncExpr{fn: newBoolFunc(true)},
			right:  &FuncExpr{fn: newBoolFunc(true)},
			expect: []bool{true, false, false, false, true, true},
			str:    `__bool() %v __bool()`,
		},
		{
			test:   "logical_true_false",
			left:   &FuncExpr{fn: newBoolFunc(true)},
			right:  &FuncExpr{fn: newBoolFunc(false)},
			expect: []bool{false, true, false, false, false, false},
			str:    `__bool() %v __bool()`,
		},
	} {
		t.Run(tc.test, func(t *testing.T) {
			t.Parallel()
			for i, op := range []struct {
				text string
				op   CompOp
			}{
				{"eq", EqualTo},
				{"ne", NotEqualTo},
				{"lt", LessThan},
				{"gt", GreaterThan},
				{"le", LessThanEqualTo},
				{"ge", GreaterThanEqualTo},
			} {
				t.Run(op.text, func(t *testing.T) {
					t.Parallel()
					a := assert.New(t)

					cmp := Comparison(tc.left, op.op, tc.right)
					a.Equal(tc.expect[i], cmp.testFilter(tc.current, tc.root))
					a.Equal(fmt.Sprintf(tc.str, op.op), bufString(cmp))
					a.Equal(cmp.left, cmp.Left())
					a.Equal(cmp.op, cmp.Op())
					a.Equal(cmp.right, cmp.Right())
				})
			}
		})

		if tc.noCmp {
			continue
		}
		t.Run("unknown_op", func(t *testing.T) {
			t.Parallel()
			a := assert.New(t)

			cmp := Comparison(tc.left, CompOp(16), tc.right)
			a.Equal(fmt.Sprintf(tc.str, cmp.op), bufString(cmp))
			a.PanicsWithValue("Unknown operator CompOp(16)", func() {
				cmp.testFilter(tc.current, tc.root)
			})
		})
	}
}

func TestFloat(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		test string
		val  any
		exp  float64
		ok   bool
	}{
		{"int", int(42), 42.0, true},
		{"int8", int8(42), 42.0, true},
		{"int16", int16(42), 42.0, true},
		{"int32", int32(42), 42.0, true},
		{"int364", int64(42), 42.0, true},
		{"neg_int", -42, -42.0, true},
		{"neg_int8", int8(-42), -42.0, true},
		{"neg_int16", int16(-42), -42.0, true},
		{"neg_int32", int32(-42), -42.0, true},
		{"neg_int364", int64(-42), -42.0, true},
		{"uint", uint(42), 42.0, true},
		{"uint8", uint8(42), 42.0, true},
		{"uint16", uint16(42), 42.0, true},
		{"uint32", uint32(42), 42.0, true},
		{"uint64", uint64(42), 42.0, true},
		{"float32", float32(98.6), float64(float32(98.6)), true},
		{"float64", float64(98.6), 98.6, true},
		{"json_number_int", json.Number("42"), 42, true},
		{"json_number_float", json.Number("98.6"), 98.6, true},
		// Invalid values.
		{"invalid_json_number", json.Number(""), 0, false},
		{"string", "42", 0, false},
		{"map", map[string]any{"x": 42}, 0, false},
		{"slice", []int{42}, 0, false},
		{"bool", true, 0, false},
	} {
		t.Run(tc.test, func(t *testing.T) {
			t.Parallel()
			a := assert.New(t)

			got, ok := toFloat(tc.val)
			//nolint:testifylint // Disable float-compare: equivalence assured
			a.Equal(tc.exp, got)
			a.Equal(tc.ok, ok)
		})
	}
}

func TestPointerFor(t *testing.T) {
	t.Parallel()
	v := reflect.ValueOf([]any{1, 1})
	aSlice := []any{1, true}
	aMap := map[string]any{"x": true, "y": 1}
	ptr := &TestInterfaceImpl{}
	v2 := reflect.ValueOf([]any{ptr, ptr})

	for _, tc := range []struct {
		test   string
		first  reflect.Value
		second reflect.Value
		kind   reflect.Kind
		equal  bool
	}{
		{"same_internal_interface_pointer", v.Index(0), v.Index(0), reflect.Interface, true},
		{"diff_internal_interface_pointer", v.Index(0), v.Index(1), reflect.Interface, true},
		{
			"same_internal_interface_pointer_2",
			v.Index(0),
			reflect.ValueOf(aMap).MapIndex(reflect.ValueOf("x")),
			reflect.Interface,
			false,
		},
		{"same_interface_ptr", v2.Index(0), v2.Index(0), reflect.Interface, true},
		{"same_slice", reflect.ValueOf(aSlice), reflect.ValueOf(aSlice), reflect.Slice, true},
		{"diff_slice", reflect.ValueOf(aSlice), reflect.ValueOf(slices.Clone(aSlice)), reflect.Slice, false},
		{"same_map", reflect.ValueOf(aMap), reflect.ValueOf(aMap), reflect.Map, true},
		{"diff_map", reflect.ValueOf(aMap), reflect.ValueOf(maps.Clone(aMap)), reflect.Map, false},
		{"same_pointer", reflect.ValueOf(ptr), reflect.ValueOf(ptr), reflect.Pointer, true},
		{"diff_pointer", reflect.ValueOf(ptr), reflect.ValueOf(&TestInterfaceImpl{}), reflect.Pointer, false},
	} {
		t.Run(tc.test, func(t *testing.T) {
			t.Parallel()
			a := assert.New(t)

			a.Equal(tc.kind, tc.first.Kind())
			a.Equal(tc.kind, tc.second.Kind())
			if tc.equal {
				a.Equal(pointerFor(tc.first), pointerFor(tc.second))
			} else {
				a.NotEqual(pointerFor(tc.first), pointerFor(tc.second))
			}
		})
	}
}

func TestToComparable(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		test string
		val  PathValue
		exp  any
		ok   bool
	}{
		{"nil", nil, nothing{}, true},
		{"int_value", Value(42), 42, true},
		{"bool_value", Value(true), true, true},
		{"slice_value", Value([]any{1, 3}), []any{1, 3}, true},
		{"map_value", Value(map[string]any{"x": 3}), map[string]any{"x": 3}, true},
		{"null_value", Value(nil), nil, true},
		{"logical_true", LogicalTrue, true, true},
		{"logical_false", LogicalFalse, false, true},
		{"empty_nodes", Nodes(), nothing{}, true},
		{"single_nodes", Nodes(42), 42, true},
		{"multi_nodes", Nodes(42, 42), nil, false},
	} {
		t.Run(tc.test, func(t *testing.T) {
			t.Parallel()
			a := assert.New(t)

			val, ok := toComparable(tc.val)
			a.Equal(tc.exp, val)
			a.Equal(tc.ok, ok)
		})
	}

	t.Run("unknown_path_value", func(t *testing.T) {
		t.Parallel()
		require.PanicsWithValue(t, "Unknown PathValue spec.newValueType", func() {
			toComparable(newValueType{})
		})
	})
}
