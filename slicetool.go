package py

import (
	"cmp"
	"iter"
	"slices"
)

func GetOrDefault[Map ~map[K]V, K comparable, V any](m map[K]V, k K, d V) V {
	if v, ok := m[k]; ok {
		return v
	}
	return d
}

func SumOf[V addable](vs ...V) V {
	return Sum(slices.Values(vs))
}

func MinOf[V numeric](vs ...V) (V, bool) {
	return Min(slices.Values(vs))
}

func MaxOf[V numeric](vs ...V) (V, bool) {
	return Max(slices.Values(vs))
}

func ReverseOf[V numeric](vs ...V) []V {
	cp := slices.Clone(vs)
	slices.Reverse(cp)
	return cp
}

func EnumerateSlice[V any](seq []V) iter.Seq2[int, V] {
	return func(yield func(int, V) bool) {
		for i, v := range seq {
			if !yield(i, v) {
				return
			}
		}
	}
}

func MapSlice[K any, V any](mapFn func(K) V, vs ...K) []V {
	return slices.Collect(Map(slices.Values(vs), mapFn))
}

func FilterSlice[K any](filterFn func(k K) bool, vs ...K) []K {
	return slices.Collect(Filter(slices.Values(vs), filterFn))
}

func ConcatSlice[K any](seq iter.Seq[[]K]) []K {
	var union []K
	for s := range seq {
		union = append(union, s...)
	}
	return union
}

func AnyOf(vs ...bool) bool {
	return Any(slices.Values(vs))
}

func AllOf(vs ...bool) bool {
	return All(slices.Values(vs))
}

func RepeatOf[K any](k K, times int) []K {
	result := []K{}
	for range times {
		result = append(result, k)
	}
	return slices.Collect(Repeat(k, times))
}

func RangeOf[K numeric](start, stop, step K) []K {
	result := []K{}
	for k := start; k < stop; k += step {
		result = append(result, k)
	}
	return result
}

func CombinationOf[K any](slice []K, k int) [][]K {
	return slices.Collect(Combination(slice, k))
}

func ProductOf[K any](vs ...[]K) [][]K {
	return slices.Collect(Product(vs...))
}

func ZipOf[K any](ss ...[]K) [][]K {
	return slices.Collect(Zip(ss...))
}

func ZipLongestOf[K any](k K, ss ...[]K) [][]K {
	return slices.Collect(ZipLongest(k, ss...))
}

func Cmp[V cmp.Ordered](a, b []V) int {
	if c := cmp.Compare(len(a), len(b)); c != 0 {
		return c
	}
	for i := range a {
		if c := cmp.Compare(a[i], b[i]); c != 0 {
			return c
		}
	}
	return 0
}
