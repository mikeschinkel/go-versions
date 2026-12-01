package test

import (
	"errors"
	"slices"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-versions"
)

// namedScheme is a Scheme under any name, with Git's rules, for checking
// registry validation.
type namedScheme struct {
	name string
}

func (s namedScheme) Name() string { return s.name }

func (namedScheme) Parse(v dt.Version) (versions.SchemeDetail, error) {
	return versions.Git{}.Parse(v)
}

func (namedScheme) Compare(a, b versions.SchemeDetail) int {
	return versions.Git{}.Compare(a, b)
}

func (namedScheme) ConstraintRules() versions.ConstraintRules {
	return versions.Git{}.ConstraintRules()
}

func TestDefaultSchemeRegistry(t *testing.T) {
	r := versions.DefaultSchemeRegistry()
	if err := r.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
	names := r.Names()
	slices.Sort(names)
	if want := []string{"git", "pep440", "semver"}; !slices.Equal(names, want) {
		t.Errorf("Names() = %q, want %q", names, want)
	}
	for _, name := range []string{"git", "pep440", "semver"} {
		s, ok := r.Lookup(name)
		if !ok || s == nil || s.Name() != name {
			t.Errorf("Lookup(%q) = %v, %v", name, s, ok)
		}
	}
	if _, ok := r.Lookup("npm"); ok {
		t.Errorf("Lookup(%q) found a scheme; npm is a syntax under semver, not a scheme", "npm")
	}
}

func TestDefaultSyntaxRegistry(t *testing.T) {
	r := versions.DefaultSyntaxRegistry()
	if err := r.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
	prefixes := r.Prefixes()
	slices.Sort(prefixes)
	if want := []string{"git", "npm", "pep440", "semver"}; !slices.Equal(prefixes, want) {
		t.Errorf("Prefixes() = %q, want %q", prefixes, want)
	}
	tests := []struct {
		prefix string
		scheme string
	}{
		{prefix: "git", scheme: "git"},
		{prefix: "semver", scheme: "semver"},
		{prefix: "pep440", scheme: "pep440"},
		{prefix: "npm", scheme: "semver"},
	}
	for _, tc := range tests {
		s, ok := r.Lookup(tc.prefix)
		if !ok {
			t.Errorf("Lookup(%q) found nothing", tc.prefix)
			continue
		}
		if s.Prefix() != tc.prefix || s.Scheme().Name() != tc.scheme {
			t.Errorf("Lookup(%q) = prefix %q scheme %q, want scheme %q", tc.prefix, s.Prefix(), s.Scheme().Name(), tc.scheme)
		}
	}
	if _, ok := r.Lookup("vers"); ok {
		t.Errorf("Lookup(%q) found a syntax; the prefix is reserved, not registered", "vers")
	}
}

// TestSchemeRegistryValidate checks that Validate reports duplicates,
// malformed names and nil schemes, joined with ErrInvalidRegistration.
func TestSchemeRegistryValidate(t *testing.T) {
	tests := []struct {
		name    string
		schemes []versions.Scheme
		want    error
	}{
		{name: "Valid", schemes: []versions.Scheme{versions.Git{}, versions.SemVer{}, namedScheme{name: "debian2"}}},
		{name: "Empty", schemes: nil},
		{name: "Duplicate", schemes: []versions.Scheme{versions.Git{}, versions.Git{}}, want: versions.ErrDuplicateName},
		{name: "DuplicateByName", schemes: []versions.Scheme{versions.Git{}, namedScheme{name: "git"}}, want: versions.ErrDuplicateName},
		{name: "Uppercase", schemes: []versions.Scheme{namedScheme{name: "Git"}}, want: versions.ErrMalformedName},
		{name: "LeadingDigit", schemes: []versions.Scheme{namedScheme{name: "1x"}}, want: versions.ErrMalformedName},
		{name: "Hyphen", schemes: []versions.Scheme{namedScheme{name: "git-x"}}, want: versions.ErrMalformedName},
		{name: "Underscore", schemes: []versions.Scheme{namedScheme{name: "git_x"}}, want: versions.ErrMalformedName},
		{name: "Empty name", schemes: []versions.Scheme{namedScheme{name: ""}}, want: versions.ErrMalformedName},
		{name: "NonASCII", schemes: []versions.Scheme{namedScheme{name: "gït"}}, want: versions.ErrMalformedName},
		{name: "Nil", schemes: []versions.Scheme{nil}, want: versions.ErrNilScheme},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := versions.NewSchemeRegistry()
			for _, s := range tc.schemes {
				r.Register(s)
			}
			err := r.Validate()
			if tc.want == nil {
				if err != nil {
					t.Errorf("Validate() = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, versions.ErrInvalidRegistration) {
				t.Errorf("Validate() = %v, want ErrInvalidRegistration", err)
			}
			if !errors.Is(err, tc.want) {
				t.Errorf("Validate() = %v, want %v", err, tc.want)
			}
		})
	}
}

