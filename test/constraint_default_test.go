package test

import (
	"errors"
	"testing"

	"github.com/mikeschinkel/go-versions"
)

// The default grammar's rules are those of ParseConstraint's doc comment
// (Endless decision ED-1691); the orderings it compares by are each
// scheme's own.

func TestDefaultGrammarGit(t *testing.T) {
	assertMatches(t, versions.Git{}, nil, []matchCase{
		// A bare version is exact.
		{constraint: "2.52.0", version: "2.52.0", want: true},
		{constraint: "2.52.0", version: "2.52", want: true},
		{constraint: "2.52.0", version: "v2.52.0", want: true},
		{constraint: "2.52.0", version: "2.52.1", want: false},
		{constraint: "2.52.0", version: "2.51.0", want: false},
		{constraint: "1.8.5.6", version: "1.8.5.6", want: true},
		{constraint: "1.8.5.6", version: "1.8.5", want: false},

		// Range operators.
		{constraint: ">2.45.0", version: "2.45.0", want: false},
		{constraint: ">2.45.0", version: "2.45.1", want: true},
		{constraint: ">=2.45.0", version: "2.45.0", want: true},
		{constraint: ">=2.45.0", version: "2.44.9", want: false},
		{constraint: ">=2.45.0", version: "3.0.0", want: true},
		{constraint: "<2.45.0", version: "2.45.0", want: false},
		{constraint: "<2.45.0", version: "2.44.9", want: true},
		{constraint: "<=2.45.0", version: "2.45.0", want: true},
		{constraint: "<=2.45.0", version: "2.45.1", want: false},
		{constraint: ">= 2.45.0", version: "2.45.0", want: true},

		// Comma is AND, "||" is OR.
		{constraint: ">=2.45.0, <3.0.0", version: "2.50.0", want: true},
		{constraint: ">=2.45.0, <3.0.0", version: "3.0.0", want: false},
		{constraint: ">=2.45.0, <3.0.0", version: "2.44.0", want: false},
		{constraint: ">=2.45.0,<3.0.0", version: "2.45.0", want: true},
		{constraint: ">=2.45.0, <3.0.0 || 3.1.0", version: "3.1.0", want: true},
		{constraint: ">=2.45.0, <3.0.0 || 3.1.0", version: "3.0.5", want: false},
		{constraint: "2.40.0 || 2.42.0", version: "2.42.0", want: true},
		{constraint: "2.40.0 || 2.42.0", version: "2.41.0", want: false},

		// Trailing wildcards.
		{constraint: "2.52.*", version: "2.52.0", want: true},
		{constraint: "2.52.*", version: "2.52.7", want: true},
		{constraint: "2.52.*", version: "2.52", want: true},
		{constraint: "2.52.*", version: "2.53.0", want: false},
		{constraint: "2.52.*", version: "2.5.2", want: false},
		{constraint: "2.*", version: "2.0.0", want: true},
		{constraint: "2.*", version: "2.99.1", want: true},
		{constraint: "2.*", version: "3.0.0", want: false},
		{constraint: "2.*", version: "1.9.9", want: false},
		{constraint: "2.52.*", version: "2.52.1.windows.1", want: true},

		// An unqualified exact operand matches any vendor build of it.
		{constraint: "2.50.1", version: "2.50.1 (Apple Git-155)", want: true},
		{constraint: "2.50.1", version: "2.50.1.windows.1", want: true},
		{constraint: "2.50.1", version: "2.50.1", want: true},
		{constraint: "2.50.1", version: "2.50.2 (Apple Git-155)", want: false},
		// A qualified operand matches only its qualifier.
		{constraint: "2.50.1 (Apple Git-155)", version: "2.50.1 (Apple Git-155)", want: true},
		{constraint: "2.50.1 (Apple Git-155)", version: "2.50.1", want: false},
		{constraint: "2.50.1 (Apple Git-155)", version: "2.50.1 (Apple Git-154)", want: false},
		{constraint: "2.50.1 (Apple Git-155)", version: "2.50.1.windows.1", want: false},
		{constraint: "2.45.1.windows.1", version: "2.45.1.windows.1", want: true},
		{constraint: "2.45.1.windows.1", version: "2.45.1.windows.2", want: false},
		// A qualifier holding "*" matches by pattern.
		{constraint: "2.45.1.windows.*", version: "2.45.1.windows.3", want: true},
		{constraint: "2.45.1.windows.*", version: "2.45.1.windows.12", want: true},
		{constraint: "2.45.1.windows.*", version: "2.45.1", want: false},
		{constraint: "2.45.1.windows.*", version: "2.45.2.windows.1", want: false},
		{constraint: "2.45.1.windows.*", version: "2.45.1 (Apple Git-155)", want: false},
		// Range operators compare a vendor build as its release.
		{constraint: ">=2.50.0", version: "2.50.1 (Apple Git-155)", want: true},
		{constraint: "<2.50.1", version: "2.50.1.windows.1", want: false},

		// Pre-releases (release candidates and dev builds) match only when
		// an operand of the same alternative names a pre-release of the same
		// release.
		{constraint: ">=2.45.0", version: "2.46.0.rc0", want: false},
		{constraint: ">=2.45.0", version: "2.46.0.12.gabc1234", want: false},
		{constraint: ">=2.45.0", version: "2.46.0", want: true},
		{constraint: ">=2.46.0.rc0", version: "2.46.0.rc0", want: true},
		{constraint: ">=2.46.0.rc0", version: "2.46.0.rc1", want: true},
		{constraint: ">=2.46.0.rc0", version: "2.46.0.12.gabc1234", want: true},
		{constraint: ">=2.46.0.rc0", version: "2.46.0", want: true},
		{constraint: ">=2.46.0.rc0", version: "2.47.0.rc1", want: false},
		{constraint: ">=2.46.0.rc0", version: "2.47.0", want: true},
		{constraint: ">2.46.0.rc0", version: "2.46.0.rc0", want: false},
		{constraint: "2.46.0.rc1", version: "2.46.0.rc1", want: true},
		{constraint: "2.46.0.rc1", version: "2.46.0-rc1", want: true},
		{constraint: "2.46.0", version: "2.46.0.rc1", want: false},
		{constraint: "2.46.*", version: "2.46.0.rc1", want: false},
		{constraint: ">=2.46.0.rc0, <3.0.0", version: "2.46.0.rc1", want: true},
		// Each "||" alternative decides on its own.
		{constraint: ">=2.45.0 || >=2.46.0.rc0", version: "2.46.0.rc1", want: true},
		{constraint: ">=2.45.0 || >=2.46.0.rc0", version: "2.47.0.rc1", want: false},
		{constraint: "2.46.0.rc0 || >=2.45.0", version: "2.46.0.rc1", want: false},
		{constraint: ">=2.46.0.rc0 || >=3.0.0", version: "2.46.0.rc1", want: true},
		// ".dirty" is not a pre-release.
		{constraint: ">=2.45.0", version: "2.46.0.dirty", want: true},
	})
}

