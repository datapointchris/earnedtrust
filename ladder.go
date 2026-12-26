package earnedtrust

import (
	"strings"

	"github.com/datapointchris/earnedtrust/seededhash"
)

// Rule is how one use of the ladder judges what it checks less: what climbs a rung,
// the share still checked on each, and how many checks may wait at once. A
// disagreement sends a use back to rung 0, where Rule.Standing checks every judgment.
// What counts as a disagreement is the use's own: its caller sets Decision.Disagreed
// where it maps its judgments, as a scheduled check does for a run that found something.
type Rule struct {
	// Run is the straight run of agreeing judgments that climbs one rung: one quiet run
	// for a scheduled check, CheapUndo or CostlyUndo answers for a family a person checks.
	Run int
	// ByPerson counts only a person's agreement toward Run, so an agent cannot promote
	// itself. Without it every agreement counts, as a scheduled check's quiet run does.
	ByPerson bool
	// PersonPromotes holds rung 1 until a person says yes, once Run earned asking.
	// Without it Run alone climbs from rung 0.
	PersonPromotes bool
	// First is the share checked on rung 1. Each rung above multiplies it by Lower,
	// down to Floor at TopRung.
	First float64
	Lower float64
	Floor float64
	// MaxOpen is how many checks may wait on a person at once. Its zero admits none, so
	// a family that leaves it out files no check rather than every one.
	MaxOpen int
}

// Standing is where one use stands on its ladder, in the shape every use reads.
type Standing struct {
	// Rung is 0 while every judgment is checked, 1 at its rule's First, and each rung
	// above lowers the share, to its rule's Floor at TopRung.
	Rung int `json:"rung"`
	// Run is the straight run of agreeing judgments on the rung, and StraightRun the one
	// since the last disagreement, across rungs.
	Run         int `json:"run"`
	StraightRun int `json:"straight_run"`
	// Share is the share of judgments still checked.
	Share float64 `json:"share"`
}

// Start is where every use starts, and where a disagreement sends it: rung 0, every
// judgment checked.
func (r Rule) Start() Standing { return Standing{Share: 1} }

// ShareAt is the share of judgments checked on rung.
func (r Rule) ShareAt(rung int) float64 {
	if rung <= 0 {
		return 1
	}
	share := r.First
	for range rung - 1 {
		share *= r.Lower
	}
	return max(share, r.Floor)
}

// TopRung is the rung where the share stops falling, at Floor.
func (r Rule) TopRung() int {
	rung := 1
	for r.ShareAt(rung) > r.Floor && r.ShareAt(rung+1) < r.ShareAt(rung) {
		rung++
	}
	return rung
}

// Shares is the share checked on each rung from 1 to TopRung, for text that describes
// the ladder from the rule it runs.
func (r Rule) Shares() []float64 {
	top := r.TopRung()
	out := make([]float64, 0, top)
	for rung := 1; rung <= top; rung++ {
		out = append(out, r.ShareAt(rung))
	}
	return out
}

// Next is where a use at s stands after one more decision. A disagreement sends it to
// rung 0. An agreement that counts raises its run, and a run of r.Run climbs a rung, up
// to TopRung. Under PersonPromotes a use leaves rung 0 only where it was promoted when
// the decision was made, so its answers climb past a person's yes and never to it.
func (r Rule) Next(s Standing, d Decision) Standing {
	if r.PersonPromotes {
		s = r.promote(s, d.Promoted)
	}
	switch {
	case d.Disagreed:
		return r.Start()
	case r.counts(d):
		s.Run++
		s.StraightRun++
		if (s.Rung > 0 || !r.PersonPromotes) && s.Rung < r.TopRung() && r.reached(s.Run) {
			s.Rung, s.Run = s.Rung+1, 0
		}
	}
	s.Share = r.ShareAt(s.Rung)
	return s
}

