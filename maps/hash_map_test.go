package maps_test

import (
	"testing"

	"github.com/avila-r/collections/maps"
	"github.com/stretchr/testify/assert"
)

func Test_PutAndGet(t *testing.T) {
	cases := []struct {
		name     string
		entries  []maps.Entry[string, int]
		key      string
		expected int
		success  bool
	}{
		{"existing key", []maps.Entry[string, int]{{"one", 1}, {"two", 2}}, "one", 1, true},
		{"non-existing key", []maps.Entry[string, int]{{"one", 1}, {"two", 2}}, "three", 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := maps.NewHashMap[string, int]()
			m.Add(tc.entries...)
			val, ok := m.Get(tc.key)
			assert.Equal(t, tc.success, ok)
			assert.Equal(t, tc.expected, val)
		})
	}
}

func Test_Add(t *testing.T) {
	cases := []struct {
		name    string
		entries []maps.Entry[string, int]
	}{
		{"multiple entries", []maps.Entry[string, int]{{"a", 10}, {"b", 20}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := maps.NewHashMap[string, int]()
			m.Add(tc.entries...)
			for _, e := range tc.entries {
				val, ok := m.Get(e.Key)
				assert.True(t, ok)
				assert.Equal(t, e.Value, val)
			}
		})
	}
}

func Test_Remove(t *testing.T) {
	cases := []struct {
		name     string
		init     []maps.Entry[string, int]
		key      string
		success  bool
		expected int
	}{
		{"remove existing", []maps.Entry[string, int]{{"x", 100}}, "x", true, 0},
		{"remove non-existing", []maps.Entry[string, int]{{"x", 100}}, "y", false, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := maps.NewHashMap[string, int]()
			m.Add(tc.init...)
			ok := m.Remove(tc.key)
			assert.Equal(t, tc.success, ok)
			assert.Equal(t, tc.expected, m.Size())
		})
	}
}

func Test_ContainsKey(t *testing.T) {
	cases := []struct {
		name    string
		init    []maps.Entry[string, int]
		key     string
		success bool
	}{
		{"key exists", []maps.Entry[string, int]{{"k", 42}}, "k", true},
		{"key missing", []maps.Entry[string, int]{{"k", 42}}, "m", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := maps.NewHashMap[string, int]()
			m.Add(tc.init...)
			assert.Equal(t, tc.success, m.ContainsKey(tc.key))
		})
	}
}

func Test_Entries(t *testing.T) {
	cases := []struct {
		name    string
		init    []maps.Entry[string, int]
		wantMap map[string]int
	}{
		{"two entries", []maps.Entry[string, int]{{"one", 1}, {"two", 2}}, map[string]int{"one": 1, "two": 2}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := maps.NewHashMap[string, int]()
			m.Add(tc.init...)
			entries := m.Entries()
			assert.Len(t, entries, len(tc.wantMap))
			for _, e := range entries {
				val, ok := tc.wantMap[e.Key]
				assert.True(t, ok)
				assert.Equal(t, val, e.Value)
			}
		})
	}
}

func Test_Size(t *testing.T) {
	cases := []struct {
		name     string
		init     []maps.Entry[string, int]
		expected int
	}{
		{"empty map", nil, 0},
		{"two entries", []maps.Entry[string, int]{{"a", 1}, {"b", 2}}, 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := maps.NewHashMap[string, int]()
			m.Add(tc.init...)
			assert.Equal(t, tc.expected, m.Size())
		})
	}
}

func Test_Clear(t *testing.T) {
	m := maps.NewHashMap[string, int]()
	m.Add(maps.Entry[string, int]{"a", 1}, maps.Entry[string, int]{"b", 2})
	m.Clear()
	assert.Equal(t, 0, m.Size())
	assert.False(t, m.ContainsKey("a"))
	assert.False(t, m.ContainsKey("b"))
}
