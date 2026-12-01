# E-2707 analysis: why the plan is shaped this way

Mike answered these questions in E-2707's planning session on 2026-12-01.

- **Unprefixed scheme: the caller passes it (Q1 B).** A constraint string
  doesn't carry its scheme. The scheme comes from wherever the caller learned
  it: a manifest's type, a config field, or the tool being checked. Building one
  scheme into the language (git or SemVer) would make every other scheme's users
  write a prefix. Prefixes still let a string name its own scheme. Rejected:
  always git, always SemVer, and requiring a prefix on every constraint (which
  contradicts ED-1679).
- **Compare returns 0 for vendor builds of the same release (Q2 A).** That keeps
  Compare the scheme's own answer to "is this newer?", in line with SemVer §11
  and Mike's earlier vendor-build rule. Deterministic sorting comes from Sort's
  text tie-break, not from Compare. Each scheme still owns its ordering, so PEP
  440's Compare orders local versions as PEP 440 itself does. PEP 440's
  specifier rule, that a public specifier matches any local version, gives the
  vendor-build constraint behaviour. Rejected: having Compare break ties by
  text, which would report `2.50.1 < 2.50.1 (Apple Git-155)`.
- **git dev builds are treated like pre-releases in constraints (Q3 B).** An
  ordinary range matches only tagged releases, the same rule Mike chose for
  pre-releases. Rejected: letting ranges include untagged builds.
- **Each scheme supplies its own defaults (Q4 B).** Mike: each scheme has its
  own defaults, which must not conflict with dt.ParseVersion but are otherwise
  its own. The minimum component count is 3 for git and SemVer and 1 for PEP
  440, because PEP 440 itself defines `3.8 == 3.8.0`. That leaves ED-1679's
  "never pad" rule intact: the equality is PEP 440's, not ours.
- **Wildcard spellings are decided per syntax (Q5 C).** npm accepts `x`, `X`
  and `*` as npm does. git, SemVer and PEP 440 accept only `*` (PEP 440's own
  form is `.*`), so each of those has one spelling. Rejected: rejecting
  `x`/`X` everywhere, and accepting them everywhere.
- **Names (Q6 A, plus Mike's registry naming).** `Constraint`, `ParseConstraint`
  and `ConstraintArgs` avoid repeating the package name. Two registries,
  `SchemeRegistry` and `SyntaxRegistry`, each with a `Default…()`, name what
  they hold, because the package has two.
- **Four prefixed syntaxes (Q7 D, Q8 A).** `git:` and `semver:` use the default
  grammar, because neither scheme has a constraint syntax of its own. `pep440:`
  means PEP 440's own specifiers, so Python requirements paste in as written
  (`pep440:~=2.0` is valid; `pep440:2.0` is not). `npm:` means node-semver
  ranges under SemVer.
- **No text marshalling; JSON as an object (Q9 A, Q11 C, Q12 A, Q13 B, Q14 B).**
  A zero Version has no scheme to parse under, so text alone can't round-trip.
  `String()` gives the text, and reading it back takes the text plus a scheme.
  The JSON object carries its scheme, so it round-trips with no out-of-band
  knowledge.
  - `text` avoids `"version": {"version": …}`.
  - The derived fields (`major`, `minor`, `patch`, `detail`) are optional on
    input but must agree with `text`, which catches a hand-edit that missed one
    field.
  - Scheme-specific parts are nested under `detail`, so the top-level keys are
    the same for every scheme.
  - Rejected: a plain JSON string plus json/v2 unmarshalers that take the scheme
    at decode time. Mike judged it more complex, and it can't round-trip without
    out-of-band knowledge.
- **No collection type (Q10 B).** Compare returns an error, so
  `slices.SortFunc` can't use it directly. `Sort` and `Max` over plain slices
  give one correct way to sort without adding a type. Mike asked for the
  considered `Versions` type to be recorded in a comment, so the question needn't
  be reopened.

Settled before planning (task context, 2026-11-29):
- one public Version holding a dt.Version and a Scheme;
- unexported fields, set only by `Parse`, with the item being parsed first;
- a per-scheme detail value;
- comparing across schemes is an error;
- a value type, not a pointer, whose zero value makes every method error;
- built-in schemes are zero-size types, so `Typed[S]` can be added later;
- implementation here rather than wrapping osv-scalibr (E-2706).

**External prerequisite.** go-versions' `go.mod` has to require a published
go-dt that includes E-2708. On 2026-12-01, go-dt's `main` is 36 commits ahead of
`origin` and E-2708's commits are untagged. Mike pushes and tags go-dt. Until
then, development uses `go.work`.

**Ratings.**
- Complexity is high: three schemes, two registries, the default grammar with
  its vendor-build and pre-release rules, and two third-party constraint
  grammars (PEP 440 and node-semver).
- Risk is low: the module is new and nothing depends on it yet. Its first
  consumer, go-binaries E-2633, is still unplanned.
