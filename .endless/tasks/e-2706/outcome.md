# E-2706 findings: prior art for go-versions

Sources: shallow clones (2026-11-29) of google/osv-scalibr (v0.5.4), package-url/vers-spec, hashicorp/go-version (1.9.0), Masterminds/semver (v3.4.0), golang.org/x/mod, aquasecurity/go-pep440-version, knqyf263/go-deb-version and renovatebot/renovate (lib/modules/versioning). I also read deps.dev/util/semver, the constraint library osv-scalibr itself uses, and git's own GIT-VERSION-GEN and versioncmp.c. Probe programs ran each Go library against the git-style strings. **[V]** marks a probe result; everything else comes from reading source.

## Recommendation

**Do not wrap osv-scalibr. Implement per-scheme types in go-versions**, and borrow designs and test vectors (not code) from the sources below. Six reasons:

1. **Dependency weight.** `semantic` imports only the stdlib, but it lives in osv-scalibr's root module, and no separate module exists. [V] Requiring it:
   - downloads a 162 MB module zip (391 MB unpacked);
   - puts 187 modules into the consumer's module graph, including bubbletea, lipgloss, containerd and go-git, so MVS can raise versions a consumer shares with it;
   - rewrites the consumer's `go` directive from `1.27.0` to `1.27.1`.
2. **No constraints.** `semantic` only compares (`Compare`, `CompareStr`). osv-scalibr matches vulnerabilities through OSV introduced/fixed/last_affected events (`rangeContainsVersion` in enricher/vulnmatch/osvlocal/internal/vulns/vulnerability.go), not a constraint syntax. go-versions would have to write the whole constraint layer anyway.
3. **No git scheme, and it misorders git strings.** [V]
   - Its "Go" (SemVer) ecosystem caps a version at 3 components and pushes extras into the build string, so it orders `2.45.1.1 < 2.45.1` and `2.45.1.windows.1 < 2.45.1`.
   - It treats `2.50.1 (Apple Git-155)` as older than `2.50.1`.
   - Debian and Maven order these strings the other way round. Its PyPI scheme falls back to "legacy" ordering. No ecosystem gives Mike's Q2 semantics, where a vendor build is the same release.
4. **Unparseable input succeeds silently.** [V]
   - `ParseSemverVersion`, `ParseMavenVersion`, `ParseRubyGemsVersion`, `ParseNuGetVersion` and `ParseRedHatVersion` have no error return.
   - `ParsePyPIVersion("garbage")` returns a nil error and a "legacy" version.
   - `"garbage" < "0.0.0"` and `"" == "0"` under Go/SemVer.
   - That conflicts with dt.Version's validated-type model.
5. **API stability.** osv-scalibr is v0.5.x. The package moved once already, from osv-scanner's `pkg/semantic`.
6. **License.** Apache-2.0 would allow wrapping. It is not the obstacle.

**deps.dev/util/semver is the closest Google library to what go-versions plans**, and it is the one to learn from most:
- It is a separate module with zero requirements (`go 1.23.4`), under Apache-2.0.
- It parses and matches constraints for Default, Cargo, Go, Maven, NPM, NuGet, PyPI, RubyGems and Composer. Constraints parse into a `Set` of `span`s with `Union` and `Intersect`.
- Its default pre-release rule is exactly Mike's Q3 option B (`span.contains` in span.go). It is still not a wrapping candidate:
  - it is only available as a pseudo-version (`v0.0.0-…`), so its API is unstable;
  - [V] it rejects `2.45.1.1`, `2.45.1.windows.1`, `2.46.0.rc0` and anything with a space, in every system except RubyGems and PyPI's 4-component case;
  - its RubyGems system orders `2.45.1.windows.1 < 2.45.1`;
  - it has no git scheme.

## Comparison table