func TestDefaultGrammarSemVer(t *testing.T) {
	assertMatches(t, versions.SemVer{}, nil, []matchCase{
		{constraint: "1.2.3", version: "1.2.3", want: true},
		{constraint: "1.2.3", version: "v1.2.3", want: true},
		{constraint: "1.2.3", version: "1.2.4", want: false},
		{constraint: ">1.2.3", version: "1.2.4", want: true},
		{constraint: ">1.2.3", version: "1.2.3", want: false},
		{constraint: ">=1.2.3", version: "1.2.3", want: true},
		{constraint: "<2.0.0", version: "1.99.99", want: true},
		{constraint: "<2.0.0", version: "2.0.0", want: false},
		{constraint: "<=2.0.0", version: "2.0.0", want: true},
		{constraint: ">=1.0.0, <2.0.0", version: "1.5.0", want: true},
		{constraint: ">=1.0.0, <2.0.0", version: "2.0.0", want: false},
		{constraint: "1.0.0 || 3.0.0", version: "3.0.0", want: true},
		{constraint: "1.0.0 || 3.0.0", version: "2.0.0", want: false},
		{constraint: "1.2.*", version: "1.2.0", want: true},
		{constraint: "1.2.*", version: "1.2.9", want: true},
		{constraint: "1.2.*", version: "1.3.0", want: false},
		{constraint: "1.*", version: "1.9.0", want: true},
		{constraint: "1.*", version: "2.0.0", want: false},

		// Build metadata is the qualifier.
		{constraint: "1.0.0", version: "1.0.0+build.5", want: true},
		{constraint: "1.0.0+build.5", version: "1.0.0+build.5", want: true},
		{constraint: "1.0.0+build.5", version: "1.0.0", want: false},
		{constraint: "1.0.0+build.5", version: "1.0.0+build.6", want: false},
		{constraint: "1.0.0+build.*", version: "1.0.0+build.6", want: true},
		{constraint: "1.0.0+build.*", version: "1.0.0", want: false},
		{constraint: ">=1.0.0", version: "1.0.0+build.5", want: true},

		// Pre-releases.
		{constraint: ">=1.0.0", version: "1.1.0-beta", want: false},
		{constraint: ">=1.0.0", version: "1.0.0-beta", want: false},
		{constraint: "<2.0.0", version: "2.0.0-rc.1", want: false},
		{constraint: ">=1.1.0-alpha", version: "1.1.0-beta", want: true},
		{constraint: ">=1.1.0-alpha", version: "1.1.0", want: true},
		{constraint: ">=1.1.0-alpha", version: "1.2.0-beta", want: false},
		{constraint: ">=1.1.0-beta", version: "1.1.0-alpha", want: false},
		{constraint: "1.1.0-beta", version: "1.1.0-beta", want: true},
		{constraint: "1.1.*", version: "1.1.0-beta", want: false},
		{constraint: ">=1.0.0 || >=1.1.0-alpha", version: "1.1.0-beta", want: true},
		{constraint: "1.1.0-alpha || >=1.0.0", version: "1.1.0-beta", want: false},
	})
}

