package jsonpath

import (
	"encoding"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/theory/jsonpath/registry"
	"github.com/theory/jsonpath/spec"
)

func book(idx int) spec.NormalizedPath {
	return spec.Normalized(spec.Name("store"), spec.Name("book"), spec.Index(idx))
}

func TestParseSpecExamples(t *testing.T) {
	t.Parallel()
	val := specExampleJSON(t)
	store, _ := val["store"].(map[string]any)
	books, _ := store["book"].([]any)

	for _, tc := range []struct {
		test string
		path string
		exp  NodeList
		loc  LocatedNodeList
		size int
		rand bool
	}{
		{
			test: "example_1",
			path: `$.store.book[*].author`,
			exp:  NodeList{"Nigel Rees", "Evelyn Waugh", "Herman Melville", "J. R. R. Tolkien"},
			loc: LocatedNodeList{
				{Path: append(book(0), spec.Name("author")), Node: "Nigel Rees"},
				{Path: append(book(1), spec.Name("author")), Node: "Evelyn Waugh"},
				{Path: append(book(2), spec.Name("author")), Node: "Herman Melville"},
				{Path: append(book(3), spec.Name("author")), Node: "J. R. R. Tolkien"},
			},
		},
		{
			test: "example_2",
			path: `$..author`,
			exp:  NodeList{"Nigel Rees", "Evelyn Waugh", "Herman Melville", "J. R. R. Tolkien"},
			loc: LocatedNodeList{
				{Path: append(book(0), spec.Name("author")), Node: "Nigel Rees"},
				{Path: append(book(1), spec.Name("author")), Node: "Evelyn Waugh"},
				{Path: append(book(2), spec.Name("author")), Node: "Herman Melville"},
				{Path: append(book(3), spec.Name("author")), Node: "J. R. R. Tolkien"},
			},
		},
		{
			test: "example_3",
			path: `$.store.*`,
			exp:  NodeList{store["book"], store["bicycle"]},
			loc: LocatedNodeList{
				{Path: norm("store", "book"), Node: store["book"]},
				{Path: norm("store", "bicycle"), Node: store["bicycle"]},
			},
			rand: true,
		},
		{
			test: "example_4",
			path: `$.store..price`,
			exp:  NodeList{399., 8.95, 12.99, 8.99, 22.99},
			loc: LocatedNodeList{
				{Path: norm("store", "bicycle", "price"), Node: 399.},
				{Path: append(book(0), spec.Name("price")), Node: 8.95},
				{Path: append(book(1), spec.Name("price")), Node: 12.99},
				{Path: append(book(2), spec.Name("price")), Node: 8.99},
				{Path: append(book(3), spec.Name("price")), Node: 22.99},
			},
			rand: true,
		},
		{
			test: "example_5",
			path: `$..book[2]`,
			exp:  NodeList{books[2]},
			loc:  []*spec.LocatedNode{{Path: book(2), Node: books[2]}},
		},
		{
			test: "example_6",
			path: `$..book[-1]`,
			exp:  NodeList{books[3]},
			loc:  []*spec.LocatedNode{{Path: book(3), Node: books[3]}},
		},
		{
			test: "example_7",
			path: `$..book[0,1]`,
			exp:  NodeList{books[0], books[1]},
			loc: LocatedNodeList{
				{Path: book(0), Node: books[0]},
				{Path: book(1), Node: books[1]},
			},
		},
		{
			test: "example_8",
			path: `$..book[?(@.isbn)]`,
			exp:  NodeList{books[2], books[3]},
			loc: LocatedNodeList{
				{Path: book(2), Node: books[2]},
				{Path: book(3), Node: books[3]},
			},
		},
		{
			test: "example_9",
			path: `$..book[?(@.price<10)]`,
			exp:  NodeList{books[0], books[2]},
			loc: LocatedNodeList{
				{Path: book(0), Node: books[0]},
				{Path: book(2), Node: books[2]},
			},
		},
		{
			test: "example_10",
			path: `$..*`,
			size: 27,
			rand: true,
		},
	} {
		t.Run(tc.test, func(t *testing.T) {
			t.Parallel()
			a := assert.New(t)
			r := require.New(t)

			// Test parsing.
			p := MustParse(tc.path)
			a.Equal(p.q, p.Query())
			a.Equal(p.q.String(), p.String())

			// Test text encoding.
			a.Implements((*encoding.TextMarshaler)(nil), p)
			a.Implements((*encoding.TextUnmarshaler)(nil), p)
			text, err := p.MarshalText()
			r.NoError(err)
			a.Equal(p.q.String(), string(text))
			p.q = nil
			r.NoError(p.UnmarshalText(text))
			a.Equal(p.q, p.Query())
			a.Equal(p.q.String(), p.String())

			// Test binary encoding.
			a.Implements((*encoding.BinaryMarshaler)(nil), p)
			a.Implements((*encoding.BinaryUnmarshaler)(nil), p)
			data, err := p.MarshalBinary()
			r.NoError(err)
			a.Equal(p.q.String(), string(data))
			p.q = nil
			r.NoError(p.UnmarshalBinary(text))
			a.Equal(p.q, p.Query())
			a.Equal(p.q.String(), p.String())

			// Test execution.
			res := p.Select(val)
			loc := p.SelectLocated(val)

			if tc.exp != nil {
				if tc.rand {
					a.ElementsMatch(tc.exp, res)
					a.ElementsMatch(tc.loc, loc)
				} else {
					a.Equal(tc.exp, res)
					a.Equal(tc.loc, loc)
				}
			} else {
				a.Len(res, tc.size)
				a.Len(loc, tc.size)
			}
		})
	}
}

