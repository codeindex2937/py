package py

import (
	"cmp"
	"iter"
	"slices"
	"strings"
)

func Any(it iter.Seq[bool]) bool {
	for v := range it {
		if v {
			return true
		}
	}
	return false
}

func All(it iter.Seq[bool]) bool {
	for v := range it {
		if !v {
			return false
		}
	}
	return true
}

func Count[V any](vs iter.Seq[V]) int {
	c := 0
	for range vs {
		c += 1
	}
	return c
}

func Concat(seq iter.Seq[string], sep string) string {
	var b strings.Builder
	first := true

	for s := range seq {
		if !first {
			b.WriteString(sep)
		}
		b.WriteString(s)
		first = false
	}

	return b.String()
}

func JoinProperty(seq iter.Seq2[string, string], bind, sep string) string {
	return Concat(JoinPair(seq, bind), sep)
}

func Sum[V addable](vs iter.Seq[V]) V {
	var s V
	for v := range vs {
		s += v
	}
	return s
}

func Min[V numeric](vs iter.Seq[V]) (V, bool) {
	var m V
	hasElements := false
	for v := range vs {
		if !hasElements {
			hasElements = true
			m = v
		} else {
			m = min(m, v)
		}
	}
	return m, hasElements
}

func Max[V numeric](vs iter.Seq[V]) (V, bool) {
	var m V
	hasElements := false
	for v := range vs {
		if !hasElements {
			hasElements = true
			m = v
		} else {
			m = max(m, v)
		}
	}
	return m, hasElements
}

func Args[V any](vs ...V) iter.Seq[V] {
	return slices.Values(vs)
}

func Repeat[K any](k K, times int) iter.Seq[K] {
	return func(yield func(K) bool) {
		for range times {
			if !yield(k) {
				return
			}
		}
	}
}

func Range(start, stop, step int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := start; i < stop; i += step {
			if !yield(i) {
				return
			}
		}
	}
}

func Head[K any](n int, ks iter.Seq[K]) iter.Seq[K] {
	return func(yield func(K) bool) {
		count := 0
		for k := range ks {
			count++
			if count > n {
				return
			}
			if !yield(k) {
				return
			}
		}
	}
}

func Tail[K any](n int, ks iter.Seq[K]) iter.Seq[K] {
	return func(yield func(K) bool) {
		if n <= 0 {
			return
		}

		values := make([]K, 0)
		next := 0
		for k := range ks {
			if len(values) < n {
				values = append(values, k)
			} else {
				values[next] = k
				next = (next + 1) % n
			}
		}

		start := 0
		if len(values) == n {
			start = next
		}
		for i := 0; i < len(values); i++ {
			if !yield(values[(start+i)%len(values)]) {
				return
			}
		}
	}
}

func Skip[K any](n int, ks iter.Seq[K]) iter.Seq[K] {
	return func(yield func(K) bool) {
		count := 0
		for k := range ks {
			count++
			if count <= n {
				continue
			}
			if !yield(k) {
				return
			}
		}
	}
}

func Filter[V any](seq iter.Seq[V], check func(V) bool) iter.Seq[V] {
	return func(yield func(V) bool) {
		for v := range seq {
			if check(v) {
				if !yield(v) {
					return
				}
			}
		}
	}
}

func Map[V, U any](seq iter.Seq[V], transform func(V) U) iter.Seq[U] {
	return func(yield func(U) bool) {
		for v := range seq {
			if !yield(transform(v)) {
				return
			}
		}
	}
}

func FilterWithKey[K, V any](seq iter.Seq2[K, V], check func(K, V) bool) iter.Seq[V] {
	return func(yield func(V) bool) {
		for k, v := range seq {
			if check(k, v) {
				if !yield(v) {
					return
				}
			}
		}
	}
}

func JoinPair(seq iter.Seq2[string, string], sep string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for k, v := range seq {
			if !yield(k + sep + v) {
				return
			}
		}
	}
}

func Translate[V, U any](seq iter.Seq2[int, V], arrange func(int, V) iter.Seq[U]) iter.Seq[U] {
	return func(yield func(u U) bool) {
		for i, v := range seq {
			for u := range arrange(i, v) {
				if !yield(u) {
					return
				}
			}
		}
	}
}

