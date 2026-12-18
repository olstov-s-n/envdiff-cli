package envfile

import "sort"

// Status names one kind of difference between two files.
type Status string

// Supported difference statuses.
const (
	Added   Status = "added"
	Removed Status = "removed"
	Changed Status = "changed"
)

// Change records how a key differs between the left and right files.
type Change struct {
	Key    string
	Status Status
	Left   string
	Right  string
}

// Result holds differences sorted by key.
type Result struct {
	Changes []Change
}

// Counts tallies changes per status.
func (r Result) Counts() map[Status]int {
	counts := map[Status]int{Added: 0, Removed: 0, Changed: 0}
	for _, change := range r.Changes {
		counts[change.Status]++
	}
	return counts
}

// Filter keeps only the changes whose status is listed.
func (r Result) Filter(statuses ...Status) Result {
	if len(statuses) == 0 {
		return r
	}
	keep := make(map[Status]bool, len(statuses))
	for _, status := range statuses {
		keep[status] = true
	}
	filtered := Result{}
	for _, change := range r.Changes {
		if keep[change.Status] {
			filtered.Changes = append(filtered.Changes, change)
		}
	}
	return filtered
}

// Compare returns the key level differences between left and right.
func Compare(left, right *File) Result {
	result := Result{}
	for _, entry := range left.Entries {
		other, ok := right.Lookup(entry.Key)
		switch {
		case !ok:
			result.Changes = append(result.Changes, Change{Key: entry.Key, Status: Removed, Left: entry.Value})
		case other.Value != entry.Value:
			result.Changes = append(result.Changes, Change{Key: entry.Key, Status: Changed, Left: entry.Value, Right: other.Value})
		}
	}
	for _, entry := range right.Entries {
		if _, ok := left.Lookup(entry.Key); !ok {
			result.Changes = append(result.Changes, Change{Key: entry.Key, Status: Added, Right: entry.Value})
		}
	}
	sort.Slice(result.Changes, func(i, j int) bool { return result.Changes[i].Key < result.Changes[j].Key })
	return result
}