func specExampleJSON(t *testing.T) map[string]any {
	t.Helper()
	src := []byte(`{
	  "store": {
	    "book": [
	      {
	        "category": "reference",
	        "author": "Nigel Rees",
	        "title": "Sayings of the Century",
	        "price": 8.95
	      },
	      {
	        "category": "fiction",
	        "author": "Evelyn Waugh",
	        "title": "Sword of Honour",
	        "price": 12.99
	      },
	      {
	        "category": "fiction",
	        "author": "Herman Melville",
	        "title": "Moby Dick",
	        "isbn": "0-553-21311-3",
	        "price": 8.99
	      },
	      {
	        "category": "fiction",
	        "author": "J. R. R. Tolkien",
	        "title": "The Lord of the Rings",
	        "isbn": "0-395-19395-8",
	        "price": 22.99
	      }
	    ],
	    "bicycle": {
	      "color": "red",
	      "price": 399
	    }
	  }
	}`)

	var value map[string]any
	if err := json.Unmarshal(src, &value); err != nil {
		t.Fatal(err)
	}

	return value
}

func TestParseCompliance(t *testing.T) {
	t.Parallel()
	p := NewParser()

	//nolint:tagliatelle
	type testCase struct {
		Test            string     `json:"name"`
		Selector        string     `json:"selector"`
		Document        any        `json:"document"`
		Result          NodeList   `json:"result"`
		Results         []NodeList `json:"results"`
		ResultPaths     []string   `json:"result_paths"`
		ResultsPaths    [][]string `json:"results_paths"`
		InvalidSelector bool       `json:"invalid_selector"`
	}

	rawJSON, err := os.ReadFile(
		filepath.Join("jsonpath-compliance-test-suite", "cts.json"),
	)
	require.NoError(t, err)
	var ts struct {
		Tests []testCase `json:"tests"`
	}
	if err := json.Unmarshal(rawJSON, &ts); err != nil {
		t.Fatal(err)
	}

	skipped := 0
	for i, tc := range ts.Tests {
		if (i == 599 || i == 600) && strings.HasPrefix(tc.Test, "whitespace, filter, space inside a singular") {
			// XXX: Skip for now:
			// whitespace, filter, space inside a singular name segment is invalid
			// whitespace, filter, space inside a singular index segment is invalid
			skipped++
			continue
		}
		t.Run(fmt.Sprintf("test_%04d", i), func(t *testing.T) {
			t.Parallel()
			a := assert.New(t)
			r := require.New(t)

			description := fmt.Sprintf("%v: `%v`", tc.Test, tc.Selector)
			p, err := p.Parse(tc.Selector)
			if tc.InvalidSelector {
				r.Error(err, description)
				r.ErrorIs(err, ErrPathParse)
				a.Nil(p, description)
				return
			}

			r.NoError(err, description)
			a.NotNil(p, description)

			res := p.Select(tc.Document)
			switch {
			case tc.Result != nil:
				a.Equal(tc.Result, res, description)
			case tc.Results != nil:
				a.Contains(tc.Results, res, description)
			}

			// Assemble and test located nodes.
			nodes := NodeList{}
			paths := []string{}
			for l := range p.SelectLocated(tc.Document).All() {
				nodes = append(nodes, l.Node)
				paths = append(paths, l.Path.String())
			}

			switch {
			case tc.ResultPaths != nil:
				a.Equal(tc.ResultPaths, paths, description)
				a.Equal(tc.Result, nodes, description)
			case tc.ResultsPaths != nil:
				a.Contains(tc.Results, nodes, description)
				a.Contains(tc.ResultsPaths, paths, description)
			}
		})
	}
	if skipped != 2 {
		assert.Fail(t, "Did not skip blank space tests, did you update the test suite? "+
			"Ishttps://github.com/jsonpath-standard/jsonpath-compliance-test-suite/issues/130 fixed?")
	}
}

