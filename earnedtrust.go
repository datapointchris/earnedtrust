// Package earnedtrust is the one ladder for checking less as something keeps proving
// right: a straight run of agreeing judgments, which any disagreement restarts, climbs
// to a falling share still checked. Each use declares the Rule it is judged by. A
// family of answers that a person checks climbs only past that person's yes, and a use
// that nobody checks, such as a scheduled check whose quiet runs stretch its interval,
// climbs on its own.
//
// This is a multi-level continuous sampling plan (Lieberman and Solomon, 1955), on
// Dodge's CSP-1, and skip-lot sampling (ISO 2859-3) where the lot is a reading: every
// judgment is checked until a straight run, then a share, and one disagreement sends
// the use back to every judgment.
package earnedtrust

// The thresholds a family's Rule declares as its Run: how long a straight run of
// agreeing decisions it needs. Ten straight agreements still allow a true wrong rate up to 25.9% at 95%
// confidence, and thirty allow 9.5%.
const (
	// CheapUndo is for a family whose wrong answer is cheap to take back, such as
	// reopening an issue.
	CheapUndo = 10
	// CostlyUndo is for a family whose wrong answer costs more to take back.
	CostlyUndo = 30
)

// Decision is one decision on a member of a family. Every list of them that this
// package takes runs oldest first.
type Decision struct {
	// ByPerson is false for an agent's decision, whose agreement never counts, or an
	// agent could promote itself.
	ByPerson bool
	Agreed   bool
	// Disagreed restarts the count whoever recorded it: a person's other answer, or a
	// reversal of one that landed. Only an agreement can raise the count, so a
	// disagreement nobody vouched for still costs the family its run.
	Disagreed bool
	// Promoted is a check filed while the family was promoted, so its answer climbs the
	// ladder rather than counting toward the promotion a person grants.
	Promoted bool
}

// StraightRun counts the agreeing decisions by a person since the last disagreement.
// A decision neither agreeing nor disagreeing, such as one that landed no answer,
// leaves the count where it was.
func StraightRun(decisions []Decision) int {
	return Rule{ByPerson: true}.Standing(decisions, false).StraightRun
}
