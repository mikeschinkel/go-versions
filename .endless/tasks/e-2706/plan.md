# Research request: prior art for go-versions

Study existing version-ordering and constraint libraries to inform go-versions' design. Do not adopt another repo wholesale unless the first question below says so; learn from them.

Questions to answer:
1. Is osv-scalibr's `semantic` package (formerly osv-scanner's) rich enough that go-versions can be a thin wrapper around it that takes `dt.Version`? Cover: which ecosystems it orders, whether it parses constraints or only compares, whether git-style tool versions (`2.45.1.windows.1`, `2.50.1 (Apple Git-155)`, `2.46.0-rc0`) fit any of its schemes, its license, its API stability and dependency weight, and how it reports unparseable input.
2. What does package-url's `vers` spec define for a scheme-prefixed range syntax (`vers:npm/>=1.0.0|<2.0.0`), and how close is it to the planned prefixed-syntax registry and to `||`?
3. For each of hashicorp/go-version, Masterminds/semver, golang.org/x/mod/semver, aquasecurity/go-pep440-version, knqyf263/go-deb-version and Renovate's versioning modules: what ordering and constraint rules it uses, and which edge cases it handles that go-versions must too.
4. Which schemes go-versions needs first (git for go-binaries, SemVer, PEP 440) and what each source says about their ordering.

Outcome: a comparison table, a recommendation on wrapping osv-scalibr versus implementing per-scheme types, and the edge cases the scheme-types task must cover.