func TestParser(t *testing.T) {
	t.Parallel()
	reg := registry.New()

	for _, tc := range []struct {
		test string
		path string
		reg  *registry.Registry
		exp  *Path
		err  string
	}{
		{
			test: "root",
			path: "$",
			exp:  MustParse("$"),
		},
		{
			test: "root_reg",
			path: "$",
			reg:  reg,
			exp:  MustParse("$"),
		},
		{
			test: "parse_error",
			path: "lol",
			err:  "jsonpath: unexpected identifier at position 1",
		},
	} {
		t.Run(tc.test, func(t *testing.T) {
			t.Parallel()
			a := assert.New(t)
			r := require.New(t)

			// Construct a parser.
			var parser *Parser
			if tc.reg == nil {
				parser = NewParser()
			} else {
				parser = NewParser(WithRegistry(tc.reg))
				a.Equal(tc.reg, parser.reg)
			}

			// Test Parse and MustParse methods.
			p, err := parser.Parse(tc.path)
			if tc.err == "" {
				r.NoError(err)
				a.Equal(tc.exp, p)
				a.Equal(tc.exp, parser.MustParse(tc.path))
			} else {
				r.EqualError(err, tc.err)
				r.ErrorIs(err, ErrPathParse)
				a.PanicsWithError(tc.err, func() { parser.MustParse(tc.path) })
			}

			if tc.reg == nil {
				// Test Parse and MustParse functions.
				if tc.err == "" {
					r.NoError(err)
					a.Equal(tc.exp, p)
					a.Equal(tc.exp, parser.MustParse(tc.path))
				} else {
					r.EqualError(err, tc.err)
					r.ErrorIs(err, ErrPathParse)
					a.PanicsWithError(tc.err, func() { parser.MustParse(tc.path) })
				}
			}

			// Test text and binary decoding.
			if tc.err == "" {
				p = &Path{}
				r.NoError(p.UnmarshalText([]byte(tc.path)))
				a.Equal(tc.exp, p)
				p = &Path{}
				r.NoError(p.UnmarshalBinary([]byte(tc.path)))
				a.Equal(tc.exp, p)
			} else {
				p = &Path{}
				r.EqualError(p.UnmarshalText([]byte(tc.path)), tc.err)
				r.EqualError(p.UnmarshalBinary([]byte(tc.path)), tc.err)
			}
		})
	}
}

