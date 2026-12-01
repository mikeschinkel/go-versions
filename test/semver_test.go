package test

import (
	"errors"
	"testing"

	"github.com/mikeschinkel/go-versions"
)

// semverPrecedence is the example sequence of SemVer 2.0.0 §11.4, in
// ascending order.
var semverPrecedence = []string{
	"1.0.0-alpha",
	"1.0.0-alpha.1",
	"1.0.0-alpha.beta",
	"1.0.0-beta",
	"1.0.0-beta.2",
	"1.0.0-beta.11",
	"1.0.0-rc.1",
	"1.0.0",
}

// semverReleases is the example sequence of SemVer 2.0.0 §11.2, in
// ascending order.
var semverReleases = []string{
	"1.0.0",
	"2.0.0",
	"2.1.0",
	"2.1.1",
}

// semverIdentifierOrder covers the §11.4 rules the example sequences leave
// out, in ascending order: numeric identifiers compare numerically however
// large (§11.4.1), numeric before alphanumeric (§11.4.3), alphanumeric in
// ASCII order so uppercase before lowercase and "-" before digits
// (§11.4.2), and a shorter set before a longer one it begins (§11.4.4).
var semverIdentifierOrder = []string{
	"1.0.0-0",
	"1.0.0-0.0",
	"1.0.0-2",
	"1.0.0-10",
	"1.0.0-18446744073709551615",
	"1.0.0-18446744073709551616",
	"1.0.0-99999999999999999999999999",
	"1.0.0--",
	"1.0.0-0a",
	"1.0.0-Beta",
	"1.0.0-alpha",
	"1.0.0-alpha.99999999999999999999",
	"1.0.0-alpha.100000000000000000000",
	"1.0.0-alpha.-",
	"1.0.0-alpha.a",
	"1.0.0-alpha-1",
	"1.0.0-alpha0",
	"1.0.0-beta",
	"1.0.0",
	"1.0.1-0",
	"1.0.1",
	"1.1.0",
	"1.10.0",
	"2147483647.0.0",
}

func TestSemVerPrecedenceSection11Example(t *testing.T) {
	assertAscending(t, versions.SemVer{}, semverPrecedence)
}

func TestSemVerReleaseOrderSection11Example(t *testing.T) {
	assertAscending(t, versions.SemVer{}, semverReleases)
}

func TestSemVerIdentifierOrder(t *testing.T) {
	assertAscending(t, versions.SemVer{}, semverIdentifierOrder)
}

// TestSemVerBuildMetadataIgnored checks §10: build metadata MUST be ignored
// when determining precedence. Equal still tells the texts apart.
func TestSemVerBuildMetadataIgnored(t *testing.T) {
	assertSamePrecedence(t, versions.SemVer{}, []samePrecedence{
		{a: "1.0.0+a", b: "1.0.0+b", equal: false},
		{a: "1.0.0", b: "1.0.0+20130313144700", equal: false},
		{a: "1.0.0-alpha", b: "1.0.0-alpha+001", equal: false},
		{a: "1.0.0-beta+exp.sha.5114f85", b: "1.0.0-beta", equal: false},
		{a: "1.0.0+21AF26D3----117B344092BD", b: "1.0.0+0", equal: false},
		{a: "1.0.0+a", b: "1.0.0+a", equal: true},
	})
}

// TestSemVerLeadingV checks the package's documented acceptance of a
// leading "v", as Go modules write versions; it orders as without it.
func TestSemVerLeadingV(t *testing.T) {
	assertSamePrecedence(t, versions.SemVer{}, []samePrecedence{
		{a: "v1.2.3", b: "1.2.3", equal: false},
		{a: "v1.0.0-rc.1", b: "1.0.0-rc.1", equal: false},
	})
}

