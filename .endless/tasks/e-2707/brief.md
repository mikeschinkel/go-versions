Plan go-versions' first release. It needs one version type per scheme, starting with git, SemVer and PEP 440. Each type parses a go-dt `dt.Version` and orders it by that scheme's own rules. go-versions also needs a VersionConstraint that matches versions against a constraint string.

This task's context records what Mike settled on 2026-11-29:
- one type per scheme;
- go-dt keeping only `dt.Version` and `dt.VersionLabel` (go-dt E-2708);
- scheme-bound constraint syntaxes with a prefix registry;
- matching vendor builds and pre-releases;
- the default grammar carried from brainstorm E-2616.

The prior-art survey, research task E-2706, supplies information for the plan, including whether osv-scalibr's `semantic` package could serve as the base.

The first user is go-binaries E-2633. It finds a local binary, git first, whose version meets a constraint. Each scheme type's ordering must be documented and tested against that scheme's own rules.
