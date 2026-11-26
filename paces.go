package earnedtrust

import (
	"slices"
	"strings"
)

// Pace names one set of a Rule's climb numbers, so a family whose declaration is Paced moves
// between them by a flag rather than a release. A name keeps the numbers consistent with each
// other, so a typo cannot promote a family at once.
type Pace string

// The paces. A straight run of n agreements bounds the wrong rate at 1 - 0.05^(1/n) with 95%
// confidence, so cautious asks to promote under 9.5% and standard under 25.9%.
const (
	PaceCautious Pace = "cautious"
	PaceStandard Pace = "standard"
)

// DefaultPace is the pace a Paced family climbs at until its flag names another.
const DefaultPace = PaceCautious

var paceRules = map[Pace]Rule{
	PaceCautious: {Run: CostlyUndo, First: 0.25, Lower: 0.75, Floor: 0.05, MaxOpen: 10},
	PaceStandard: {Run: CheapUndo, First: 0.10, Lower: 0.5, Floor: 0.0125, MaxOpen: 10},
}

// Paces is every pace, slowest first.
func Paces() []Pace { return []Pace{PaceCautious, PaceStandard} }

// PaceRule is the Rule pace climbs by, and DefaultPace's where pace names none.
func PaceRule(pace Pace) Rule {
	if rule, ok := paceRules[pace]; ok {
		return rule
	}
	return paceRules[DefaultPace]
}

// IsPace reports a name of one of Paces.
func IsPace(name string) bool { return slices.Contains(Paces(), Pace(name)) }

const paceFlagSuffix = ".pace"

// PaceFlag is the flag naming the pace a Paced family climbs at.
func (f Family) PaceFlag() string { return f.Namespace + "." + f.Name + paceFlagSuffix }

// NameOfPaceFlag is the family name a PaceFlag key in namespace names, and false for a key of
// any other shape.
func NameOfPaceFlag(namespace, key string) (string, bool) {
	rest, ok := strings.CutPrefix(key, namespace+".")
	if !ok {
		return "", false
	}
	name, ok := strings.CutSuffix(rest, paceFlagSuffix)
	return name, ok && name != ""
}

// AtPace is f climbing at the pace named, which a run froze from f's PaceFlag. A family that
// is not Paced, or a name of no pace, keeps the Rule f declares. Rule.Standing folds the same
// decisions under whichever Rule is in force. So after a change of pace, the same answers
// place the family on a rung of the new Rule, with nothing reset.
func (f Family) AtPace(name string) Family {
	if !f.Paced || !IsPace(name) {
		return f
	}
	f.Rule = PaceRule(Pace(name))
	return f
}