// promote climbs a use on rung 0 to rung 1 where a person had promoted it and its run
// reached r.Run.
func (r Rule) promote(s Standing, promoted bool) Standing {
	if s.Rung == 0 && promoted && r.reached(s.Run) {
		s.Rung, s.Run, s.Share = 1, 0, r.ShareAt(1)
	}
	return s
}

// reached reports a straight run long enough to climb a rung under r, or to earn a request
// to stop asking. Next, promote and Family.Standing all ask it.
func (r Rule) reached(run int) bool { return run >= r.Run }

// counts is an agreement that raises the run under r.
func (r Rule) counts(d Decision) bool { return d.Agreed && !d.Disagreed && (d.ByPerson || !r.ByPerson) }

// Standing is where a use stands after decisions, oldest first. promoted is whether a
// person has promoted it now, which only a rule with PersonPromotes reads. Unpromoted,
// such a use checks every judgment, and its run is its straight run, which earns it a
// request to stop asking. Promoted, a straight run of r.Run at rung 0 climbs back to
// rung 1 with no new request, because the promotion already holds a person's word.
func (r Rule) Standing(decisions []Decision, promoted bool) Standing {
	s := r.Start()
	for _, d := range decisions {
		s = r.Next(s, d)
	}
	if !r.PersonPromotes {
		return s
	}
	if !promoted {
		return Standing{Run: s.StraightRun, StraightRun: s.StraightRun, Share: 1}
	}
	return r.promote(s, true)
}

// Deciding is how many of decisions, newest first, decide a use's rung and share: through
// the newest disagreement, or, under a rule no person promotes, through the agreement
// whose run reaches TopRung. No older decision moves either, so a reader may leave them
// unread.
func (r Rule) Deciding(newestFirst []Decision) int {
	s, top := r.Start(), r.TopRung()
	for i, d := range newestFirst {
		if d.Disagreed {
			return i + 1
		}
		if s = r.Next(s, d); !r.PersonPromotes && s.Rung == top {
			return i + 1
		}
	}
	return len(newestFirst)
}

// TrustNamespace is the namespace of a family whose flags were not published under
// another before it was declared.
const TrustNamespace = "trust"

// Family is one group of a bot's answers that earns its way out of asking, as its
// caller declares it.
type Family struct {
	// Namespace and Name key the family's flags, <namespace>.<name>.automatic and
	// <namespace>.<name>.pace, and whatever else its caller files about the family. A
	// caller whose flags were published before it declared a family keeps their
	// namespace, and any other family takes TrustNamespace.
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	// Rule is the ladder its answers climb, and its Run the threshold: CheapUndo or
	// CostlyUndo. A family's answers climb as ByPerson and PersonPromotes whatever it
	// declares, so it declares neither.
	Rule Rule `json:"rule"`
	// Paced declares the family's PaceFlag, whose variant names the pace its Rule climbs
	// at. AtPace sets its Rule to the pace in force, DefaultPace's where the name is unset
	// or names no pace, whatever Rule it declares.
	Paced bool `json:"paced,omitempty"`
	// RunKinds is each run kind whose launch freezes the family's AutomaticFlag, which
	// are the runs that file its checks or carry its answers out alone.
	RunKinds []string `json:"run_kinds"`
	// Sampled is a promoted family still putting a share of its answers to a person,
	// down the ladder. An unsampled family carries every answer out alone once
	// promoted, and leaves a wrong one to the undo its caller keeps.
	Sampled bool `json:"sampled"`
	// Answers names the family's answers as a plural noun, such as "rank changes".
	Answers string `json:"answers"`
	// Alone is what its answers do when carried out with nobody asked, as a plural
	// verb phrase, such as "apply" or "complete their issues".
	Alone string `json:"alone"`
	// Counted is a sentence saying where a reader finds the answers its count read.
	Counted string `json:"counted"`
}

const automaticFlagSuffix = ".automatic"

// The variants of a family's AutomaticFlag. On is a person's word that the family
// carries out alone the answers its ladder does not sample.
const (
	AutomaticOn  = "on"
	AutomaticOff = "off"
)

