package earnedtrust_test

import (
	"math"
	"strconv"
	"testing"

	"github.com/datapointchris/earnedtrust"
)

// One ladder judges a family a person checks and a scheduled check nobody does, each by
// the rule its use declares. The family climbs only past a person's yes: every answer is
// checked until ten agree in a row, then 10%, halved by each further ten down to 1.25%,
// with at most ten checks open. The scheduled check climbs on its own: each quiet run
// halves the share that runs, down to an eighth, so its interval stretches to at most
// eight times. One disagreement sends either back to every one.
func TestAFamilyAndAScheduledCheckClimbOneLadderEachByItsOwnRule(t *testing.T) {
	join := func(parts ...[]earnedtrust.Decision) []earnedtrust.Decision {
		var out []earnedtrust.Decision
		for _, p := range parts {
			out = append(out, p...)
		}
		return out
	}
	repeat := func(n int, d earnedtrust.Decision) []earnedtrust.Decision {
		out := make([]earnedtrust.Decision, n)
		for i := range out {
			out[i] = d
		}
		return out
	}
	agree := func(n int, promoted bool) []earnedtrust.Decision {
		return repeat(n, earnedtrust.Decision{ByPerson: true, Agreed: true, Promoted: promoted})
	}
	disagree := []earnedtrust.Decision{{ByPerson: true, Disagreed: true, Promoted: true}}
	sessionAgrees := []earnedtrust.Decision{{Agreed: true}}

	family := earnedtrust.Family{
		Namespace: earnedtrust.TrustNamespace, Name: "already-done",
		Rule:    earnedtrust.Rule{Run: earnedtrust.CheapUndo, First: 0.10, Lower: 0.5, Floor: 0.0125, MaxOpen: 10},
		Sampled: true,
	}
	familyCases := []struct {
		name      string
		decisions []earnedtrust.Decision
		promoted  bool
		share     float64
		earned    bool
	}{
		{"nine agreeing answers check every answer", agree(9, false), false, 1, false},
		{"a session's agreement counts for nothing", join(agree(9, false), sessionAgrees), false, 1, false},
		{"ten earn the request and still check every answer", agree(10, false), false, 1, true},
		{"promotion checks 10%", agree(10, false), true, 0.10, false},
		{"answers before promotion do not climb past it", agree(25, false), true, 0.10, false},
		{"ten more halve it", join(agree(10, false), agree(10, true)), true, 0.05, false},
		{"twenty more halve it again", join(agree(10, false), agree(20, true)), true, 0.025, false},
		{"forty in all reach the floor", join(agree(10, false), agree(30, true)), true, 0.0125, false},
		{"the floor holds", join(agree(10, false), agree(80, true)), true, 0.0125, false},
		{"one disagreement checks every answer again", join(agree(10, false), agree(30, true), disagree), true, 1, false},
		{"ten after it climb back to 10% with no new request", join(agree(10, false), agree(30, true), disagree, agree(10, true)), true, 0.10, false},
		{"a disagreement before promotion restarts the run", join(agree(9, false), disagree, agree(9, false)), false, 1, false},
	}
	for _, c := range familyCases {
		t.Run("family: "+c.name, func(t *testing.T) {
			got := family.Standing(c.decisions, c.promoted)
			if got.Share != c.share || got.Earned != c.earned {
				t.Errorf("standing = %+v, want share %v and earned %v", got, c.share, c.earned)
			}
		})
	}

	scheduled := earnedtrust.Rule{Run: 1, First: 0.5, Lower: 0.5, Floor: 1.0 / 8}
	quiet, reset := earnedtrust.Decision{Agreed: true}, earnedtrust.Decision{Disagreed: true}
	scheduledCases := []struct {
		name      string
		decisions []earnedtrust.Decision
		times     int
	}{
		{"no run reads at its interval", nil, 1},
		{"a quiet run doubles it", repeat(1, quiet), 2},
		{"three reach eight times", repeat(3, quiet), 8},
		{"eight times holds", repeat(5, quiet), 8},
		{"a run that is not quiet resets it", join(repeat(3, quiet), repeat(1, reset)), 1},
		{"two quiet after it read at four times", join(repeat(3, quiet), repeat(1, reset), repeat(2, quiet)), 4},
	}
	for _, c := range scheduledCases {
		t.Run("scheduled: "+c.name, func(t *testing.T) {
			got := scheduled.Standing(c.decisions, false)
			if times := int(math.Round(1 / got.Share)); times != c.times {
				t.Errorf("standing = %+v reads at %d times its interval, want %d", got, times, c.times)
			}
		})
	}
	floor := family.Standing(join(agree(10, false), agree(30, true)), true)
	checked, open := 0, 0
	const answers = 20000
	for i := range answers {
		switch floor.Handle("member-"+strconv.Itoa(i), open) {
		case earnedtrust.HandlingCheck:
			checked++
		case earnedtrust.HandlingWait:
			t.Fatalf("member %d waits with %d checks open", i, open)
		}
	}
	if share := float64(checked) / answers; share < 0.010 || share > 0.015 {
		t.Errorf("the floor checked %.4f of %d answers, want about %.4f", share, answers, family.Rule.Floor)
	}
	every := family.Standing(nil, false)
	if got := every.Handle("member-1", family.Rule.MaxOpen-1); got != earnedtrust.HandlingCheck {
		t.Errorf("with %d open, a check is %s, want filed", family.Rule.MaxOpen-1, got)
	}
	if got := every.Handle("member-1", family.Rule.MaxOpen); got != earnedtrust.HandlingWait {
		t.Errorf("with %d open, a check is %s, want it to wait", family.Rule.MaxOpen, got)
	}
}

// Twelve straight yeses on a promoted family hold rung 0 at cautious, whose Run is 30, and
// place it on rung 1 at standard, whose Run is 10. A name of no pace keeps the default.
func TestMovingThePaceToStandardPlacesTheFamilyOnTheRungItsAnswersEarn(t *testing.T) {
	family := earnedtrust.Family{Namespace: earnedtrust.TrustNamespace, Name: "rewrites", Rule: earnedtrust.PaceRule(earnedtrust.DefaultPace), Paced: true, Sampled: true}
	yeses := make([]earnedtrust.Decision, 12)
	for i := range yeses {
		yeses[i] = earnedtrust.Decision{ByPerson: true, Agreed: true, Promoted: true}
	}
	if s := family.AtPace(string(earnedtrust.PaceCautious)).Standing(yeses, true); s.Rung != 0 || s.Share != 1 {
		t.Errorf("cautious stands %+v, want rung 0 checking every rewrite", s.Standing)
	}
	if s := family.AtPace(string(earnedtrust.PaceStandard)).Standing(yeses, true); s.Rung != 1 || s.Share != 0.10 || s.Run != 2 {
		t.Errorf("standard stands %+v, want rung 1 at 10%% with two answers toward rung 2", s.Standing)
	}
	if family.AtPace("brisk").Rule != earnedtrust.PaceRule(earnedtrust.PaceCautious) || family.PaceFlag() != "trust.rewrites.pace" {
		t.Errorf("an unknown pace climbs by %+v under %s", family.AtPace("brisk").Rule, family.PaceFlag())
	}
}
