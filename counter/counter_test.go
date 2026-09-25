package py

import (
	"iter"
	"testing"
)

func TestCounterBasicOperations(t *testing.T) {
	counter := New[string]()
	if counter.Size() != 0 || counter.Sum() != 0 || counter.Get("missing") != 0 {
		t.Fatal("new counter should be empty")
	}
	counter.Add("apple", 2)
	counter.Add("banana", 1)
	counter.Add("apple", -1)
	if counter.Get("apple") != 1 || counter.Get("banana") != 1 || counter.Size() != 2 || counter.Sum() != 2 {
		t.Fatalf("unexpected counter state: apple=%d banana=%d size=%d sum=%d", counter.Get("apple"), counter.Get("banana"), counter.Size(), counter.Sum())
	}
}

func TestCounterBulkOperations(t *testing.T) {
	counter := New[string]()
	counter.AddAll(iter.Seq[string](func(yield func(string) bool) {
		for _, value := range []string{"a", "a", "b"} {
			if !yield(value) {
				return
			}
		}
	}))
	counter.Merge(iter.Seq2[string, int](func(yield func(string, int) bool) {
		yield("a", 3)
		yield("c", 2)
	}))
	if counter.Get("a") != 5 || counter.Get("b") != 1 || counter.Get("c") != 2 {
		t.Fatalf("unexpected counter values: a=%d b=%d c=%d", counter.Get("a"), counter.Get("b"), counter.Get("c"))
	}
	all := map[string]int{}
	for key, value := range counter.All() {
		all[key] = value
	}
	if len(all) != 3 || all["a"] != 5 || all["b"] != 1 || all["c"] != 2 {
		t.Fatalf("All() = %v", all)
	}
	counter.RemoveAll(iter.Seq[string](func(yield func(string) bool) {
		yield("a")
		yield("missing")
	}))
	if counter.Get("a") != 0 || counter.Size() != 2 {
		t.Fatalf("RemoveAll() left unexpected state: size=%d", counter.Size())
	}
	counter.Remove("c")
	if counter.Size() != 1 || counter.Get("c") != 0 {
		t.Fatalf("Remove() left unexpected state: size=%d", counter.Size())
	}
}