// TestSchemeRegistryValidateReportsEvery checks that Validate reports
// every registration error, not only the first.
func TestSchemeRegistryValidateReportsEvery(t *testing.T) {
	r := versions.NewSchemeRegistry()
	r.Register(namedScheme{name: "Git"})
	r.Register(versions.SemVer{})
	r.Register(versions.SemVer{})
	err := r.Validate()
	if !errors.Is(err, versions.ErrMalformedName) || !errors.Is(err, versions.ErrDuplicateName) {
		t.Errorf("Validate() = %v, want both ErrMalformedName and ErrDuplicateName", err)
	}
}

// TestSchemeRegistryLookupFirstWins checks Lookup's documented choice for a
// name registered twice.
func TestSchemeRegistryLookupFirstWins(t *testing.T) {
	r := versions.NewSchemeRegistry()
	r.Register(namedScheme{name: "git"})
	r.Register(versions.Git{})
	s, ok := r.Lookup("git")
	if !ok {
		t.Fatalf("Lookup(git) found nothing")
	}
	if _, isNamed := s.(namedScheme); !isNamed {
		t.Errorf("Lookup(git) = %T, want the first registration, namedScheme", s)
	}
}

// TestSyntaxRegistryValidate checks that Validate reports duplicates,
// malformed prefixes (including "v" followed only by digits) and nil
// schemes, joined with ErrInvalidRegistration.
func TestSyntaxRegistryValidate(t *testing.T) {
	tests := []struct {
		name     string
		syntaxes []versions.Syntax
		want     error
	}{
		{name: "Valid", syntaxes: []versions.Syntax{
			versions.NewDefaultSyntax("mygit", versions.Git{}),
			versions.NewDefaultSyntax("v", versions.Git{}),
			versions.NewDefaultSyntax("v1x", versions.Git{}),
			versions.NewDefaultSyntax("x1", versions.SemVer{}),
		}},
		{name: "Duplicate", syntaxes: []versions.Syntax{
			versions.NewDefaultSyntax("mygit", versions.Git{}),
			versions.NewDefaultSyntax("mygit", versions.SemVer{}),
		}, want: versions.ErrDuplicateName},
		{name: "Uppercase", syntaxes: []versions.Syntax{versions.NewDefaultSyntax("Git", versions.Git{})}, want: versions.ErrMalformedName},
		{name: "LeadingDigit", syntaxes: []versions.Syntax{versions.NewDefaultSyntax("1x", versions.Git{})}, want: versions.ErrMalformedName},
		{name: "Hyphen", syntaxes: []versions.Syntax{versions.NewDefaultSyntax("my-git", versions.Git{})}, want: versions.ErrMalformedName},
		{name: "EmptyPrefix", syntaxes: []versions.Syntax{versions.NewDefaultSyntax("", versions.Git{})}, want: versions.ErrMalformedName},
		{name: "VPrefixedNumber", syntaxes: []versions.Syntax{versions.NewDefaultSyntax("v1", versions.Git{})}, want: versions.ErrMalformedName},
		{name: "VPrefixedLongNumber", syntaxes: []versions.Syntax{versions.NewDefaultSyntax("v2024", versions.Git{})}, want: versions.ErrMalformedName},
		{name: "NilScheme", syntaxes: []versions.Syntax{versions.NewDefaultSyntax("mygit", nil)}, want: versions.ErrNilScheme},
		{name: "NilSyntax", syntaxes: []versions.Syntax{nil}, want: versions.ErrNilScheme},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := versions.NewSyntaxRegistry()
			for _, s := range tc.syntaxes {
				r.Register(s)
			}
			err := r.Validate()
			if tc.want == nil {
				if err != nil {
					t.Errorf("Validate() = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, versions.ErrInvalidRegistration) {
				t.Errorf("Validate() = %v, want ErrInvalidRegistration", err)
			}
			if !errors.Is(err, tc.want) {
				t.Errorf("Validate() = %v, want %v", err, tc.want)
			}
		})
	}
}

