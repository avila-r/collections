package maps

type HashMap[K comparable, V any] struct {
	data map[K]V
}

var _ Map[string, int] = (*HashMap[string, int])(nil)

func NewHashMap[K comparable, V any]() *HashMap[K, V] {
	return &HashMap[K, V]{
		data: map[K]V{},
	}
}

func (m *HashMap[K, V]) Put(key K, value V) {
	m.data[key] = value
}

func (m *HashMap[K, V]) Add(entries ...Entry[K, V]) {
	for _, entry := range entries {
		m.Put(entry.Key, entry.Value)
	}
}

func (m *HashMap[K, V]) Get(key K) (V, bool) {
	val, ok := m.data[key]
	return val, ok
}

func (m *HashMap[K, V]) Remove(key K) bool {
	if _, ok := m.data[key]; ok {
		delete(m.data, key)
		return true
	}
	return false
}

func (m *HashMap[K, V]) ContainsKey(key K) bool {
	_, ok := m.data[key]
	return ok
}

func (m *HashMap[K, V]) Entries() []Entry[K, V] {
	entries := []Entry[K, V]{}
	for key, value := range m.data {
		entry := Entry[K, V]{
			Key:   key,
			Value: value,
		}

		entries = append(entries, entry)
	}
	return entries
}

func (m *HashMap[K, V]) Size() int {
	return len(m.data)
}

func (m *HashMap[K, V]) Clear() {
	m.data = make(map[K]V)
}