func Extend[K any](ss ...iter.Seq[K]) iter.Seq[K] {
	return func(yield func(K) bool) {
		for _, s := range ss {
			for k := range s {
				if !yield(k) {
					return
				}
			}
		}
	}
}

func MergeSorted[V cmp.Ordered](ss ...iter.Seq[V]) iter.Seq[V] {
	return func(yield func(V) bool) {
		pulls := make([]func() (V, bool), len(ss))
		stops := make([]func(), len(ss))
		values := make([]V, len(ss))
		active := make([]bool, len(ss))

		for i, seq := range ss {
			pulls[i], stops[i] = iter.Pull(seq)
		}
		defer func() {
			for _, stop := range stops {
				stop()
			}
		}()

		for i, pull := range pulls {
			values[i], active[i] = pull()
		}

		for {
			minimum := -1
			for i, ok := range active {
				if ok && (minimum < 0 || cmp.Less(values[i], values[minimum])) {
					minimum = i
				}
			}
			if minimum < 0 {
				return
			}

			if !yield(values[minimum]) {
				return
			}
			values[minimum], active[minimum] = pulls[minimum]()
		}
	}
}

func CompareSorted[K int, V cmp.Ordered](ss ...iter.Seq[V]) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		pulls := make([]func() (V, bool), len(ss))
		stops := make([]func(), len(ss))
		values := make([]V, len(ss))
		active := make([]bool, len(ss))

		for i, seq := range ss {
			pulls[i], stops[i] = iter.Pull(seq)
		}
		defer func() {
			for _, stop := range stops {
				stop()
			}
		}()

		for i, pull := range pulls {
			values[i], active[i] = pull()
		}

		for {
			minimum := -1
			for i, ok := range active {
				if ok && (minimum < 0 || cmp.Less(values[i], values[minimum])) {
					minimum = i
				}
			}
			if minimum < 0 {
				return
			}

			if !yield(K(minimum), values[minimum]) {
				return
			}
			values[minimum], active[minimum] = pulls[minimum]()
		}
	}
}

func CompareSortedSlice(ss ...iter.Seq[[]string]) iter.Seq2[int, []string] {
	return func(yield func(int, []string) bool) {
		pulls := make([]func() ([]string, bool), len(ss))
		stops := make([]func(), len(ss))
		values := make([][]string, len(ss))
		active := make([]bool, len(ss))

		for i, seq := range ss {
			pulls[i], stops[i] = iter.Pull(seq)
		}
		defer func() {
			for _, stop := range stops {
				stop()
			}
		}()

		for i, pull := range pulls {
			values[i], active[i] = pull()
		}

		for {
			minimum := -1
			allEqual := len(ss) > 1
			for i, ok := range active {
				if !ok {
					allEqual = false
					continue
				}
				if minimum < 0 {
					minimum = i
					continue
				}
				comparison := Cmp(values[i], values[minimum])
				if comparison < 0 {
					minimum = i
				}
				if comparison != 0 {
					allEqual = false
				}
			}
			if minimum < 0 {
				return
			}

			if allEqual {
				if !yield(-1, values[minimum]) {
					return
				}
				for i, pull := range pulls {
					values[i], active[i] = pull()
				}
				continue
			}

			if !yield(minimum, values[minimum]) {
				return
			}
			values[minimum], active[minimum] = pulls[minimum]()
		}
	}
}

func Combination[K any](slice []K, k int) iter.Seq[[]K] {
	return func(yield func([]K) bool) {
		if k < 0 || k > len(slice) {
			return
		}

		index := make([]int, k)
		for i := range k {
			index[i] = i
		}

		for {
			comb := make([]K, k)
			for i, j := range index {
				comb[i] = slice[j]
			}

			if !yield(comb) {
				return
			}

			i := k - 1
			for ; i >= 0; i-- {
				if index[i]+1 != len(slice)-(k-i-1) {
					break
				}
			}

			if i < 0 {
				break
			}

			index[i]++
			for j := i + 1; j < k; j++ {
				index[j] = index[j-1] + 1
			}
		}

	}
}