func TestDefaultGrammarPEP440(t *testing.T) {
	assertMatches(t, versions.PEP440{}, nil, []matchCase{
		{constraint: "1.0", version: "1.0", want: true},
		{constraint: "1.0", version: "1.0.0", want: true},
		{constraint: "1.0", version: "1.0.1", want: false},
		// The minimum is one component.
		{constraint: ">=3.8", version: "3.8.0", want: true},
		{constraint: ">=3.8", version: "3.10", want: true},
		{constraint: ">=3.8", version: "3.7.9", want: false},
		{constraint: ">=3", version: "3.0", want: true},
		{constraint: "<3.10", version: "3.9.18", want: true},
		{constraint: "<3.10", version: "3.10.0", want: false},
		{constraint: ">=3.8, <4", version: "3.12", want: true},
		{constraint: ">=3.8, <4", version: "4.0", want: false},
		{constraint: "2.7 || >=3.8", version: "2.7.0", want: true},
		{constraint: "2.7 || >=3.8", version: "3.0", want: false},
		{constraint: "3.*", version: "3.11.2", want: true},
		{constraint: "3.*", version: "3", want: true},
		{constraint: "3.*", version: "4.0", want: false},
		{constraint: "3.11.*", version: "3.11.2", want: true},
		{constraint: "3.11.*", version: "3.12.0", want: false},
		{constraint: "3.*", version: "1!3.0", want: false},

		// The local label is the qualifier.
		{constraint: "1.0", version: "1.0+ubuntu.1", want: true},
		{constraint: "1.0+ubuntu.1", version: "1.0+ubuntu.1", want: true},
		{constraint: "1.0+ubuntu.1", version: "1.0", want: false},
		{constraint: "1.0+ubuntu.*", version: "1.0+ubuntu.2", want: true},
		{constraint: "1.0+ubuntu.*", version: "1.0", want: false},
		{constraint: ">=1.0", version: "1.0+ubuntu.1", want: true},

		// Pre-releases and dev releases.
		{constraint: ">=1.0", version: "1.1a1", want: false},
		{constraint: ">=1.0", version: "1.1.dev0", want: false},
		{constraint: ">=1.1a1", version: "1.1b1", want: true},
		{constraint: ">=1.1a1", version: "1.1", want: true},
		{constraint: ">=1.1a1", version: "1.2a1", want: false},
		{constraint: ">=1.1.dev0", version: "1.1a1", want: true},
		{constraint: ">=1.0", version: "1.1.post1", want: true},
		{constraint: ">=1!1.0a1", version: "1!1.0b1", want: true},
		{constraint: ">=1.0a1", version: "1!1.0b1", want: false},
	})
}

