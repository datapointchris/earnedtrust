package earnedtrust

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

// paceRules is every pace beside the Rule it climbs by, slowest first. Paces, PaceRule and
// IsPace all read it, so a pace added here is listed, looked up and recognized at once.
var paceRules = []struct {
	pace Pace
	rule Rule
}{
	{PaceCautious, Rule{Run: CostlyUndo, First: 0.25, Lower: 0.75, Floor: 0.05, MaxOpen: 10}},
	{PaceStandard, Rule{Run: CheapUndo, First: 0.10, Lower: 0.5, Floor: 0.0125, MaxOpen: 10}},
}

// Paces is every pace, slowest first.
func Paces() []Pace {
	paces := make([]Pace, 0, len(paceRules))
	for _, p := range paceRules {
		paces = append(paces, p.pace)
	}
	return paces
}

// ruleOf is the Rule pace climbs by, and false where pace names none.
func ruleOf(pace Pace) (Rule, bool) {
	for _, p := range paceRules {
		if p.pace == pace {
			return p.rule, true
		}
	}
	return Rule{}, false
}

// PaceRule is the Rule pace climbs by, and DefaultPace's where pace names none.
func PaceRule(pace Pace) Rule {
	if rule, ok := ruleOf(pace); ok {
		return rule
	}
	rule, _ := ruleOf(DefaultPace)
	return rule
}

// IsPace reports a name of one of Paces.
func IsPace(name string) bool {
	_, ok := ruleOf(Pace(name))
	return ok
}

const paceFlagSuffix = ".pace"

// PaceFlag is the flag naming the pace a Paced family climbs at.
func (f Family) PaceFlag() string { return f.flagKey(paceFlagSuffix) }

// NameOfPaceFlag is the family name a PaceFlag key in namespace names, and false for a key of
// any other shape.
func NameOfPaceFlag(namespace, key string) (string, bool) {
	return nameOfFlagKey(namespace, key, paceFlagSuffix)
}

// AtPace is f climbing at the pace named, which a run froze from f's PaceFlag. A Paced family
// climbs by PaceRule's Rule for the name, DefaultPace's where the name is unset or names no
// pace, whatever Rule it declares. A family that is not Paced keeps the Rule it declares.
// Rule.Standing folds the same decisions under whichever Rule is in force. So after a change
// of pace, the same answers place the family on a rung of the new Rule, with nothing reset.
func (f Family) AtPace(name string) Family {
	if !f.Paced {
		return f
	}
	f.Rule = PaceRule(Pace(name))
	return f
}
