package py

import (
	"iter"
	"maps"
)

type Counter[K comparable] struct {
	d map[K]int
}

func New[K comparable]() *Counter[K] {
	return &Counter[K]{
		d: make(map[K]int),
	}
}

func (c *Counter[K]) Get(k K) int {
	if v, ok := c.d[k]; ok {
		return v
	}
	return 0
}

func (c *Counter[K]) Size() int {
	return len(c.d)
}

func (c Counter[K]) Sum() int {
	var s int
	for _, v := range c.d {
		s += v
	}
	return s
}

func (c *Counter[K]) Keys() iter.Seq[K] {
	return maps.Keys(c.d)
}

func (c *Counter[K]) Add(k K, v int) {
	c.d[k] += v
}

func (c *Counter[K]) Remove(k K) {
	delete(c.d, k)
}

func (c *Counter[K]) AddAll(ks iter.Seq[K]) {
	for k := range ks {
		c.d[k]++
	}
}

func (c *Counter[K]) RemoveAll(ks iter.Seq[K]) {
	for k := range ks {
		delete(c.d, k)
	}
}

func (c *Counter[K]) Merge(es iter.Seq2[K, int]) {
	for k, v := range es {
		c.d[k] += v
	}
}

func (c *Counter[K]) All() iter.Seq2[K, int] {
	return func(yield func(K, int) bool) {
		for k, v := range c.d {
			if !yield(k, v) {
				return
			}
		}
	}
}

func (c *Counter[K]) Inject(seq iter.Seq[K]) iter.Seq[K] {
	return func(yield func(K) bool) {
		for k := range seq {
			c.Add(k, 1)
			if !yield(k) {
				return
			}
		}
	}
}
