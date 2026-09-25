package py

import (
	"iter"
	"maps"
	"slices"
)

type Set[K comparable] struct {
	d map[K]struct{}
}

func New[K comparable]() *Set[K] {
	return &Set[K]{
		d: map[K]struct{}{},
	}
}

func Collect[K comparable](m iter.Seq[K]) *Set[K] {
	d := make(map[K]struct{})
	for k := range m {
		d[k] = struct{}{}
	}
	return &Set[K]{
		d: d,
	}
}

func KeySet[Map ~map[K]V, K comparable, V any](m Map) *Set[K] {
	return Collect(maps.Keys(m))
}

func FromSlice[Slice ~[]K, K comparable](ks Slice) *Set[K] {
	return Collect(slices.Values(ks))
}

func (s Set[K]) Size() int {
	return len(s.d)
}

func (s Set[K]) Values() iter.Seq[K] {
	return maps.Keys(s.d)
}

func (s Set[K]) Slice() []K {
	return slices.Collect(maps.Keys(s.d))
}

func (s Set[K]) Contains(k K) bool {
	_, exists := s.d[k]
	return exists
}

func (s Set[K]) Any(ks iter.Seq[K]) bool {
	for k := range ks {
		if _, ok := s.d[k]; ok {
			return true
		}
	}
	return false
}

func (s Set[K]) ContainsAll(ks iter.Seq[K]) bool {
	for k := range ks {
		if _, ok := s.d[k]; !ok {
			return false
		}
	}
	return true
}

func (s Set[K]) Included(ks iter.Seq[K]) bool {
	kc := map[K]struct{}{}
	for k := range ks {
		if _, ok := s.d[k]; ok {
			kc[k] = struct{}{}
		}
	}
	return len(kc) == len(s.d)
}

func (s Set[K]) Equals(ks iter.Seq[K]) bool {
	kc := map[K]struct{}{}
	for k := range ks {
		if _, ok := s.d[k]; !ok {
			return false
		}
		if _, ok := kc[k]; ok {
			// duplicated
			return false
		}
		kc[k] = struct{}{}
	}
	return len(kc) == len(s.d)
}

func (s *Set[K]) Add(k K) bool {
	oldSize := len(s.d)
	s.d[k] = struct{}{}
	return len(s.d) != oldSize
}

func (s *Set[K]) Remove(k K) bool {
	oldSize := len(s.d)
	delete(s.d, k)
	return len(s.d) != oldSize
}

func (s *Set[K]) RemoveAll(ks iter.Seq[K]) bool {
	oldSize := len(s.d)
	for k := range ks {
		delete(s.d, k)
	}
	return len(s.d) != oldSize
}

func (s *Set[K]) AddAll(ks iter.Seq[K]) bool {
	oldSize := len(s.d)
	for k := range ks {
		s.d[k] = struct{}{}
	}
	return len(s.d) != oldSize
}

func (s Set[K]) Union(ks iter.Seq[K]) iter.Seq[K] {
	return func(yield func(K) bool) {
		seen := make(map[K]struct{}, len(s.d))
		for k := range s.d {
			seen[k] = struct{}{}
			if !yield(k) {
				return
			}
		}
		for k := range ks {
			if _, ok := seen[k]; ok {
				continue
			}
			seen[k] = struct{}{}
			if !yield(k) {
				return
			}
		}
	}
}

func (s Set[K]) Retain(ks iter.Seq[K]) iter.Seq[K] {
	return func(yield func(K) bool) {
		for k := range ks {
			if _, ok := s.d[k]; ok {
				if !yield(k) {
					return
				}
			}
		}
	}
}