func norm(sel ...any) spec.NormalizedPath {
	path := make(spec.NormalizedPath, len(sel))
	for i, s := range sel {
		switch s := s.(type) {
		case string:
			path[i] = spec.Name(s)
		case int:
			path[i] = spec.Index(s)
		default:
			panic(fmt.Sprintf("Invalid normalized path selector %T", s))
		}
	}
	return path
}

func TestNodeList(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		test string
		list NodeList
	}{
		{
			test: "empty",
			list: NodeList{},
		},
		{
			test: "one_node",
			list: NodeList{true},
		},
		{
			test: "two_nodes",
			list: NodeList{true, "hi"},
		},
		{
			test: "dupe_nodes",
			list: NodeList{"hi", "hi"},
		},
		{
			test: "many_nodes",
			list: NodeList{"hi", true, nil, "hi", 42, 98.6, []any{99}, map[string]any{"hi": "go"}},
		},
	} {
		t.Run(tc.test, func(t *testing.T) {
			t.Parallel()
			a := assert.New(t)

			// Test iterators.
			if len(tc.list) == 0 {
				a.Nil(slices.Collect(tc.list.All()))
			} else {
				a.Equal([]any(tc.list), slices.Collect(tc.list.All()))
			}
		})
	}
}

func TestLocatedNodeList(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		test  string
		list  LocatedNodeList
		nodes []any
		paths []spec.NormalizedPath
		uniq  LocatedNodeList
		sort  LocatedNodeList
	}{
		{
			test: "empty",
			list: LocatedNodeList{},
			uniq: LocatedNodeList{},
			sort: LocatedNodeList{},
		},
		{
			test:  "one_node",
			list:  LocatedNodeList{{Path: norm("foo"), Node: 42}},
			nodes: []any{42},
			paths: []spec.NormalizedPath{norm("foo")},
			uniq:  LocatedNodeList{{Path: norm("foo"), Node: 42}},
			sort:  LocatedNodeList{{Path: norm("foo"), Node: 42}},
		},
		{
			test: "two_names",
			list: LocatedNodeList{
				{Path: norm("foo", "bar"), Node: true},
			},
			nodes: []any{true},
			paths: []spec.NormalizedPath{norm("foo", "bar")},
			uniq: LocatedNodeList{
				{Path: norm("foo", "bar"), Node: true},
			},
			sort: LocatedNodeList{
				{Path: norm("foo", "bar"), Node: true},
			},
		},
		{
			test: "two_nodes",
			list: LocatedNodeList{
				{Path: norm("foo"), Node: 42},
				{Path: norm("bar"), Node: true},
			},
			nodes: []any{42, true},
			paths: []spec.NormalizedPath{norm("foo"), norm("bar")},
			uniq: LocatedNodeList{
				{Path: norm("foo"), Node: 42},
				{Path: norm("bar"), Node: true},
			},
			// Sort strings.
			sort: LocatedNodeList{
				{Path: norm("bar"), Node: true},
				{Path: norm("foo"), Node: 42},
			},
		},
		{
			test: "three_nodes",
			list: LocatedNodeList{
				{Path: norm("foo"), Node: 42},
				{Path: norm("bar"), Node: true},
				{Path: norm(42), Node: "hi"},
			},
			nodes: []any{42, true, "hi"},
			paths: []spec.NormalizedPath{norm("foo"), norm("bar"), norm(42)},
			uniq: LocatedNodeList{
				{Path: norm("foo"), Node: 42},
				{Path: norm("bar"), Node: true},
				{Path: norm(42), Node: "hi"},
			},
			// Indexes before strings.
			sort: LocatedNodeList{
				{Path: norm(42), Node: "hi"},
				{Path: norm("bar"), Node: true},
				{Path: norm("foo"), Node: 42},
			},
		},
		{
			test: "two_nodes_diff_lengths",
			list: LocatedNodeList{
				{Path: norm("foo"), Node: 42},
				{Path: norm("bar", "baz"), Node: true},
			},
			nodes: []any{42, true},
			paths: []spec.NormalizedPath{norm("foo"), norm("bar", "baz")},
			uniq: LocatedNodeList{
				{Path: norm("foo"), Node: 42},
				{Path: norm("bar", "baz"), Node: true},
			},
			// Sort strings.
			sort: LocatedNodeList{
				{Path: norm("bar", "baz"), Node: true},
				{Path: norm("foo"), Node: 42},
			},
		},
		{
			test: "two_nodes_diff_lengths_reverse",
			list: LocatedNodeList{
				{Path: norm("foo", "baz"), Node: 42},
				{Path: norm("bar"), Node: true},
			},
			nodes: []any{42, true},
			paths: []spec.NormalizedPath{norm("foo", "baz"), norm("bar")},
			uniq: LocatedNodeList{
				{Path: norm("foo", "baz"), Node: 42},
				{Path: norm("bar"), Node: true},
			},
			// Sort strings.
			sort: LocatedNodeList{
				{Path: norm("bar"), Node: true},
				{Path: norm("foo", "baz"), Node: 42},
			},
		},
		{
			test: "dupe_nodes",
			list: LocatedNodeList{
				{Path: norm("foo"), Node: 42},
				{Path: norm("bar"), Node: true},
				{Path: norm("foo"), Node: 42},
			},
			nodes: []any{42, true, 42},
			paths: []spec.NormalizedPath{norm("foo"), norm("bar"), norm("foo")},
			uniq: LocatedNodeList{
				{Path: norm("foo"), Node: 42},
				{Path: norm("bar"), Node: true},
			},
			sort: LocatedNodeList{
				{Path: norm("bar"), Node: true},
				{Path: norm("foo"), Node: 42},
				{Path: norm("foo"), Node: 42},
			},
		},
	} {
		t.Run(tc.test, func(t *testing.T) {
			t.Parallel()
			a := assert.New(t)

			// Test iterators.
			if len(tc.list) == 0 {
				a.Nil(slices.Collect(tc.list.All()))
			} else {
				a.Equal([]*spec.LocatedNode(tc.list), slices.Collect(tc.list.All()))
			}
			a.Equal(tc.nodes, slices.Collect(tc.list.Nodes()))
			a.Equal(tc.paths, slices.Collect(tc.list.Paths()))

			// Test Clone.
			list := tc.list.Clone()
			a.Equal(tc.list, list)

			// Test Deduplicate
			uniq := list.Deduplicate()
			a.Equal(tc.uniq, uniq)
			// Additional capacity in list should be zero
			for i := len(uniq); i < len(list); i++ {
				a.Zero(list[i])
			}

			// Test Sort
			list = tc.list.Clone()
			list.Sort()
			a.Equal(tc.sort, list)
		})
	}
}

