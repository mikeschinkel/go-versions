package test

import (
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-versions"
)

// parseVersion reads s as a dt.Version and then under scheme. It returns
// whichever error comes first, so a test of invalid text accepts a refusal
// from either layer.
func parseVersion(s string, scheme versions.Scheme) (versions.Version, error) {
	dv, err := dt.ParseVersion(s, nil)
	if err != nil {
		return versions.Version{}, err
	}
	return versions.Parse(dv, scheme)
}

// mustParse parses s under scheme and fails the test when it cannot.
func mustParse(t *testing.T, s string, scheme versions.Scheme) versions.Version {
	t.Helper()
	v, err := parseVersion(s, scheme)
	if err != nil {
		t.Fatalf("parse %q under %s: %v", s, scheme.Name(), err)
	}
	return v
}

// mustCompare compares a and b and fails the test when Compare errors.
func mustCompare(t *testing.T, a, b versions.Version) int {
	t.Helper()
	c, err := a.Compare(b)
	if err != nil {
		t.Fatalf("Compare(%q, %q): %v", a, b, err)
	}
	return c
}

// assertAscending checks that texts are in strictly ascending order under
// scheme: every earlier element compares -1 against every later one, +1 the
// other way round, and 0 against itself.
func assertAscending(t *testing.T, scheme versions.Scheme, texts []string) {
	t.Helper()
	vs := make([]versions.Version, len(texts))
	for i, s := range texts {
		vs[i] = mustParse(t, s, scheme)
	}
	for i := range vs {
		if c := mustCompare(t, vs[i], vs[i]); c != 0 {
			t.Errorf("Compare(%q, %q) = %d, want 0", vs[i], vs[i], c)
		}
		for j := i + 1; j < len(vs); j++ {
			if c := mustCompare(t, vs[i], vs[j]); c != -1 {
				t.Errorf("Compare(%q, %q) = %d, want -1", vs[i], vs[j], c)
			}
			if c := mustCompare(t, vs[j], vs[i]); c != 1 {
				t.Errorf("Compare(%q, %q) = %d, want 1", vs[j], vs[i], c)
			}
		}
	}
}

// samePrecedence is two version texts that must compare 0.
type samePrecedence struct {
	a, b string
	// equal is what Version.Equal must report: true only for identical text.
	equal bool
}

// assertSamePrecedence checks that each pair compares 0 in both directions
// and that Equal reports the pair's expectation.
func assertSamePrecedence(t *testing.T, scheme versions.Scheme, pairs []samePrecedence) {
	t.Helper()
	for _, p := range pairs {
		t.Run(p.a+" vs "+p.b, func(t *testing.T) {
			a := mustParse(t, p.a, scheme)
			b := mustParse(t, p.b, scheme)
			if c := mustCompare(t, a, b); c != 0 {
				t.Errorf("Compare(%q, %q) = %d, want 0", p.a, p.b, c)
			}
			if c := mustCompare(t, b, a); c != 0 {
				t.Errorf("Compare(%q, %q) = %d, want 0", p.b, p.a, c)
			}
			if got := a.Equal(b); got != p.equal {
				t.Errorf("Equal(%q, %q) = %v, want %v", p.a, p.b, got, p.equal)
			}
		})
	}
}

// assertInvalid checks that each text is refused under scheme.
func assertInvalid(t *testing.T, scheme versions.Scheme, texts []string) {
	t.Helper()
	for _, s := range texts {
		t.Run(s, func(t *testing.T) {
			v, err := parseVersion(s, scheme)
			if err == nil {
				t.Errorf("parse %q under %s = %#v, want an error", s, scheme.Name(), v.String())
			}
		})
	}
}

// mustConstraint parses s under scheme with args and fails the test when it
// cannot.
func mustConstraint(t *testing.T, s string, scheme versions.Scheme, args *versions.ConstraintArgs) versions.Constraint {
	t.Helper()
	c, err := versions.ParseConstraint(s, scheme, args)
	if err != nil {
		t.Fatalf("ParseConstraint(%q, %s): %v", s, scheme.Name(), err)
	}
	return c
}

// matchCase is one constraint, one candidate version, and whether the
// candidate must satisfy the constraint.
type matchCase struct {
	constraint string
	version    string
	want       bool
}

// assertMatches runs each case under scheme with args.
func assertMatches(t *testing.T, scheme versions.Scheme, args *versions.ConstraintArgs, cases []matchCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.constraint+" ~ "+tc.version, func(t *testing.T) {
			c := mustConstraint(t, tc.constraint, scheme, args)
			v := mustParse(t, tc.version, scheme)
			got, err := c.Match(v)
			if err != nil {
				t.Fatalf("Match: %v", err)
			}
			if got != tc.want {
				t.Errorf("%q.Match(%q) = %v, want %v", tc.constraint, tc.version, got, tc.want)
			}
		})
	}
}

// sign returns -1, 0 or +1 by the sign of n.
func sign(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}