// AutomaticFlag is the flag a person's yes sets on to promote the family.
func (f Family) AutomaticFlag() string { return f.flagKey(automaticFlagSuffix) }

// NameOfFlag is the family name an AutomaticFlag key in namespace names, and false for
// a key of any other shape.
func NameOfFlag(namespace, key string) (string, bool) {
	return nameOfFlagKey(namespace, key, automaticFlagSuffix)
}

// Key is the family's identity, <namespace>.<name>. Its flag keys start with it, and its
// standing carries it as the seed of the draw that samples its answers.
func (f Family) Key() string { return f.Namespace + "." + f.Name }

// flagKey is the key of the family's flag that ends in suffix. Every family flag's key is
// built here and parsed by nameOfFlagKey, so the two hold the layout between them.
func (f Family) flagKey(suffix string) string { return f.Key() + suffix }

// nameOfFlagKey is the family name in a key that flagKey built in namespace with suffix,
// and false for a key of any other shape.
func nameOfFlagKey(namespace, key, suffix string) (string, bool) {
	rest, ok := strings.CutPrefix(key, namespace+".")
	if !ok {
		return "", false
	}
	name, ok := strings.CutSuffix(rest, suffix)
	return name, ok && name != ""
}

// FamilyStanding is a family's Standing, with what a person's part in its rule adds.
type FamilyStanding struct {
	// Family is the family's Key, which seeds the draw that samples its answers.
	Family    string `json:"family"`
	Threshold int    `json:"threshold"`
	// Promoted is a person's word that the family may stop asking, read from its flag.
	Promoted bool `json:"promoted"`
	Standing
	// Earned is a family not yet promoted whose straight run reached its threshold,
	// which is owed one request asking a person to let it stop asking.
	Earned bool `json:"earned"`
	// MaxOpen is how many of its checks may wait on a person at once.
	MaxOpen int `json:"max_open"`
}

// ladder is the family's Rule as its answers climb it: only a person's agreement
// counts, so an agent cannot promote itself, and rung 1 waits on a person's yes.
func (f Family) ladder() Rule {
	r := f.Rule
	r.ByPerson, r.PersonPromotes = true, true
	return r
}

// Standing reads where the family stands from its decisions, oldest first, and from
// whether a person has promoted it, under its ladder. A promoted family that is not
// Sampled puts none of its answers to a person.
func (f Family) Standing(decisions []Decision, promoted bool) FamilyStanding {
	ladder := f.ladder()
	s := ladder.Standing(decisions, promoted)
	if promoted && !f.Sampled {
		s.Share = 0
	}
	return FamilyStanding{
		Family: f.Key(), Threshold: f.Rule.Run, Promoted: promoted, Standing: s,
		Earned: !promoted && ladder.reached(s.Run), MaxOpen: f.Rule.MaxOpen,
	}
}

// Handling is what a family does with one member's answer.
type Handling string

const (
	// HandlingCheck files the answer for a person to agree or disagree with.
	HandlingCheck Handling = "check"
	// HandlingAlone carries the answer out with nobody asked, which only a promoted
	// family's unsampled answer may.
	HandlingAlone Handling = "alone"
	// HandlingWait leaves an answer the ladder samples until the family has room for
	// another open check.
	HandlingWait Handling = "wait"
)

// Handle is what the family does with one answer, named by member, with open of its
// checks already waiting on a person. Whether member is sampled depends on member
// alone, so a run repeated over the same answers handles each the same way. A member
// names one answer rather than what it is about, so a second answer about the same
// thing draws again.
func (s FamilyStanding) Handle(member string, open int) Handling {
	switch {
	case !s.samples(member):
		return HandlingAlone
	case open >= s.MaxOpen:
		return HandlingWait
	}
	return HandlingCheck
}

// samples reports member among the share of answers put to a person, by a draw that
// repeats.
func (s FamilyStanding) samples(member string) bool {
	return s.Share >= 1 || seededhash.Fraction(s.Family, member) < s.Share
}
