package versions

import (
	"github.com/mikeschinkel/go-dt"
)

// Scheme is a versioning scheme: the rules one family of software uses to
// write and order its versions, such as git's, SemVer's or PEP 440's. Each
// scheme owns its ordering; there is no ordering shared across schemes, and
// comparing versions of two schemes is an error.
//
// The built-in schemes are Git, SemVer and PEP440. Each is a zero-size struct
// type, so a scheme can serve as a type parameter. A scheme added by a caller
// implements this interface and registers with RegisterScheme.
type Scheme interface {
	// Name returns the scheme's registered name, such as "git". Two schemes
	// are the same scheme when their names are equal. A name is a lowercase
	// ASCII letter followed by lowercase letters and digits.
	Name() string

	// Parse reads v under the scheme's rules and returns its detail, or an
	// error joined with ErrInvalidVersion when the scheme does not accept v.
	// It never returns a fallback value for text it does not understand.
	Parse(v dt.Version) (SchemeDetail, error)

	// Compare returns -1, 0 or +1 as a orders before, the same as, or after
	// b under the scheme. a and b are details this scheme's Parse returned.
	// It must be a total preorder: transitive, and consistent in both
	// directions.
	Compare(a, b SchemeDetail) int

	// ConstraintRules returns what the default constraint grammar needs to
	// know about the scheme.
	ConstraintRules() ConstraintRules
}

// SchemeDetail is a scheme's parsed reading of one version: PEP 440's epoch
// and post-release, git's release candidate and vendor mark, SemVer's
// pre-release identifiers. Each scheme defines its own detail type; the
// methods here are what constraint matching needs from any of them. A detail
// marshals to JSON as the "detail" field of a Version.
type SchemeDetail interface {
	// Release returns the version's release numbers in a canonical text
	// form, without pre-release, post-release, build or vendor parts, so that
	// two versions of the same release return the same text. The
	// pre-release rule uses it to tell whether an operand names a
	// pre-release of the same release as a candidate.
	Release() string

	// IsPreRelease reports whether the version is a pre-release, or a build
	// the scheme treats like one in constraints (a git dev build, a PEP 440
	// dev release).
	IsPreRelease() bool

	// Qualifier returns the vendor-build mark exactly as written, or "" when
	// the version has none: ".windows.1" or " (Apple Git-155)" for git,
	// "+build.5" for SemVer, "+ubuntu.1" for PEP 440. It is always a suffix
	// of the version's text, so removing it leaves the unqualified version.
	Qualifier() string
}

// ConstraintRules holds a scheme's settings for the default constraint
// grammar.
type ConstraintRules struct {
	// MinComponents is the fewest release numbers an operand may have. An
	// operand with fewer is rejected, never padded. A caller needing another
	// minimum wraps the scheme and overrides ConstraintRules.
	MinComponents int

	// Wildcards lists the spellings the scheme accepts as a trailing
	// wildcard component, as in "2.52.*". A spelling not listed is an error.
	Wildcards []string
}
