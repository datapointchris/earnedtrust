package earnedtrust

import (
	"fmt"
	"strings"
)

// HowTheShareFalls is a sentence saying how a sampled family's share falls past rung 1,
// rendered from its Rule.
func (f Family) HowTheShareFalls() string {
	shares := f.Rule.Shares()
	if len(shares) < 2 {
		return "That share holds while they agree."
	}
	lower := make([]string, 0, len(shares)-1)
	for _, share := range shares[1:] {
		lower = append(lower, Percent(share))
	}
	list := lower[len(lower)-1]
	if len(lower) > 1 {
		list = strings.Join(lower[:len(lower)-1], ", ") + " and " + list
	}
	return fmt.Sprintf("Each further %d agreeing answers in a row lower that share, to %s in turn.", f.Rule.Run, list)
}

// Percent writes a share as a person reads it: 10%, 1.25%.
func Percent(share float64) string {
	return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.2f", share*100), "0"), ".") + "%"
}