// TestSemVerValid checks texts the §2, §9 and §10 grammar accepts.
func TestSemVerValid(t *testing.T) {
	tests := []struct {
		text                string
		major, minor, patch int
		preRelease          bool
	}{
		{text: "0.0.0", major: 0, minor: 0, patch: 0},
		{text: "1.9.0", major: 1, minor: 9, patch: 0},
		{text: "1.10.0", major: 1, minor: 10, patch: 0},
		{text: "1.11.0", major: 1, minor: 11, patch: 0},
		{text: "1.0.0-alpha", major: 1, preRelease: true},
		{text: "1.0.0-alpha.1", major: 1, preRelease: true},
		{text: "1.0.0-0.3.7", major: 1, preRelease: true},
		{text: "1.0.0-x.7.z.92", major: 1, preRelease: true},
		{text: "1.0.0-x-y-z.--", major: 1, preRelease: true},
		{text: "1.0.0-0a.00a", major: 1, preRelease: true},
		{text: "1.0.0-alpha+001", major: 1, preRelease: true},
		{text: "1.0.0+20130313144700", major: 1},
		{text: "1.0.0-beta+exp.sha.5114f85", major: 1, preRelease: true},
		{text: "1.0.0+21AF26D3----117B344092BD", major: 1},
		{text: "1.0.0+001", major: 1},
		{text: "v1.2.3", major: 1, minor: 2, patch: 3},
	}
	for _, tc := range tests {
		t.Run(tc.text, func(t *testing.T) {
			v := mustParse(t, tc.text, versions.SemVer{})
			if v.String() != tc.text {
				t.Errorf("String() = %q, want %q", v.String(), tc.text)
			}
			if v.Major() != tc.major || v.Minor() != tc.minor || v.Patch() != tc.patch {
				t.Errorf("Major/Minor/Patch = %d.%d.%d, want %d.%d.%d",
					v.Major(), v.Minor(), v.Patch(), tc.major, tc.minor, tc.patch)
			}
			if v.IsPreRelease() != tc.preRelease {
				t.Errorf("IsPreRelease() = %v, want %v", v.IsPreRelease(), tc.preRelease)
			}
			if v.Scheme().Name() != "semver" {
				t.Errorf("Scheme().Name() = %q, want semver", v.Scheme().Name())
			}
		})
	}
}

// TestSemVerInvalid checks texts the §2, §9 and §10 grammar refuses. Every
// refusal carries ErrInvalidVersion.
func TestSemVerInvalid(t *testing.T) {
	tests := []struct {
		text string
		// also is a category sentinel the error must carry, or nil.
		also error
	}{
		// §2: numbers MUST NOT contain leading zeros.
		{text: "01.2.3", also: versions.ErrLeadingZero},
		{text: "1.02.3", also: versions.ErrLeadingZero},
		{text: "1.2.03", also: versions.ErrLeadingZero},
		// §9: numeric identifiers MUST NOT include leading zeros.
		{text: "1.2.3-01"},
		{text: "1.2.3-alpha.01"},
		// §2: exactly three components.
		{text: "1.2", also: versions.ErrWrongComponentCount},
		{text: "1", also: versions.ErrWrongComponentCount},
		{text: "1.2.3.4", also: versions.ErrWrongComponentCount},
		// §9: identifiers MUST NOT be empty.
		{text: "1.2.3-"},
		{text: "1.2.3-alpha..1"},
		{text: "1.2.3-alpha."},
		{text: "1.2.3-.alpha"},
		// §10: build identifiers MUST NOT be empty.
		{text: "1.2.3+"},
		{text: "1.2.3+a..b"},
		// §9/§10: only [0-9A-Za-z-] in identifiers.
		{text: "1.2.3-alpha_1"},
		{text: "1.2.3-alpha+beta+gamma"},
		{text: "1.2.3 (Apple Git-155)"},
		// SemVer has no epoch.
		{text: "1!1.2.3", also: versions.ErrEpochNotAllowed},
		{text: "1:1.2.3", also: versions.ErrEpochNotAllowed},
	}
	for _, tc := range tests {
		t.Run(tc.text, func(t *testing.T) {
			v, err := parseVersion(tc.text, versions.SemVer{})
			if err == nil {
				t.Fatalf("parse %q = %q, want an error", tc.text, v.String())
			}
			if tc.also == nil {
				return
			}
			if !errors.Is(err, versions.ErrInvalidVersion) {
				t.Errorf("error %v is not ErrInvalidVersion", err)
			}
			if !errors.Is(err, tc.also) {
				t.Errorf("error %v is not %v", err, tc.also)
			}
		})
	}
}