// TestDefaultGrammarMinComponents checks ConstraintArgs.MinComponents
// replacing the scheme's own minimum.
func TestDefaultGrammarMinComponents(t *testing.T) {
	assertMatches(t, versions.Git{}, &versions.ConstraintArgs{MinComponents: 2}, []matchCase{
		{constraint: ">=2.45", version: "2.45.0", want: true},
		{constraint: ">=2.45", version: "2.44.9", want: false},
		{constraint: "2.45", version: "2.45.0", want: true},
	})
	assertMatches(t, versions.SemVer{}, &versions.ConstraintArgs{MinComponents: 3}, []matchCase{
		{constraint: ">=1.2.3", version: "1.2.3", want: true},
	})
	assertMatches(t, versions.PEP440{}, &versions.ConstraintArgs{MinComponents: 2}, []matchCase{
		{constraint: ">=3.8", version: "3.8.1", want: true},
	})

	tests := []struct {
		name       string
		scheme     versions.Scheme
		constraint string
		minimum    int
	}{
		{name: "PEP440RaisedToThree", scheme: versions.PEP440{}, constraint: ">=3.8", minimum: 3},
		{name: "PEP440RaisedToTwo", scheme: versions.PEP440{}, constraint: "3", minimum: 2},
		{name: "GitRaisedToFour", scheme: versions.Git{}, constraint: "2.45.0", minimum: 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := versions.ParseConstraint(tc.constraint, tc.scheme, &versions.ConstraintArgs{MinComponents: tc.minimum})
			if !errors.Is(err, versions.ErrWrongComponentCount) {
				t.Errorf("error = %v, want ErrWrongComponentCount", err)
			}
		})
	}
}