func TestNodeListIterators(t *testing.T) {
	t.Parallel()
	a := assert.New(t)

	list := NodeList{true, 42, "hi"}

	// Fetch a single node.
	for node := range list.All() {
		a.Equal(true, node)
		break
	}

	// Should be able to fetch them all after break.
	a.Equal([]any{true, 42, "hi"}, slices.Collect(list.All()))
}

func TestLocatedNodeListIterators(t *testing.T) {
	t.Parallel()
	a := assert.New(t)

	list := LocatedNodeList{
		{Path: norm("bar"), Node: true},
		{Path: norm("foo", "baz"), Node: 42},
		{Path: norm(1, 2), Node: "hi"},
	}

	// Fetch a single node.
	for node := range list.All() {
		a.Equal(true, node.Node)
		break
	}

	// Should be able to fetch them all after break.
	a.Equal([]*spec.LocatedNode(list), slices.Collect(list.All()))

	// Fetch a single node.
	for node := range list.Nodes() {
		a.Equal(true, node)
		break
	}

	// Should be able to fetch them all after break.
	a.Equal([]any{true, 42, "hi"}, slices.Collect(list.Nodes()))

	// Fetch a single path.
	for path := range list.Paths() {
		a.Equal(path, norm("bar"))
		break
	}

	// Should be able to fetch them all after break.
	a.Equal(
		[]spec.NormalizedPath{norm("bar"), norm("foo", "baz"), norm(1, 2)},
		slices.Collect(list.Paths()),
	)
}

