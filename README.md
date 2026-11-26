# earnedtrust

Check fewer of a bot's judgments while it keeps proving right, and check every one again the
moment it is wrong.

A use declares a `Rule`. Every judgment is checked until a straight run of agreeing checks
reaches the rule's `Run`. Then only a share is checked, and each further straight run lowers
the share. One disagreement sends the use back to checking every judgment.

It is a library with no `main` package, and it imports only the standard library.

## Install

```bash
go get github.com/datapointchris/earnedtrust@latest   # a tagged module; there is no binary
```

## The ladder is a multi-level continuous sampling plan

This is Lieberman and Solomon's multi-level continuous sampling plan (1955), built on Dodge's
CSP-1 (1943). CSP-1 inspects every unit until a run of them in a row pass, then inspects a
fraction, and returns to every unit on one failure. The multi-level plan adds rungs, so each
further run of passes lowers the fraction again. Skip-lot sampling (ISO 2859-3) is the same
idea where the unit is a whole lot.

| Rung | Share checked | Reached by |
| --- | --- | --- |
| 0 | every judgment | the start, and any disagreement |
| 1 | `First` | a straight run of `Run` agreements |
| each further rung | the rung below times `Lower` | a further straight run of `Run` |
| `Rule.TopRung()` | `Floor` | the last climb, and it stays there |

- **A disagreement on any checked judgment sends the use back to rung 0.**
- **A seeded draw picks which judgments are checked.** `seededhash.Fraction(seed, member)`
  places each member in [0, 1). A member is checked when its place falls under the share, so a
  rerun over the same members checks the same ones.
- **`MaxOpen` caps how many checks may wait on a person at once.** A sampled judgment past that
  waits for a later run. Its zero admits no check, so a rule that leaves it out files none.

## The threshold is the run that a wrong answer's cost earns

A straight run of n agreements bounds the true wrong rate at 1 − 0.05^(1/n) with 95%
confidence.

| Constant | Run | Wrong rate still allowed at 95% | For |
| --- | --- | --- | --- |
| `CheapUndo` | 10 | 25.9% | a wrong answer that is cheap to take back, such as reopening an issue |
| `CostlyUndo` | 30 | 9.5% | a wrong answer that costs more to take back |

Two named paces each bundle a whole rule. A family declared `Paced` moves between them by its
`PaceFlag` rather than by a release.

| Pace | Run | For |
| --- | --- | --- |
| `cautious`, the default | `CostlyUndo` | a family whose wrong answer costs more to take back |
| `standard` | `CheapUndo` | a family whose wrong answer is cheap to take back |

`PaceRule(pace)` is the `Rule` a pace climbs by, with its `First`, `Lower`, `Floor` and `MaxOpen`.
`rule.Shares()` is the share checked on each rung from 1, and `family.HowTheShareFalls()` words
that ladder for a person.

## A family that a person checks climbs only past that person's yes

`Family` is a group of a bot's answers that earns its way out of asking. It forces two settings
onto its rule:

- **Only a person's agreement counts** (`ByPerson`), so an agent cannot promote itself.
- **Rung 1 waits on a person's yes** (`PersonPromotes`). Once the straight run reaches `Run`,
  `FamilyStanding.Earned` says the family is owed one request to stop asking. The caller keeps
  that yes in the family's `AutomaticFlag`, `<namespace>.<name>.automatic`.

`Sampled` decides what promotion means. A sampled family still puts a falling share of its
answers to a person. An unsampled one carries every answer out alone. Its caller then undoes a
wrong one.

```go
family := earnedtrust.Family{
    Namespace: earnedtrust.TrustNamespace, Name: "already-done",
    Rule:      earnedtrust.PaceRule(earnedtrust.PaceStandard),
    Sampled:   true,
    Answers:   "already-done verdicts", Alone: "complete their issues",
}

// decisions: each check a person answered, oldest first; promoted: the family's AutomaticFlag
standing := family.Standing(decisions, promoted)
switch standing.Handle(answerID, openChecks) {
case earnedtrust.HandlingCheck: // put this answer to a person
case earnedtrust.HandlingAlone: // carry it out with nobody asked
case earnedtrust.HandlingWait:  // MaxOpen checks already wait on a person
}
```

`family.HowTheShareFalls()` and `earnedtrust.Percent` word the ladder for a person to read,
from the rule in force.

## A use that nobody checks climbs on its own

A rule with neither `ByPerson` nor `PersonPromotes` climbs on every agreement. A scheduled check
whose quiet runs stretch its interval is that shape. Each quiet run agrees, a run that finds
something disagrees, and the interval is the base divided by the share.

```go
rule := earnedtrust.Rule{Run: 1, First: 0.5, Lower: 0.5, Floor: 1.0 / 8}
s := rule.Standing(decisions, false) // a quiet run is {Agreed: true}, a finding {Disagreed: true}
interval := time.Duration(float64(base) / s.Share) // at most eight times the base
```

`Rule.Deciding` says how many of the newest decisions decide the share, so a reader can leave
the older ones unread.

## Versioning

Each release is a git tag that go-semantic-release cuts from the commit messages. The module
path carries no `/vN` suffix, so the module stays on 0.x and a breaking change ships as a minor.

## License

MIT