// TestDefaultGrammarParseErrors checks constraints the default grammar
// refuses. Every refusal carries ErrInvalidConstraint.
func TestDefaultGrammarParseErrors(t *testing.T) {
	tests := []struct {
		scheme     versions.Scheme
		constraint string
		// also is a category sentinel the error must carry, or nil.
		also error
	}{
		// Wildcard spellings other than "*".
		{scheme: versions.Git{}, constraint: "2.52.x", also: versions.ErrWildcardNotAllowed},
		{scheme: versions.Git{}, constraint: "2.52.X", also: versions.ErrWildcardNotAllowed},
		{scheme: versions.SemVer{}, constraint: "1.2.x", also: versions.ErrWildcardNotAllowed},
		{scheme: versions.SemVer{}, constraint: "1.2.X", also: versions.ErrWildcardNotAllowed},
		{scheme: versions.PEP440{}, constraint: "3.8.x", also: versions.ErrWildcardNotAllowed},
		{scheme: versions.PEP440{}, constraint: "3.8.X", also: versions.ErrWildcardNotAllowed},
		// A wildcard after a range operator.
		{scheme: versions.Git{}, constraint: ">=2.52.*", also: versions.ErrWildcardNotAllowed},
		// Partial operands under schemes needing three components.
		{scheme: versions.Git{}, constraint: ">=2.45", also: versions.ErrWrongComponentCount},
		{scheme: versions.Git{}, constraint: "2.45", also: versions.ErrWrongComponentCount},
		{scheme: versions.Git{}, constraint: "<3", also: versions.ErrWrongComponentCount},
		{scheme: versions.SemVer{}, constraint: ">=1.2", also: versions.ErrWrongComponentCount},
		{scheme: versions.SemVer{}, constraint: "1", also: versions.ErrWrongComponentCount},
		// Operators the default grammar does not define.
		{scheme: versions.Git{}, constraint: "=2.52.0", also: versions.ErrUnsupportedOperator},
		{scheme: versions.Git{}, constraint: "==2.52.0", also: versions.ErrUnsupportedOperator},
		{scheme: versions.Git{}, constraint: "~2.52.0", also: versions.ErrUnsupportedOperator},
		{scheme: versions.Git{}, constraint: "^2.52.0", also: versions.ErrUnsupportedOperator},
		{scheme: versions.Git{}, constraint: "!=2.52.0", also: versions.ErrUnsupportedOperator},
		{scheme: versions.Git{}, constraint: "~=2.52.0", also: versions.ErrUnsupportedOperator},
		{scheme: versions.Git{}, constraint: "=>2.52.0", also: versions.ErrUnsupportedOperator},
		{scheme: versions.Git{}, constraint: ">>2.52.0", also: versions.ErrUnsupportedOperator},
		{scheme: versions.SemVer{}, constraint: "^1.2.3", also: versions.ErrUnsupportedOperator},
		{scheme: versions.SemVer{}, constraint: "~1.2.3", also: versions.ErrUnsupportedOperator},
		{scheme: versions.SemVer{}, constraint: "=1.2.3", also: versions.ErrUnsupportedOperator},
		{scheme: versions.PEP440{}, constraint: "==3.8", also: versions.ErrUnsupportedOperator},
		{scheme: versions.PEP440{}, constraint: "~=3.8", also: versions.ErrUnsupportedOperator},
		// A qualified operand with a range operator.
		{scheme: versions.Git{}, constraint: ">=2.50.1 (Apple Git-155)", also: versions.ErrQualifierWithRange},
		{scheme: versions.Git{}, constraint: "<2.45.1.windows.1", also: versions.ErrQualifierWithRange},
		{scheme: versions.Git{}, constraint: ">=2.45.1.windows.*", also: versions.ErrQualifierWithRange},
		{scheme: versions.SemVer{}, constraint: ">=1.0.0+build.5", also: versions.ErrQualifierWithRange},
		{scheme: versions.PEP440{}, constraint: "<=1.0+ubuntu.1", also: versions.ErrQualifierWithRange},
		// Empty clauses and alternatives.
		{scheme: versions.Git{}, constraint: "", also: nil},
		{scheme: versions.Git{}, constraint: "2.45.0,,2.46.0", also: versions.ErrEmptyClause},
		{scheme: versions.Git{}, constraint: "2.45.0,", also: versions.ErrEmptyClause},
		{scheme: versions.Git{}, constraint: "2.45.0 ||", also: versions.ErrEmptyClause},
		{scheme: versions.Git{}, constraint: "||", also: versions.ErrEmptyClause},
		{scheme: versions.Git{}, constraint: ">=", also: versions.ErrEmptyClause},
		// Operands the scheme refuses.
		{scheme: versions.Git{}, constraint: ">=2.45.0-beta", also: versions.ErrInvalidVersion},
		{scheme: versions.Git{}, constraint: "1!2.45.0", also: versions.ErrInvalidVersion},
		{scheme: versions.SemVer{}, constraint: ">=01.2.3", also: versions.ErrInvalidVersion},
		{scheme: versions.Git{}, constraint: "latest", also: nil},
		// A "*" not at the end of the release numbers or in a qualifier.
		{scheme: versions.Git{}, constraint: "2.*.1", also: nil},
		{scheme: versions.Git{}, constraint: "*", also: nil},
		// Prefixes.
		{scheme: versions.Git{}, constraint: "foo:1.0.0", also: versions.ErrUnknownSyntax},
		{scheme: versions.Git{}, constraint: "vers:git/>=2.45.0", also: versions.ErrUnknownSyntax},
		{scheme: versions.Git{}, constraint: "npm:^1.0.0", also: versions.ErrSchemeMismatch},
		{scheme: versions.Git{}, constraint: "semver:1.0.0", also: versions.ErrSchemeMismatch},
		{scheme: versions.Git{}, constraint: "pep440:>=1.0", also: versions.ErrSchemeMismatch},
		{scheme: versions.SemVer{}, constraint: "git:>=2.45.0", also: versions.ErrSchemeMismatch},
		{scheme: versions.PEP440{}, constraint: "npm:^1.0.0", also: versions.ErrSchemeMismatch},
		// A prefixed body follows the default grammar's rules too.
		{scheme: versions.Git{}, constraint: "git:>=2.45", also: versions.ErrWrongComponentCount},
		{scheme: versions.SemVer{}, constraint: "semver:^1.0.0", also: versions.ErrUnsupportedOperator},
		// No scheme.
		{scheme: nil, constraint: "2.45.0", also: versions.ErrNilScheme},
	}
	for _, tc := range tests {
		t.Run(tc.constraint, func(t *testing.T) {
			c, err := versions.ParseConstraint(tc.constraint, tc.scheme, nil)
			if err == nil {
				t.Fatalf("ParseConstraint(%q) = %q, want an error", tc.constraint, c.String())
			}
			if !errors.Is(err, versions.ErrInvalidConstraint) {
				t.Errorf("error %v is not ErrInvalidConstraint", err)
			}
			if tc.also != nil && !errors.Is(err, tc.also) {
				t.Errorf("error %v is not %v", err, tc.also)
			}
			if !c.IsZero() {
				t.Errorf("Constraint on error is not zero")
			}
		})
	}
}

// TestDefaultGrammarPrefixes checks the "git:" and "semver:" syntaxes,
// which apply the default grammar under their own scheme.
func TestDefaultGrammarPrefixes(t *testing.T) {
	assertMatches(t, versions.Git{}, nil, []matchCase{
		{constraint: "git:>=2.45.0", version: "2.46.0", want: true},
		{constraint: "git:>=2.45.0", version: "2.44.0", want: false},
		{constraint: "git:2.50.1", version: "2.50.1 (Apple Git-155)", want: true},
		{constraint: "git:>=2.45.0", version: "2.46.0.rc0", want: false},
	})
	assertMatches(t, versions.SemVer{}, nil, []matchCase{
		{constraint: "semver:>=1.0.0, <2.0.0", version: "1.5.0", want: true},
		{constraint: "semver:>=1.0.0, <2.0.0", version: "2.0.0", want: false},
	})
}

