package utils

import (
	"cmp"
	"runtime"
	"slices"
	"sync"

	"golang.org/x/exp/constraints"
)

type Item[K cmp.Ordered, V constraints.Unsigned] struct {
	Key   K
	Value V
}

// K is ordered type becasue we need to sort the keys
type SortedMapWithCounter[K cmp.Ordered, V constraints.Unsigned] struct {
	items map[K]V
	keys  []K
	mutex sync.RWMutex
}

func NewSortedMapWithCounter[K cmp.Ordered, V ~uint64]() *SortedMapWithCounter[K, V] {
	return &SortedMapWithCounter[K, V]{
		items: make(map[K]V),
		keys:  make([]K, 0),
	}
}

func (sm *SortedMapWithCounter[K, V]) Increment(key K) {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	if _, ok := sm.items[key]; !ok {
		sm.keys = append(sm.keys, key)
	}

	sm.items[key] = sm.items[key] + 1

}

func (sm *SortedMapWithCounter[K, V]) Get(key K) V {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()
	return sm.items[key]
}

func (sm *SortedMapWithCounter[K, V]) GetAllSorted(ascending bool) []Item[K, V] {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	if len(sm.keys) == 0 {
		return nil
	}
	slices.Sort(sm.keys)

	if !ascending {
		slices.Reverse(sm.keys)
	}

	threadsNumber := runtime.GOMAXPROCS(0)

	items := make([]Item[K, V], len(sm.keys))
	wg := sync.WaitGroup{}
	offset := 0
	for chunk := range slices.Chunk(sm.keys, threadsNumber) {
		wg.Add(1)
		go func(chunk []K, offset int) {
			defer wg.Done()
			for index, key := range chunk {
				items[index+offset] = Item[K, V]{
					Key:   key,
					Value: sm.items[key],
				}
			}
		}(chunk, offset)
		offset += len(chunk)
	}
	wg.Wait()

	return items
}
