package py

import (
	"iter"
	"reflect"
	"slices"
	"testing"
)

func TestBooleanAndSequenceHelpers(t *testing.T) {
	if !AnyOf(false, true) || AnyOf(false, false) {
		t.Fatal("AnyOf returned an unexpected result")
	}
	if !AllOf(true, true) || AllOf(true, false) || !AllOf() {
		t.Fatal("AllOf returned an unexpected result")
	}
	if got := slices.Collect(Args(1, 2, 3)); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("Args() = %v", got)
	}
	if got := Count(Args("a", "b", "c")); got != 3 {
		t.Fatalf("Count() = %d, want 3", got)
	}
	if got := slices.Collect(Filter(Args(1, 2, 3, 4), func(v int) bool { return v%2 == 0 })); !slices.Equal(got, []int{2, 4}) {
		t.Fatalf("Filter() = %v", got)
	}
	if got := slices.Collect(Map(Args(1, 2, 3), func(v int) int { return v * 2 })); !slices.Equal(got, []int{2, 4, 6}) {
		t.Fatalf("Map() = %v", got)
	}
	var pairs [][2]any
	for index, value := range Enumerate(Args("x", "y")) {
		pairs = append(pairs, [2]any{index, value})
	}
	if !reflect.DeepEqual(pairs, [][2]any{{0, "x"}, {1, "y"}}) {
		t.Fatalf("Enumerate() = %v", pairs)
	}
	if got := slices.Collect(Range(2, 8, 2)); !slices.Equal(got, []int{2, 4, 6}) {
		t.Fatalf("Range() = %v", got)
	}
}

func TestStringAndRepeatHelpers(t *testing.T) {
	if got := Concat(Args("a", "b", "c"), ","); got != "a,b,c" {
		t.Fatalf("Join() = %q", got)
	}
	property := func(yield func(string, string) bool) {
		yield("a", "1")
		yield("b", "2")
	}
	if got := slices.Collect(JoinPair(property, "=")); !slices.Equal(got, []string{"a=1", "b=2"}) {
		t.Fatalf("JoinPair() = %v", got)
	}
	if got := JoinProperty(property, "=", ";"); got != "a=1;b=2" {
		t.Fatalf("JoinProperty() = %q", got)
	}
	if got := slices.Collect(Repeat("z", 3)); !slices.Equal(got, []string{"z", "z", "z"}) {
		t.Fatalf("Repeat() = %v", got)
	}
	if got := RepeatOf("z", 2); !slices.Equal(got, []string{"z", "z"}) {
		t.Fatalf("RepeatOf() = %v", got)
	}
}

func TestCombinatoricHelpers(t *testing.T) {
	wantCombinations := [][]int{{1, 2}, {1, 3}, {2, 3}}
	if got := CombinationOf([]int{1, 2, 3}, 2); !reflect.DeepEqual(got, wantCombinations) {
		t.Fatalf("CombinationOf() = %v, want %v", got, wantCombinations)
	}
	if got := slices.Collect(Combination([]int{1, 2}, 0)); !reflect.DeepEqual(got, [][]int{{}}) {
		t.Fatalf("Combination(k=0) = %v", got)
	}
	if got := ProductOf([]int{1, 2}, []int{3, 4}); !reflect.DeepEqual(got, [][]int{{1, 3}, {1, 4}, {2, 3}, {2, 4}}) {
		t.Fatalf("ProductOf() = %v", got)
	}
	if got := ProductOf([]int{1}, []int{}); len(got) != 0 {
		t.Fatalf("Product() with an empty input = %v", got)
	}
	if got := ZipOf([]int{1, 2, 3}, []int{4, 5}); !reflect.DeepEqual(got, [][]int{{1, 4}, {2, 5}}) {
		t.Fatalf("ZipOf() = %v", got)
	}
	if got := ZipLongestOf(0, []int{1, 2}, []int{3}); !reflect.DeepEqual(got, [][]int{{1, 3}, {2, 0}}) {
		t.Fatalf("ZipLongestOf() = %v", got)
	}
}

func TestMergeSorted(t *testing.T) {
	got := slices.Collect(MergeSorted(
		Args(1, 4, 7),
		Args(2, 3, 8),
		Args(1, 5, 6),
	))
	if want := []int{1, 1, 2, 3, 4, 5, 6, 7, 8}; !slices.Equal(got, want) {
		t.Fatalf("MergeSorted() = %v, want %v", got, want)
	}

	if got := slices.Collect(MergeSorted[int]()); len(got) != 0 {
		t.Fatalf("MergeSorted() with no sequences = %v", got)
	}
	if got := slices.Collect(MergeSorted(Args(1, 2), Args[int]())); !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("MergeSorted() with an empty sequence = %v", got)
	}
}

func TestCompareSorted(t *testing.T) {
	var got [][2]int
	for index, value := range CompareSorted(
		Args(1, 3),
		Args(1, 2),
		Args[int](),
	) {
		got = append(got, [2]int{index, value})
	}
	want := [][2]int{{0, 1}, {1, 1}, {1, 2}, {0, 3}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CompareSorted() = %v, want %v", got, want)
	}

	var empty [][2]int
	for index, value := range CompareSorted[int, int]() {
		empty = append(empty, [2]int{index, value})
	}
	if len(empty) != 0 {
		t.Fatalf("CompareSorted() with no sequences = %v", empty)
	}
}