| Library | Schemes | Constraints | Pre-release in constraints | Unparseable input | 4+ components / git strings [V] | License | Deps |
|---|---|---|---|---|---|---|---|
| osv-scalibr `semantic` | ~35 ecosystem names mapped onto 13 orderings (SemVer, PyPI, Debian, RedHat, Alpine, Maven, NuGet, RubyGems, Packagist, Pub, CRAN, Hackage) | none (compare only) | n/a | most parsers never error; PyPI falls back to "legacy" | All parse; none orders `.windows.N`, `(Apple Git-N)` or `.rcN` correctly | Apache-2.0 | stdlib, but inside a 187-module, 162 MB module that requires go 1.27.1 |
| deps.dev/util/semver | Default, Cargo, Go, Maven, NPM, NuGet, PyPI, RubyGems, Composer | per-system grammars; `||` (NPM), comma and space AND, `^ ~ ~> ~=`, wildcards, hyphen spans, Maven/NuGet intervals; Set algebra | Option B by default (a bound must be a pre-release of the same numbers); PyPI and NuGet have their own rules | errors with position text | Rejects most git strings | Apache-2.0 | none |
| hashicorp/go-version | loose, N numeric segments | `= != > < >= <= ~>`, comma AND only | Option B: a pre-release matches only a constraint carrying a pre-release with the same base segments (`prereleaseCheck` in constraint.go) | `fmt.Errorf`, no sentinels | Parses `2.45.1.1`; rejects the rest | MPL-2.0 | none |
| Masterminds/semver v3 | SemVer, 1–3 components, coerced | `= != > < >= <= ~ ~> ^`, `x X *`, hyphen ranges, space/comma AND, `||` | If any comparator in an AND group names a pre-release, every pre-release in range matches; `-0` idiom | sentinel errors | Rejects all but `2.46.0-rc0` | MIT | none |
| golang.org/x/mod/semver | strict SemVer with `v` | none | n/a | silent: invalid sorts lowest, and all invalid strings compare equal | Treats all as invalid | BSD-3 | stdlib |
| aquasecurity/go-pep440-version | PEP 440 | `== != < <= > >= ~= ===`, `.*`, comma or space AND, non-standard `||` | **Lacks PEP 440's default exclusion** (`1.5a1` satisfies `>=1.0`) [V]; only pypa's `<V` and `>V` special cases | xerrors error | n/a | Apache-2.0 | aquasecurity/go-version, x/xerrors |
| knqyf263/go-deb-version | dpkg | none | `~` sorts first | error, but too lenient (`_`, unicode, `1.0-`) | `2.45.1 < 2.45.1.windows.1 < 2.45.2`; rejects Apple | MIT | none |
| Renovate versioning | 47 schemes; `regex:<pattern>` is a parameterised prefix | per scheme; `generic-range` is AND only | varies; pep440 `matches` forces `prereleases:true` | generic `_compare` returns 1 in both directions (not a total order) | `git` means commit SHAs only; `loose` orders `.windows.1` below the release | **AGPL-3.0** | npm |

Copying code:
- hashicorp (MPL-2.0, file-level copyleft), Renovate (AGPL-3.0) and git's versioncmp.c (GPLv2/LGPL) are for learning only.
- The MIT and Apache-2.0 sources could be copied with attribution. The plan is to learn from them, not copy.

## Q2: package-url `vers` versus the planned syntax

- **Form.** `vers:<type>/<constraint>|<constraint>…`.
  - The type is lowercase ASCII letters, digits, `.` and `-`, and starts with a letter.
  - Only `npm` and `pypi` are registered, plus general types: `semver`, `intdot`, `lexicographic`, `datetime`, `all`, `none` and an unspecified `generic`.
  - The spec is in progress as an Ecma TC54 standard.
- **Comparators.**
  - A bare version means equality, and a leading `=` is an error. That matches our "no `=`" rule.
  - The others are `!= < <= > >=`, plus `*` alone for "all".
  - There is no `^`, `~` or wildcard inside a version.
