Plan go-versions' first release. It needs a versions.Version type that holds a go-dt `dt.Version` together with its Scheme, and orders versions by that scheme's own rules, starting with git, SemVer and PEP 440. go-versions also needs a VersionConstraint that matches versions against a constraint string.

This task's context records what Mike settled on 2026-11-29:
- each scheme owns its ordering, implemented behind a Scheme interface rather than as one public type per scheme;
- go-dt keeping only `dt.Version` and `dt.VersionLabel` (go-dt E-2708);
- scheme-bound constraint syntaxes with a prefix registry;
- matching vendor builds and pre-releases;
- the default grammar carried from brainstorm E-2616.

The prior-art survey, research task E-2706, recommends implementing the schemes here rather than wrapping osv-scalibr's `semantic` package, and lists the edge cases each scheme must cover.

The first user is go-binaries E-2633. It finds a local binary, git first, whose version meets a constraint. Each scheme's ordering must be documented and tested against that scheme's own rules.