// TestConstraintStringRoundTrips checks that String returns the input
// exactly, spacing and prefix included.
func TestConstraintStringRoundTrips(t *testing.T) {
	tests := []struct {
		scheme     versions.Scheme
		constraint string
	}{
		{scheme: versions.Git{}, constraint: "2.52.0"},
		{scheme: versions.Git{}, constraint: ">=2.45.0, <3.0.0 || 3.1.0"},
		{scheme: versions.Git{}, constraint: ">=2.45.0,<3.0.0||3.1.0"},
		{scheme: versions.Git{}, constraint: ">= 2.45.0 ,  <3.0.0"},
		{scheme: versions.Git{}, constraint: "2.52.*"},
		{scheme: versions.Git{}, constraint: "2.50.1 (Apple Git-155)"},
		{scheme: versions.Git{}, constraint: "2.45.1.windows.*"},
		{scheme: versions.Git{}, constraint: "git:>=2.45.0"},
		{scheme: versions.SemVer{}, constraint: "npm:^1.2.3 || ~2.0"},
		{scheme: versions.SemVer{}, constraint: "v1.2.3"},
		{scheme: versions.PEP440{}, constraint: "pep440:~=1.4.2, !=1.4.5"},
		{scheme: versions.PEP440{}, constraint: ">=3.8"},
	}
	for _, tc := range tests {
		t.Run(tc.constraint, func(t *testing.T) {
			c := mustConstraint(t, tc.constraint, tc.scheme, nil)
			if c.String() != tc.constraint {
				t.Errorf("String() = %q, want %q", c.String(), tc.constraint)
			}
			if c.Scheme().Name() != tc.scheme.Name() {
				t.Errorf("Scheme() = %q, want %q", c.Scheme().Name(), tc.scheme.Name())
			}
			if c.IsZero() {
				t.Errorf("IsZero() = true for a parsed constraint")
			}
		})
	}
}

// TestConstraintMatchErrors checks Match's refusals.
func TestConstraintMatchErrors(t *testing.T) {
	gitConstraint := mustConstraint(t, ">=2.45.0", versions.Git{}, nil)
	npmConstraint := mustConstraint(t, "npm:^1.0.0", versions.SemVer{}, nil)

	tests := []struct {
		name       string
		constraint versions.Constraint
		version    versions.Version
		want       error
	}{
		{
			name:       "SemVerVersionAgainstGitConstraint",
			constraint: gitConstraint,
			version:    mustParse(t, "2.46.0", versions.SemVer{}),
			want:       versions.ErrSchemeMismatch,
		},
		{
			name:       "PEP440VersionAgainstGitConstraint",
			constraint: gitConstraint,
			version:    mustParse(t, "2.46.0", versions.PEP440{}),
			want:       versions.ErrSchemeMismatch,
		},
		{
			name:       "GitVersionAgainstNPMConstraint",
			constraint: npmConstraint,
			version:    mustParse(t, "1.2.0", versions.Git{}),
			want:       versions.ErrSchemeMismatch,
		},
		{
			name:       "ZeroVersion",
			constraint: gitConstraint,
			version:    versions.Version{},
			want:       versions.ErrZeroVersion,
		},
		{
			name:       "ZeroConstraint",
			constraint: versions.Constraint{},
			version:    mustParse(t, "2.46.0", versions.Git{}),
			want:       versions.ErrZeroConstraint,
		},
		{
			name:       "ZeroBoth",
			constraint: versions.Constraint{},
			version:    versions.Version{},
			want:       versions.ErrZeroConstraint,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ok, err := tc.constraint.Match(tc.version)
			if !errors.Is(err, tc.want) {
				t.Errorf("Match error = %v, want %v", err, tc.want)
			}
			if ok {
				t.Errorf("Match = true on error")
			}
		})
	}
	zero := versions.Constraint{}
	if !zero.IsZero() || zero.String() != "" || zero.Scheme() != nil {
		t.Errorf("zero Constraint: IsZero=%v String=%q Scheme=%v", zero.IsZero(), zero.String(), zero.Scheme())
	}
}
