# earnedtrust — Claude Code instructions

A Go library with no `main` package, shipped as git tags. It holds the earned-trust ladder and
the seeded draw that samples from it. The README states the plan and its numbers.

## Constraints that must not regress

- **It imports only the standard library.** Every caller pays for a dependency added here.
- **It knows nothing of its callers.** A decision, a rule and a family are generic. Where a
  caller keeps its checks, its flags and its requests to stop asking is the caller's.
- **`seededhash.Fraction` keeps its hash.** Every caller's sampled members are placed by it, so a
  new hash moves which answers are checked and which arm each experiment unit lands in.
- **One disagreement always returns a use to rung 0.** Demoting only once a recent window falls
  below a rate, which is closer to CSP-2, leaves a use that is wrong 5% of the time unchecked
  for longer.

## Never write the breaking-change trailer in a commit message

The words `BREAKING CHANGE` — either number, colon or not, subject or body — cut a major release
once this repo is past 0.x, and a major from v1 on is an outage rather than a version. On 0.x,
`allow-initial-development-versions` cuts them as a minor. `commit-analyzer-cz` matches them
unanchored against the raw message and ORs the result with any configured major rules. So no
`.semrelrc` rule could stop it, here or in one added later, and it majors even a `fix:` commit.

The module path carries no `/vN` suffix, so once a major exists `go install …@latest` cannot see it
and silently resolves the highest v1 instead — an installer comparing against the latest tag
reports the tool stale forever while installing nothing. Every already-installed binary is stranded
too: `goselfupdate` refuses a lower version and reports "already up to date". Recovery is a
reinstall on each machine, and it is not a rewrite — branch protection refuses one on `main`, and
the offending commit re-cuts the major on every push until a tag above it takes it out of range.

**The ban covers a commit that merely discusses the trailer.** One explaining this exact caveat cut
a fresh major on push. Name it some other way — "that marker" — and never quote it.

This repo carries no `.semrelrc`, so no commit subject maps to a major. Reaching 1.0 is dropping
`allow-initial-development-versions`, and v1 needs no path suffix. A deliberate v2 or later needs
a `.semrelrc` mapping `chore(release-major)` to a major. The same release adds `/v2` to the module
path, so `go install <module>/v2@latest` resolves the new tag. Without the suffix, that major is
the outage above.