func TestCompareSortedSliceMarksEqualRows(t *testing.T) {
	left := Args([]string{"a"}, []string{"b"}, []string{"c"})
	right := Args([]string{"a"}, []string{"d"})
	var got [][2]any
	for source, row := range CompareSortedSlice(left, right) {
		got = append(got, [2]any{source, row})
	}
	want := [][2]any{
		{-1, []string{"a"}},
		{0, []string{"b"}},
		{0, []string{"c"}},
		{1, []string{"d"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CompareSortedSlice() = %v, want %v", got, want)
	}

	var equal [][2]any
	for source, row := range CompareSortedSlice(
		Args([]string{"a"}, []string{"a"}),
		Args([]string{"a"}, []string{"a"}),
	) {
		equal = append(equal, [2]any{source, row})
	}
	wantEqual := [][2]any{
		{-1, []string{"a"}},
		{-1, []string{"a"}},
	}
	if !reflect.DeepEqual(equal, wantEqual) {
		t.Fatalf("CompareSortedSlice() with equal rows = %v, want %v", equal, wantEqual)
	}
}

func TestCmp(t *testing.T) {
	if got := Cmp([]string{"a", "z"}, []string{"b", "a"}); got != -1 {
		t.Fatalf("Cmp() = %d, want -1 for strings", got)
	}
	if got := Cmp([]int{1, 3}, []int{1, 2}); got != 1 {
		t.Fatalf("Cmp() = %d, want 1 for integers", got)
	}
	if got := Cmp([]float64{1}, []float64{1, 0}); got != -1 {
		t.Fatalf("Cmp() = %d, want -1 for a shorter equal-prefix slice", got)
	}
	if got := Cmp([]int{1, 2}, []int{1, 2}); got != 0 {
		t.Fatalf("Cmp() = %d, want 0 for equal slices", got)
	}
}

func TestNumericAndOrderingHelpers(t *testing.T) {
	if got := Sum(Args(1, 2, 3)); got != 6 || SumOf(1.5, 2.5) != 4 {
		t.Fatalf("Sum() or SumOf() unexpected: %v", got)
	}
	if got, found := Min(Args(3, 1, 2)); !found || got != 1 {
		t.Fatalf("Min() = %v, %v", got, found)
	}
	if got, found := Max(Args(3, 1, 2)); !found || got != 3 {
		t.Fatalf("Max() = %v, %v", got, found)
	}
	if _, found := MinOf[int](); found {
		t.Fatalf("MinOf(empty) not found")
	}
	if _, found := MaxOf[int](); found {
		t.Fatalf("MaxOf(empty) not found")
	}
	if got := Sorted([]int{3, 1, 2}); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("Sorted() = %v", got)
	}
	input := []int{3, 1, 2}
	Sorted(input)
	if !slices.Equal(input, []int{3, 1, 2}) {
		t.Fatalf("Sorted() mutated its input: %v", input)
	}
	if got := RangeOf(1, 6, 2); !slices.Equal(got, []int{1, 3, 5}) {
		t.Fatalf("RangeOf() = %v", got)
	}
}

func TestGroupingAndConvenienceHelpers(t *testing.T) {
	entries := func(yield func(string, int) bool) {
		yield("odd", 1)
		yield("even", 2)
		yield("odd", 3)
	}
	wantGroups := map[string][]int{"odd": {1, 3}, "even": {2}}
	if got := GroupByIter(entries); !reflect.DeepEqual(got, wantGroups) {
		t.Fatalf("GroupByIter() = %v", got)
	}
	if got := GroupByFunc(Args(1, 2, 3, 4), func(v int) string {
		if v%2 == 0 {
			return "even"
		}
		return "odd"
	}); !reflect.DeepEqual(got, map[string][]int{"odd": {1, 3}, "even": {2, 4}}) {
		t.Fatalf("GroupByFunc() = %v", got)
	}
	values := map[string]int{"present": 7}
	if GetOrDefault[map[string]int](values, "present", 9) != 7 || GetOrDefault[map[string]int](values, "missing", 9) != 9 {
		t.Fatal("GetOrDefault() returned an unexpected result")
	}
	if got := MapSlice(func(v int) string { return string(rune('a' + v)) }, 0, 1); !slices.Equal(got, []string{"a", "b"}) {
		t.Fatalf("MapSlice() = %v", got)
	}
	if got := FilterSlice(func(v int) bool { return v > 1 }, 1, 2, 3); !slices.Equal(got, []int{2, 3}) {
		t.Fatalf("FilterSlice() = %v", got)
	}
	if !Any(Args(false, true)) || !All(Args(true, true)) || All(Args(true, false)) {
		t.Fatal("Any() or All() returned an unexpected result")
	}
	var seq iter.Seq[int] = Args(1, 2, 3)
	if Count(seq) != 3 {
		t.Fatal("sequence helper failed with a named iterator sequence")
	}
}

func TestIteratorHelpersStopWhenConsumerStops(t *testing.T) {
	calls := 0
	Map(Args(1, 2, 3), func(v int) int {
		calls++
		return v
	})(func(int) bool { return false })
	if calls != 1 {
		t.Fatalf("Map transformed %d values after consumer stopped", calls)
	}
}

func TestTailKeepsLastValues(t *testing.T) {
	tests := []struct {
		name string
		n    int
		seq  iter.Seq[int]
		want []int
	}{
		{name: "shorter than n", n: 5, seq: Args(1, 2, 3), want: []int{1, 2, 3}},
		{name: "last n values", n: 3, seq: Args(1, 2, 3, 4, 5), want: []int{3, 4, 5}},
		{name: "zero", n: 0, seq: Args(1, 2, 3)},
		{name: "negative", n: -1, seq: Args(1, 2, 3)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := slices.Collect(Tail(test.n, test.seq)); !slices.Equal(got, test.want) {
				t.Fatalf("Tail() = %v, want %v", got, test.want)
			}
		})
	}
}
