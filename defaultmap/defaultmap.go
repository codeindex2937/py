package py

import (
	"encoding/json"
	"iter"
	"maps"
)

type DefaultMap[K comparable, V any] struct {
	d         map[K]V
	defaultFn func() V
}

func New[K comparable, V any](defaultFn func() V) *DefaultMap[K, V] {
	return &DefaultMap[K, V]{
		d:         map[K]V{},
		defaultFn: defaultFn,
	}
}

func NewWith[K comparable, V any](defaultFn func() V) func() *DefaultMap[K, V] {
	return func() *DefaultMap[K, V] {
		return &DefaultMap[K, V]{
			d:         map[K]V{},
			defaultFn: defaultFn,
		}
	}
}

func Collect[K comparable, V any](i iter.Seq2[K, V], defaultFn func() V) *DefaultMap[K, V] {
	return &DefaultMap[K, V]{
		d:         maps.Collect(i),
		defaultFn: defaultFn,
	}
}

func (m DefaultMap[K, V]) Size() int {
	return len(m.d)
}

func (m DefaultMap[K, V]) Keys() iter.Seq[K] {
	return maps.Keys(m.d)
}

func (m DefaultMap[K, V]) Values() iter.Seq[V] {
	return maps.Values(m.d)
}

func (m DefaultMap[K, V]) All() iter.Seq2[K, V] {
	return maps.All(m.d)
}

func (m *DefaultMap[K, V]) Get(k K) V {
	if v, ok := m.d[k]; ok {
		return v
	} else {
		v = m.defaultFn()
		m.d[k] = v
		return v
	}
}

func (m *DefaultMap[K, V]) Put(k K, v V) {
	m.d[k] = v
}

func (m *DefaultMap[K, V]) Merge(es iter.Seq2[K, V]) {
	maps.Insert(m.d, es)
}

func (m DefaultMap[K, V]) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.d)
}

func (m *DefaultMap[K, V]) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &m.d)
}
