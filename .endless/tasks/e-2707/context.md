Takes over go-dt E-2677 (dtx.VersionConstraint), moved here because Mike decided on 2026-11-29 that scheme-specific version rules do not belong in go-dt: go-dt's published types must have rock-solid rules, and version ordering differs per scheme (SemVer section 11 orders pre-release words lexically, PEP 440 puts dev before alpha and adds epochs and post-releases; git, OpenSSL, Debian and Java each have their own rules). A single generic ordering, as go-dt's unreleased Version.Compare attempted, cannot be right for all of them. Mike: "a shoe for each foot".

Settled with Mike in that discussion:
- One type per scheme, each with its own documented and tested ordering. No generic ordered "dotted" type.
- go-dt keeps dt.Version and dt.VersionLabel with ParseVersion/ParseVersionLabel validating only rules every scheme satisfies; this module parses a dt.Version into a scheme type when ordering is needed.
- Each constraint syntax is bound to one scheme; other syntaxes carry a letters-only prefix (npm:^2.52.0) and register in a registry following go-cliutil's ED-1671 pattern.
- Vendor builds (Mike's Q2, option D): an unqualified exact constraint "2.50.1" matches any build of that release, including "2.50.1 (Apple Git-155)" and "2.50.1.windows.1"; a qualified operand "2.50.1 (Apple Git-155)" matches only that annotation and not plain "2.50.1"; a qualifier with * matches by pattern (2.45.1.windows.*). || gives alternatives. A qualifier cannot combine with > or <.
- Pre-releases (Mike's Q3, option B): a pre-release satisfies a constraint only when an operand names a pre-release of the same major.minor.patch.

Grammar carried from the go-binaries brainstorm E-2616 for the default syntax: a bare complete version means exact; >, >=, <, <=; comma for AND; a trailing * covering the remaining components; partial versions rejected; no =.

Still open, for this task's planning: whether to wrap osv-scalibr's semantic package (informed by research task E-2706's findings); type names; which scheme the unprefixed syntax uses (git-style tool versions are the first user, go-binaries E-2633).
