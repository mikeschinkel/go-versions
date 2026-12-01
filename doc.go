// Package versions reads software versions under a versioning scheme and
// matches them against version constraints.
//
// A Version is a dt.Version read under a Scheme (Git, SemVer or PEP440, or
// one a caller registers), and orders by that scheme's own rules. There is
// no ordering shared across schemes, and comparing versions of two schemes
// is an error. A Constraint is bound to one scheme. Without a prefix it uses
// the default grammar under the caller's scheme; with one, such as "npm:" or
// "pep440:", it uses the registered syntax for that prefix.
package versions