// TestConstraintArgsSyntaxes checks that ParseConstraint looks prefixes up
// in ConstraintArgs.Syntaxes when it is set, and only there.
func TestConstraintArgsSyntaxes(t *testing.T) {
	custom := versions.NewSyntaxRegistry()
	custom.Register(versions.NewDefaultSyntax("mygit", versions.Git{}))
	args := &versions.ConstraintArgs{Syntaxes: custom}

	assertMatches(t, versions.Git{}, args, []matchCase{
		{constraint: "mygit:>=2.45.0", version: "2.46.0", want: true},
		{constraint: "mygit:>=2.45.0", version: "2.44.0", want: false},
		{constraint: "mygit:2.50.1", version: "2.50.1 (Apple Git-155)", want: true},
		// Unprefixed constraints don't use the registry.
		{constraint: ">=2.45.0", version: "2.46.0", want: true},
	})

	tests := []struct {
		name       string
		constraint string
		scheme     versions.Scheme
		args       *versions.ConstraintArgs
		want       error
	}{
		{name: "CustomPrefixWithDefaultRegistry", constraint: "mygit:>=2.45.0", scheme: versions.Git{}, args: nil, want: versions.ErrUnknownSyntax},
		{name: "BuiltinPrefixWithCustomRegistry", constraint: "git:>=2.45.0", scheme: versions.Git{}, args: args, want: versions.ErrUnknownSyntax},
		{name: "NPMWithCustomRegistry", constraint: "npm:^1.0.0", scheme: versions.SemVer{}, args: args, want: versions.ErrUnknownSyntax},
		{name: "CustomPrefixWrongScheme", constraint: "mygit:>=2.45.0", scheme: versions.SemVer{}, args: args, want: versions.ErrSchemeMismatch},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := versions.ParseConstraint(tc.constraint, tc.scheme, tc.args)
			if !errors.Is(err, tc.want) {
				t.Errorf("error = %v, want %v", err, tc.want)
			}
		})
	}

	// A custom registry's syntax also passes args' MinComponents on.
	minArgs := &versions.ConstraintArgs{Syntaxes: custom, MinComponents: 2}
	assertMatches(t, versions.Git{}, minArgs, []matchCase{
		{constraint: "mygit:>=2.45", version: "2.45.0", want: true},
	})
}

// TestVPrefixedNumberIsNotAPrefix checks that "v1:..." is read as a version
// with an epoch rather than a syntax prefix: under git, which has no epoch,
// it fails as a version, not as an unknown syntax.
func TestVPrefixedNumberIsNotAPrefix(t *testing.T) {
	_, err := versions.ParseConstraint("v1:2.30.0", versions.Git{}, nil)
	if err == nil {
		t.Fatalf("ParseConstraint(v1:2.30.0) under git succeeded; git has no epoch")
	}
	if errors.Is(err, versions.ErrUnknownSyntax) {
		t.Errorf("error = %v; \"v1\" must not be read as a syntax prefix", err)
	}
}
