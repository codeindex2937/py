package py

import (
	"iter"
	"slices"
	"testing"
)

func collectSet[K comparable](values iter.Seq[K]) map[K]bool {
	result := map[K]bool{}
	for value := range values {
		result[value] = true
	}
	return result
}

func TestSetConstructionAndMembership(t *testing.T) {
	set := FromSlice([]int{1, 2, 2, 3})
	if set.Size() != 3 || !set.Contains(2) || set.Contains(4) {
		t.Fatalf("unexpected set state: size=%d", set.Size())
	}
	fromSequence := Collect(slices.Values([]string{"a", "b", "a"}))
	if fromSequence.Size() != 2 || !fromSequence.Contains("b") {
		t.Fatalf("From() did not deduplicate values: %v", fromSequence.Slice())
	}
	keySet := KeySet(map[string]int{"left": 1, "right": 2})
	if keySet.Size() != 2 || !keySet.Contains("left") {
		t.Fatalf("KeySet() = %v", keySet.Slice())
	}
}

func TestSetPredicates(t *testing.T) {
	set := FromSlice([]int{1, 2, 3})
	if !set.Any(slices.Values([]int{0, 3})) || set.Any(slices.Values([]int{4, 5})) {
		t.Fatal("Any() returned an unexpected result")
	}
	if !set.ContainsAll(slices.Values([]int{1, 3})) || set.ContainsAll(slices.Values([]int{1, 4})) {
		t.Fatal("ContainsAll() returned an unexpected result")
	}
	if !set.Included(slices.Values([]int{0, 1, 2, 3, 4})) || set.Included(slices.Values([]int{1, 2})) {
		t.Fatal("Included() returned an unexpected result")
	}
	if !set.Equals(slices.Values([]int{3, 2, 1})) || set.Equals(slices.Values([]int{1, 2, 2, 3})) || set.Equals(slices.Values([]int{1, 2, 4})) {
		t.Fatal("Equals() returned an unexpected result")
	}
	if Collect[int](slices.Values([]int{})).Equals(slices.Values([]int{})) != true {
		t.Fatal("empty sets should be equal")
	}
}

func TestSetMutations(t *testing.T) {
	set := FromSlice([]int{1, 2})
	if !set.Add(3) || set.Add(3) {
		t.Fatal("Add() should report only newly inserted values")
	}
	if !set.Remove(2) || set.Remove(2) {
		t.Fatal("Remove() should report only removed values")
	}
	if !set.AddAll(slices.Values([]int{3, 4})) || set.AddAll(slices.Values([]int{3, 4})) {
		t.Fatal("AddAll() returned an unexpected result")
	}
	if !set.RemoveAll(slices.Values([]int{1, 4})) || set.RemoveAll(slices.Values([]int{1, 4})) {
		t.Fatal("RemoveAll() returned an unexpected result")
	}
	if set.Size() != 1 || !set.Contains(3) {
		t.Fatalf("unexpected set after mutations: %v", set.Slice())
	}
}

func TestSetUnionAndRetain(t *testing.T) {
	set := FromSlice([]int{1, 2})
	if got := collectSet(set.Union(slices.Values([]int{2, 3, 3}))); !equalSet(got, map[int]bool{1: true, 2: true, 3: true}) {
		t.Fatalf("Union() = %v", got)
	}
	if got := slices.Collect(set.Retain(slices.Values([]int{3, 2, 1}))); !slices.Equal(got, []int{2, 1}) {
		t.Fatalf("Retain() = %v", got)
	}
}

func equalSet[K comparable](left, right map[K]bool) bool {
	if len(left) != len(right) {
		return false
	}
	for value := range left {
		if !right[value] {
			return false
		}
	}
	return true
}