func TestFilterWithMissingValues(t *testing.T) {
	t.Parallel()
	data := []any{
		map[string]any{"a": "yes"},
		map[string]any{"b": 1, "c": nil},
	}

	for _, tc := range []struct {
		test  string
		query string
		from  any
		exp   string
	}{
		{
			test:  "search",
			query: `$[?search(@.a, 'y')]`,
			from:  data,
			exp:   `[{"a":"yes"}]`,
		},
		{
			test:  "search_null",
			query: `$[?search(@.c, 'xxx')]`,
			from:  data,
			exp:   `[]`,
		},
		{
			test:  "match",
			query: `$[?match(@.a, 'yes')]`,
			from:  data,
			exp:   `[{"a":"yes"}]`,
		},
		{
			test:  "match_null",
			query: `$[?match(@.c, 'xxx')]`,
			from:  data,
			exp:   `[]`,
		},
		{
			test:  "search_in_logical_or",
			query: `$[?search(@.a, 'y') || @.b == 1]`,
			from:  data,
			exp:   `[{"a":"yes"},{"b":1,"c":null}]`,
		},
		{
			test:  "missing_second_match_arg",
			query: `$[?match('b', @.a)]`,
			from:  true,
			exp:   `[]`,
		},
		{
			test:  "missing_second_search_arg",
			query: `$[?search('b', @.a)]`,
			from:  true,
			exp:   `[]`,
		},
		{
			test:  "missing_regex_member",
			query: `$[?search(@.x, @.a)]`,
			from:  true,
			exp:   `[]`,
		},
		{
			test:  "missing_values_eq",
			query: `$[?@.a == @.b]`,
			from:  []any{map[string]any{}},
			exp:   `[{}]`,
		},
		{
			test:  "missing_values_le",
			query: `$[?@.a <= @.b]`,
			from:  []any{map[string]any{}},
			exp:   `[{}]`,
		},
	} {
		t.Run(tc.test, func(t *testing.T) {
			t.Parallel()
			a := assert.New(t)
			r := require.New(t)

			path, err := Parse(tc.query)
			r.NoError(err)
			var got []byte
			got, err = json.Marshal(path.Select(tc.from))
			r.NoError(err)
			a.JSONEq(tc.exp, string(got))
		})
	}
}

func TestNestedNumbers(t *testing.T) {
	t.Parallel()

	// Issue #32.
	dec := json.NewDecoder(strings.NewReader(`[{"id":"u1","a":{"n":1},"b":{"n":1.0}}]`))
	dec.UseNumber()
	var v any
	require.NoError(t, dec.Decode(&v))
	assert.Equal(t, NodeList{"u1"}, MustParse(`$[?@.a == @.b].id`).Select(v))
}