- **`|` is neither AND nor OR.** The constraints must be sorted by version and de-duplicated, and must alternate between lower and upper bounds. They read as a sequence of intervals and points. `vers:npm/1.2.3|>=2.0.0|<5.0.0` means 1.2.3 or [2.0.0, 5.0.0).
  - Our grammar needs comma for AND and `||` for OR, and lets the author write them in any order.
  - Converting is mechanical: each `||` alternative becomes one interval, and the intervals are then sorted.
  - vers cannot express a pattern operand like `2.45.1.windows.*`.
- **No pre-release rule.** vers leaves pre-release handling to the type, so it gives no guidance on Q3.
- **Encoding.** Whitespace is forbidden, and `> < = ! * | %` inside a version must be percent-encoded. `2.50.1 (Apple Git-155)` would be written `2.50.1%20(Apple%20Git-155)`.
- **How close it is to the planned prefix registry.**
  - Both bind a constraint string to one scheme through a short prefix. vers uses `vers:type/`; we plan `npm:` with letters only.
  - Under a letters-only prefix rule, a vers string parses as prefix `vers` and body `npm/>=1.0.0|<2.0.0`. So vers could later be **one registered syntax** whose body names its own scheme, with no grammar collision. That is worth reserving the `vers` prefix for.
- **Test vectors.** vers-spec ships MIT-licensed JSON vectors: 1,765 comparisons, 166 equalities, 14 containment cases and 737 native-to-vers conversions, across npm, pypi, maven, nuget, gem, alpine, openssl and others. They are reusable test data.

## Q3: edge cases per library

The per-library detail is in the table above. These are the edge cases that matter for E-2707:
- **hashicorp:**
  - `1.2 == 1.2.0 == 1.2.0.0`.
  - Non-transitive pre-release bug [V]: `1.2.3.0-beta == 1.2.3`, yet `1.2.3-beta < 1.2.3`.
  - A leading-zero pre-release orders `-01 > -1`.
  - `~> 2` matches anything ≥ 2.
  - A bare version means exact.
- **Masterminds:**
  - A bare partial version is a range: `"1.2"` matches 1.2.5.
  - `~>` means tilde, the opposite of hashicorp: `~> 2.45` excludes 2.46.
  - Pre-release opt-in is per AND group and does not carry across `||` [V].
  - Constraints are capped at 512 bytes and 32 groups.
- **x/mod:**
  - Compares numbers as strings by length, so there is no overflow limit.
  - Breaks sort ties with `strings.Compare` for a deterministic order.
  - Its silent-invalid design is the anti-pattern to avoid.
- **go-pep440-version:**
  - Ports pypa's `cmpkey`, which is a good model for PEP 440 ordering.
  - Misses the default pre-release exclusion.
  - Has a latent `padVersion` bug (in specifier.go, where `rightRest` is built from `left`).
