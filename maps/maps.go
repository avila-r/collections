package maps

type Map[K comparable, V any] interface {
	Put(key K, value V)
	Add(entries ...Entry[K, V])
	Get(key K) (V, bool)
	Remove(key K) bool
	ContainsKey(key K) bool
	Entries() []Entry[K, V]
	Size() int
	Clear()
}

type Entry[K comparable, V any] struct {
	Key   K
	Value V
}

func New[K comparable, V any]() Map[K, V] {
	return NewHashMap[K, V]()
}

func Create[K comparable, V any]() Map[K, V] {
	return New[K, V]()
}

func Empty[K comparable, V any]() Map[K, V] {
	return New[K, V]()
}

func Singleton[K comparable, V any](k K, v V) Map[K, V] {
	m := New[K, V]()
	m.Put(k, v)
	return m
}

func Of[K comparable, V any](entries ...Entry[K, V]) Map[K, V] {
	m := New[K, V]()
	for _, entry := range entries {
		m.Put(entry.Key, entry.Value)
	}
	return m
}
