package party

import (
	"strings"
)

// A Bouncer accepts guests to a party and reject everyone else.
type Bouncer struct {
	guests []string
}

// NewBouncer returns a new Bouncer whose list of case-insensitive guest
// names is guests.
func NewBouncer(guests ...string) Bouncer {
	set := make(map[string]struct{})
	for _, guest := range guests {
		set[strings.ToLower(guest)] = struct{}{}
	}
	normalized := make([]string, 0, len(set))
	for guest := range set {
		normalized = append(normalized, guest)
	}
	return Bouncer{guests: normalized}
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
	var accepted []string
	if csv == "" {
		return "", true
	}
	names := strings.Split(csv, ",")
	for _, name := range names {
		if len(accepted) > 0 && name <= accepted[len(accepted)-1] {
			return "", false
		}
		var found bool
		for _, guest := range b.guests {
			guest := strings.ToLower(guest)
			if name == guest {
				found = true
				accepted = append(accepted, guest)
				break
			}
		}
		if !found {
			return "", false
		}
	}
	return strings.Join(accepted, ","), true
}
