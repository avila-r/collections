package collections

import "github.com/avila-r/collections/maps"

func Map[K comparable, V any]() maps.Map[K, V] {
	return maps.New[K, V]()
}