func Product[K any](vs ...[]K) iter.Seq[[]K] {
	return func(yield func([]K) bool) {
		n := len(vs)
		if n == 0 {
			return
		}

		// Check if any slice is empty
		for _, s := range vs {
			if len(s) == 0 {
				return
			}
		}

		indices := make([]int, n)
		for {
			// Construct current combination
			current := make([]K, n)
			for i, idx := range indices {
				current[i] = vs[i][idx]
			}

			if !yield(current) {
				return
			}

			// Advance indices like an odometer
			i := n - 1
			for i >= 0 {
				indices[i]++
				if indices[i] < len(vs[i]) {
					break
				}
				indices[i] = 0
				i--
			}

			// If we've wrapped past the first element, we are done
			if i < 0 {
				break
			}
		}
	}
}

func Zip[K any](ss ...[]K) iter.Seq[[]K] {
	return func(yield func([]K) bool) {
		if len(ss) < 1 {
			return
		}

		minLen, _ := Min(Map(slices.Values(ss), func(slice []K) int { return len(slice) }))
		for i := range minLen {
			r := []K{}
			for _, slice := range ss {
				r = append(r, slice[i])
			}

			if !yield(r) {
				return
			}
		}
	}
}

func ZipLongest[K any](k K, ss ...[]K) iter.Seq[[]K] {
	return func(yield func([]K) bool) {
		if len(ss) < 1 {
			return
		}

		maxLen, _ := Max(Map(slices.Values(ss), func(slice []K) int { return len(slice) }))
		for i := range maxLen {
			r := []K{}
			for _, slice := range ss {
				if len(slice) <= i {
					r = append(r, k)
				} else {
					r = append(r, slice[i])
				}
			}
			if !yield(r) {
				return
			}
		}
	}
}

func Enumerate[V any](seq iter.Seq[V]) iter.Seq2[int, V] {
	return func(yield func(int, V) bool) {
		i := 0
		for v := range seq {
			if !yield(i, v) {
				return
			}
			i++
		}
	}
}

func GenKey[K, V any](seq iter.Seq[V], keyFunc func(V) K) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for v := range seq {
			if !yield(keyFunc(v), v) {
				return
			}
		}
	}
}

func MapWithKey[K, V, J, U any](seq iter.Seq2[K, V], transform func(K, V) (J, U)) iter.Seq2[J, U] {
	return func(yield func(J, U) bool) {
		for k, v := range seq {
			if !yield(transform(k, v)) {
				return
			}
		}
	}
}

func Summarize[K, V any](seq iter.Seq[V], sumFunc func(V) K) iter.Seq2[V, K] {
	return func(yield func(V, K) bool) {
		for v := range seq {
			if !yield(v, sumFunc(v)) {
				return
			}
		}
	}
}

func BindKeyValueW[K, V any](ks iter.Seq[K], vs iter.Seq[V]) iter.Seq2[K, V] {
	pullV, _ := iter.Pull(vs)
	return func(yield func(K, V) bool) {
		for k := range ks {
			v, ok := pullV()
			if !ok {
				return
			}
			if !yield(k, v) {
				return
			}
		}
	}
}

func GenKeyValuePair[K, V any](ks []K, vs []V) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		if len(ks) != len(vs) {
			return
		}

		for i := range ks {
			if !yield(ks[i], vs[i]) {
				return
			}
		}
	}
}

func Sorted[K cmp.Ordered](ks []K) []K {
	clone := make([]K, len(ks))
	copy(clone, ks)
	slices.Sort(clone)
	return clone
}

func GroupByIter[K comparable, V any](es iter.Seq2[K, V]) map[K][]V {
	result := map[K][]V{}
	for k, v := range es {
		if vs, ok := result[k]; ok {
			result[k] = append(vs, v)
		} else {
			result[k] = []V{v}
		}
	}
	return result
}

func GroupByFunc[K comparable, V any](vs iter.Seq[V], vFn func(v V) K) map[K][]V {
	result := map[K][]V{}
	for v := range vs {
		k := vFn(v)
		if vs, ok := result[k]; ok {
			result[k] = append(vs, v)
		} else {
			result[k] = []V{v}
		}
	}
	return result
}
