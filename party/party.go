package party

import (
	"maps"
	"slices"
	"strings"
)

// A Bouncer accepts guests to a party and reject everyone else.
type Bouncer struct {
	sortedGuests map[string]int
}

// NewBouncer returns a new Bouncer whose list of case-insensitive guest
// names is guests.
func NewBouncer(guests ...string) Bouncer {
	sortedGuests := make(map[string]int)
	for _, guest := range guests {
		sortedGuests[strings.ToLower(guest)] = 0 // for now
	}
	var pos int
	for _, guest := range slices.Sorted(maps.Keys(sortedGuests)) {
		sortedGuests[guest] = pos
		pos++
	}
	return Bouncer{sortedGuests: sortedGuests}
}

// Check reports whether csv is a list of comma-separated guest names that are
//   - unique,
//   - lowercase,
//   - sorted in lexicographical order.
//
// If so, it returns that list and true;
// otherwise, it returns the empty string and false.
// Check does not mutate b.
func (b Bouncer) Check(csv string) (string, bool) {
	if csv == "" {
		return "", true
	}
	lastPos := -1
	for name := range strings.SplitSeq(csv, ",") {
		pos, found := b.sortedGuests[name]
		if !found || pos <= lastPos {
			return "", false
		}
		lastPos = pos
	}
	return csv, true
}
