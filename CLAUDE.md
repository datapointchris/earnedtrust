# earnedtrust — Claude Code instructions

A Go library with no `main` package, shipped as git tags. It holds the earned-trust ladder and
the seeded draw that samples from it. The README states the plan and its numbers.

## Constraints that must not regress

- **A major here is an outage rather than a version**, because the module path carries no `/vN`
  suffix. A breaking change ships as a minor while the module is on 0.x.
- **It imports only the standard library.** Every caller pays for a dependency added here.
- **It knows nothing of its callers.** A decision, a rule and a family are generic. Where a
  caller keeps its checks, its flags and its requests to stop asking is the caller's.
- **`seededhash.Fraction` keeps its hash.** Every caller's sampled members are placed by it, so a
  new hash moves which answers are checked and which arm each experiment unit lands in.
- **One disagreement always returns a use to rung 0.** Demoting only once a recent window falls
  below a rate, which is closer to CSP-2, leaves a use that is wrong 5% of the time unchecked
  for longer.