- **go-deb-version:** returns raw differences, not −1/0/1. It clamps numbers above int64, so two different huge numbers compare equal.
- **Renovate:**
  - Release-length policy differs by scheme: generic and pep440 say `2.1 == 2.1.0`; loose and deb say `2.1 < 2.1.0`; docker says `2.1 > 2.1.1`.
  - Its "compatibility" suffix concept (docker, and regex's `compatibility` group) is the nearest prior art to Q2 vendor builds: versions compare only within the same suffix.

## Q4: the first schemes and their ordering sources

1. **git** (first user: go-binaries E-2633). No library implements it. Ordering has to come from git itself:
   - **How git builds its version string.** GIT-VERSION-GEN runs `git describe --dirty --match="v[0-9]*"`, replaces every `-` with `.` and strips the leading `v`. That yields:
     - release `2.46.0`
     - release candidate `2.46.0.rc0`, from tag `v2.46.0-rc0`
     - a development build after a tag, `2.46.0.12.gabc1234` or `2.46.0.rc0.12.gabc1234`
     - optionally a `.dirty` suffix
   - **Vendor forms.**
     - Git for Windows tags `v2.45.1.windows.1`, giving `2.45.1.windows.N`.
     - Apple appends ` (Apple Git-N)`.
     - The `git version ` prefix comes before all of these and is the caller's to strip.
   - **git's own ordering.** `tag --sort=version:refname` is glibc strverscmp. That would order `2.46.0 < 2.46.0-rc0` unless the `versionsort.suffix` config marks `-rc` as a pre-release. So git itself has no fixed pre-release rule; go-versions must define one.
   - **Required order:** `2.46.0.rc0 < 2.46.0.rc1 < 2.46.0 < 2.46.0.N.gHASH < 2.46.1`.
     - Compare `rcN` numerically, so `rc10 > rc9`. SemVer §11 would compare it lexically.
     - Treat `.windows.N` and `(Apple Git-N)` as builds of the release, per Q2: unordered against the plain release unless the constraint is qualified.
2. **SemVer 2.0.0.** Use the §11 precedence and the spec's own test sequence: `alpha < alpha.1 < alpha.beta < beta < beta.2 < beta.11 < rc.1 < release`. Build metadata never affects order. Compare numbers as strings by length, as x/mod does, to avoid overflow. Leading zeros are invalid.
3. **PEP 440.** Use pypa/packaging's `cmpkey`: epoch, release with trailing zeros dropped, pre, post, dev, local. Specifiers exclude pre-releases unless a clause names one. Two of the libraries surveyed get that wrong.
4. **Not needed first:** Debian/dpkg, Maven and the others. osv-scalibr testdata (Apache-2.0) and vers-spec vectors (MIT) can supply their test data later.

## Edge cases E-2707 must cover

**Parsing:**
- An optional `v` prefix.
- Missing components:
  - Decide whether `1.2 == 1.2.0` per scheme: SemVer and PEP 440 pad with zeros.
  - Partial operands in constraints stay rejected, per the E-2616 grammar.
- Leading zeros: rejected in SemVer, normalised in PEP 440.
- Numbers larger than uint64: compare as strings, never clamp.
- Whitespace and the git `(Apple Git-N)` annotation.
- Empty input.
- Every scheme must return an error for unparseable input. No silent "invalid" value.

**Ordering:**
- A strict, total, transitive order within each scheme. Test both hashicorp's mixed-segment pre-release bug and Renovate's "returns 1 in both directions" case.
- A deterministic tie-break for equal versions with different build metadata, needed for a stable sort.

**git scheme:**
- `.rcN` and `-rcN` both count as pre-releases, compared numerically.
- `.N.gHASH` (with optional `.dirty`) sorts after its base and before the next release.
- `.windows.N` and `(Apple Git-N)` are builds of the release.
- Four numeric components (`2.45.1.1`) must not be read as a pre-release. osv-scalibr's SemVer does exactly that.

**Constraints:**
- The vendor-build rule (Q2):
  - Unqualified `2.50.1` matches both `2.50.1 (Apple Git-155)` and `2.50.1.windows.1`.
  - A qualified operand matches only that annotation.
  - `2.45.1.windows.*` matches by pattern.
  - A qualifier combined with `<` or `>` is an error.
- The pre-release rule (Q3 option B):
  - `>=2.45.0` excludes `2.46.0-rc0`.
  - `>=2.46.0-rc0` includes `2.46.0-rc1` but not `2.47.0-rc1`. deps.dev's Default system shows exactly this [V].
- Keep each `||` alternative's pre-release decision independent, as Masterminds does.
- Reject `=` and partial versions. A trailing `*` covers the remaining components.
- PEP 440's own rule differs from option B: a specifier naming any pre-release admits pre-releases in range. The PEP 440 constraint syntax must therefore carry its own rule and not inherit the default syntax's.

**Registry:**
- A letters-only prefix; consider reserving `vers` so a vers string can be accepted later.
- An unknown prefix is an error. Renovate falls back silently to semver-coerced; do not copy that.
- A parameterised prefix (Renovate's `regex:<pattern>`, where everything after the first `:` is config) shows a registry may need to pass arguments.

**Open for E-2707 (not settled here):** which scheme the unprefixed syntax binds to. The evidence points to git: it is the first user, and no existing syntax covers it.