func TestSpecComparisonTable(t *testing.T) {
	t.Parallel()
	data := map[string]any{
		"obj": map[string]any{"x": "y"},
		"arr": []any{2, 3},
	}

	for _, tc := range []struct {
		cmp  string
		exp  bool
		test string
	}{
		// https://www.rfc-editor.org/rfc/rfc9535.html#tbl-comparison
		{`$.absent1 == $.absent2`, true, "1_empty_node_lists"},
		{`$.absent1 <= $.absent2`, true, "2_eq_implies_le"},
		{`$.absent1 <= 'g'`, false, "3_empty_node_list"},
		{`$.absent1 != $.absent2`, false, "4_empty_node_lists"},
		{`$.absent != 'g'`, true, "5_empty_node_lists"},
		{`1 <= 2`, true, "6_numeric_comparison"},
		{`1 > 2`, false, "7_numeric_comparison"},
		{`13 == '13'`, false, "8_type_mismatch"},
		{`'a' <= 'b'`, true, "9_string_comparison"},
		{`'a' > 'b'`, false, "10_string_comparison"},
		{`$.obj == $.arr`, false, "11_type_mismatch"},
		{`$.obj != $.arr`, true, "12_type_mismatch"},
		{`$.obj == $.obj`, true, "13_object_comparison"},
		{`$.obj != $.obj`, false, "14_object_comparison"},
		{`$.arr == $.arr`, true, "15_array_comparison"},
		{`$.arr != $.arr`, false, "16_array_comparison"},
		{`$.obj == 17`, false, "17_type_mismatch"},
		{`$.obj != 17`, true, "18_type_mismatch"},
		{`$.obj <= $.arr`, false, "19_objects_and_arrays_do_not_offer_lt_comparison"},
		{`$.obj < $.arr`, false, "20_objects_and_arrays_do_not_offer_lt_comparison"},
		{`$.obj <= $.obj`, true, "21_le_implies_eq"},
		{`$.arr <= $.arr`, true, "22_le_implies_eq"},
		{`1 <= $.arr`, false, "23_arrays_do_not_offer_lt_comparison"},
		{`1 >= $.arr`, false, "24_arrays_do_not_offer_lt_comparison"},
		{`1 > $.arr`, false, "25_arrays_do_not_offer_lt_comparison"},
		{`1 < $.arr`, false, "26_arrays_do_not_offer_lt_comparison"},
		{`true <= true`, true, "27_le_implies_eq"},
		{`true > true`, false, "28_booleans_do_not_offer_lt_comparison"},
	} {
		t.Run(tc.test, func(t *testing.T) {
			t.Parallel()
			a := assert.New(t)

			path := MustParse(fmt.Sprintf("$[?%s]", tc.cmp))
			a.Equal(tc.exp, len(slices.Collect(path.Select(data).All())) > 0)
		})
	}
}

