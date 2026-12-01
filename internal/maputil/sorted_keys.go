package maputil

import (
	"slices"
)

func SortedKeys[K comparable, V any](m map[K]V, cmp func(keyA K, valA V, keyB K, valB V) int) []K {
	if len(m) == 0 {
		return make([]K, 0)
	}

	keys := make([]K, 0, len(m))

	for k := range m {
		keys = append(keys, k)
	}

	slices.SortFunc(keys, func(a, b K) int {
		return cmp(a, m[a], b, m[b])
	})

	return keys
}
