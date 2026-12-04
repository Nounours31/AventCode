package day1

import "sort"

// Entry represents one key-value pair from an integer map.
type Entry struct {
	Key   int
	Value int
}

// SortByValue returns the map entries ordered by descending value.
// Entries with equal values are ordered by ascending key.
func SortByValue(values map[int]int) []Entry {
	entries := make([]Entry, 0, len(values))
	for key, value := range values {
		entries = append(entries, Entry{Key: key, Value: value})
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Value == entries[j].Value {
			return entries[i].Key < entries[j].Key
		}
		return entries[i].Value > entries[j].Value
	})

	return entries
}