func TestSpecFilter(t *testing.T) {
	t.Parallel()
	aVal := []any{
		3, 5, 1, 2, 4, 6,
		map[string]any{"b": "j"},
		map[string]any{"b": "k"},
		map[string]any{"b": map[string]any{}},
		map[string]any{"b": "kilo"},
	}
	data := map[string]any{
		"a": aVal,
		"o": map[string]any{"p": 1, "q": 2, "r": 3, "s": 5, "t": map[string]any{"u": 6}},
		"e": "f",
	}

	for _, tc := range []struct {
		query     string
		exp       []any
		paths     []spec.NormalizedPath
		test      string
		unordered bool
	}{
		// https://www.rfc-editor.org/rfc/rfc9535.html#tbl-filter
		{
			query: `$.a[?@.b == 'kilo']`,
			exp:   []any{map[string]any{"b": "kilo"}},
			paths: []spec.NormalizedPath{norm("a", 9)},
			test:  "1_member_value_comparison",
		},
		{
			query: `$.a[?(@.b == 'kilo')]`,
			exp:   []any{map[string]any{"b": "kilo"}},
			paths: []spec.NormalizedPath{norm("a", 9)},
			test:  "2_equivalent_query_with_enclosing_parentheses",
		},
		{
			query: `$.a[?@>3.5]`,
			exp:   []any{5, 4, 6},
			paths: []spec.NormalizedPath{norm("a", 1), norm("a", 4), norm("a", 5)},
			test:  "3_array_value_comparison",
		},
		{
			query: `$.a[?@.b]`,
			exp: []any{
				map[string]any{"b": "j"},
				map[string]any{"b": "k"},
				map[string]any{"b": map[string]any{}},
				map[string]any{"b": "kilo"},
			},
			paths: []spec.NormalizedPath{norm("a", 6), norm("a", 7), norm("a", 8), norm("a", 9)},
			test:  "4_array_value_existence",
		},
		{
			query:     `$[?@.*]`,
			exp:       []any{data["a"], data["o"]},
			paths:     []spec.NormalizedPath{norm("a"), norm("o")},
			test:      "5_existence_of_non_singular_queries",
			unordered: true,
		},
		{
			query: `$[?@[?@.b]]`,
			exp:   []any{data["a"]},
			paths: []spec.NormalizedPath{norm("a")},
			test:  "6_nested_filter",
		},
		{
			query:     `$.o[?@<3, ?@<3]`,
			exp:       []any{1, 2, 2, 1},
			paths:     []spec.NormalizedPath{norm("o", "p"), norm("o", "q"), norm("o", "q"), norm("o", "p")},
			test:      "7_non_deterministic_ordering",
			unordered: true,
		},
		{
			query: `$.a[?@<2 || @.b == "k"]`,
			exp:   []any{1, map[string]any{"b": "k"}},
			paths: []spec.NormalizedPath{norm("a", 2), norm("a", 7)},
			test:  "8_array_value_logical_or",
		},
		{
			query: `$.a[?match(@.b, "[jk]")]`,
			exp:   []any{map[string]any{"b": "j"}, map[string]any{"b": "k"}},
			paths: []spec.NormalizedPath{norm("a", 6), norm("a", 7)},
			test:  "9_array_value_regular_expression_match",
		},
		{
			query: `$.a[?search(@.b, "[jk]")]`,
			exp: []any{
				map[string]any{"b": "j"},
				map[string]any{"b": "k"},
				map[string]any{"b": "kilo"},
			},
			paths: []spec.NormalizedPath{norm("a", 6), norm("a", 7), norm("a", 9)},
			test:  "10_array_value_regular_expression_search",
		},
		{
			query:     `$.o[?@>1 && @<4]`,
			exp:       []any{2, 3},
			paths:     []spec.NormalizedPath{norm("o", "q"), norm("o", "r")},
			test:      "11_12_object_value_logical_and",
			unordered: true,
		},
		{
			query: `$.o[?@.u || @.x]`,
			exp:   []any{map[string]any{"u": 6}},
			paths: []spec.NormalizedPath{norm("o", "t")},
			test:  "13_object_logical_or",
		},
		{
			query: `$.a[?@.b == $.x]`,
			exp:   []any{3, 5, 1, 2, 4, 6},
			paths: []spec.NormalizedPath{
				norm("a", 0),
				norm("a", 1),
				norm("a", 2),
				norm("a", 3),
				norm("a", 4),
				norm("a", 5),
			},
			test: "14_comparison_of_queries_with_no_values",
		},
		{
			query: `$.a[?@ == @]`,
			exp:   aVal,
			paths: []spec.NormalizedPath{
				norm("a", 0),
				norm("a", 1),
				norm("a", 2),
				norm("a", 3),
				norm("a", 4),
				norm("a", 5),
				norm("a", 6),
				norm("a", 7),
				norm("a", 8),
				norm("a", 9),
			},
			test: "13_comparisons_of_primitive_and_of_structured_values",
		},
	} {
		t.Run(tc.test, func(t *testing.T) {
			t.Parallel()
			a := assert.New(t)

			nodes := MustParse(tc.query).SelectLocated(data)
			if tc.unordered {
				a.ElementsMatch(tc.exp, slices.Collect(nodes.Nodes()))
				a.ElementsMatch(tc.paths, slices.Collect(nodes.Paths()))
			} else {
				a.Equal(tc.exp, slices.Collect(nodes.Nodes()))
				a.Equal(tc.paths, slices.Collect(nodes.Paths()))
			}
		})
	}
}
