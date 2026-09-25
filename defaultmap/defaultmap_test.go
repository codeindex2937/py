package py

import (
	"encoding/json"
	"iter"
	"reflect"
	"testing"
)

func TestDefaultMapDefaultAndMutation(t *testing.T) {
	defaultMap := New[string](func() int { return 10 })
	if defaultMap.Size() != 0 || defaultMap.Get("missing") != 10 || defaultMap.Size() != 1 {
		t.Fatal("Get() did not populate the default value")
	}
	defaultMap.Put("present", 3)
	if defaultMap.Get("present") != 3 {
		t.Fatal("Get() did not return the stored value")
	}
	defaultMap.Merge(iter.Seq2[string, int](func(yield func(string, int) bool) {
		yield("present", 4)
		yield("new", 5)
	}))
	if defaultMap.Get("present") != 4 || defaultMap.Get("new") != 5 {
		t.Fatal("Merge() did not insert or replace values")
	}
}

func TestDefaultMapConstructorsAndIteration(t *testing.T) {
	newMap := NewWith[string](func() []int { return []int{} })
	left, right := newMap(), newMap()
	left.Get("key")
	if left.Size() != 1 || right.Size() != 0 {
		t.Fatal("NewWith() instances should have independent storage")
	}
	collected := Collect(iter.Seq2[string, int](func(yield func(string, int) bool) {
		yield("one", 1)
		yield("two", 2)
	}), func() int { return 0 })
	if collected.Size() != 2 || collected.Get("one") != 1 {
		t.Fatal("Collect() did not construct the expected map")
	}
	keys, values, entries := map[string]bool{}, map[int]bool{}, map[string]int{}
	for key := range collected.Keys() {
		keys[key] = true
	}
	for value := range collected.Values() {
		values[value] = true
	}
	for key, value := range collected.All() {
		entries[key] = value
	}
	if !reflect.DeepEqual(keys, map[string]bool{"one": true, "two": true}) || !reflect.DeepEqual(values, map[int]bool{1: true, 2: true}) || !reflect.DeepEqual(entries, map[string]int{"one": 1, "two": 2}) {
		t.Fatalf("unexpected iteration results: keys=%v values=%v entries=%v", keys, values, entries)
	}
}

func TestDefaultMapJSON(t *testing.T) {
	defaultMap := New[string](func() int { return -1 })
	defaultMap.Put("answer", 42)
	encoded, err := json.Marshal(defaultMap)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if string(encoded) != `{"answer":42}` {
		t.Fatalf("Marshal() = %s", encoded)
	}
	decoded := New[string](func() int { return -1 })
	if err := json.Unmarshal(encoded, decoded); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if decoded.Size() != 1 || decoded.Get("answer") != 42 {
		t.Fatalf("Unmarshal() did not update map: size=%d value=%d", decoded.Size(), decoded.Get("answer"))
	}
	if err := json.Unmarshal([]byte(`{"bad":`), decoded); err == nil {
		t.Fatal("Unmarshal() should report invalid JSON")
	}
}
