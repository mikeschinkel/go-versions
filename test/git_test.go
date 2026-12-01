package test

import (
	"errors"
	"testing"

	"github.com/mikeschinkel/go-versions"
)

// gitOrder is git's own release order, as `git --version` reports versions
// built from git's tags: release candidates before their release, a dev
// build (`git describe`'s "<tag>-<n>-g<hash>", with "-" turned into ".")
// after the tag it was built from, and before the next release. Ascending.
var gitOrder = []string{
	"1.8.5",
	"1.8.5.6",
	"2.45.0",
	"2.46.0.rc0",
	"2.46.0.rc0.3.gdeadbee",
	"2.46.0.rc1",
	"2.46.0.rc2",
	"2.46.0.rc9",
	"2.46.0.rc10",
	"2.46.0",
	"2.46.0.1.g0123456",
	"2.46.0.12.gabc1234",
	"2.46.0.100.gabc1234",
	"2.46.1",
	"2.47.0",
}

// gitVendorBuilds are vendor builds and decorated builds whose order is that
// of the release they build; used by the order-property tests.
var gitVendorBuilds = []string{
	"2.45.1",
	"2.45.1.windows.1",
	"2.45.1.windows.2",
	"2.50.1",
	"2.50.1 (Apple Git-155)",
	"2.50.1.windows.1",
	"2.46.0.dirty",
	"2.46.0.12.gabc1234.dirty",
	"2.46.0.12.gdef5678",
	"2.46.0-rc0",
	"2.46",
	"v2.46.0",
}

func TestGitOrder(t *testing.T) {
	assertAscending(t, versions.Git{}, gitOrder)
}

// TestGitOrderReleaseCandidatesNumeric checks that release candidates
// compare by number, not by text.
func TestGitOrderReleaseCandidatesNumeric(t *testing.T) {
	assertAscending(t, versions.Git{}, []string{"2.46.0.rc9", "2.46.0.rc10"})
}

// TestGitOrderFourthNumber checks that maintenance releases with a fourth
// number, such as 1.8.5.6, follow their three-number release.
func TestGitOrderFourthNumber(t *testing.T) {
	assertAscending(t, versions.Git{}, []string{"1.8.5", "1.8.5.6", "1.8.6"})
}

// TestGitOrderDevBuildAfterReleaseCandidate checks a dev build made after a
// release candidate's tag.
func TestGitOrderDevBuildAfterReleaseCandidate(t *testing.T) {
	assertAscending(t, versions.Git{}, []string{
		"2.46.0.rc0",
		"2.46.0.rc0.3.gdeadbee",
		"2.46.0.rc1",
	})
}

// TestGitSamePrecedence checks versions that order the same as each other
// though their text differs.
func TestGitSamePrecedence(t *testing.T) {
	assertSamePrecedence(t, versions.Git{}, []samePrecedence{
		// A missing trailing release number reads as 0.
		{a: "2.46", b: "2.46.0"},
		// "-rc0" is git's tag spelling of ".rc0".
		{a: "2.46.0-rc0", b: "2.46.0.rc0"},
		// A leading "v" is accepted.
		{a: "v2.46.0", b: "2.46.0"},
		// Vendor builds are builds of their release.
		{a: "2.50.1 (Apple Git-155)", b: "2.50.1"},
		{a: "2.50.1 (Apple Git-155)", b: "2.50.1 (Apple Git-154)"},
		{a: "2.45.1.windows.1", b: "2.45.1"},
		{a: "2.45.1.windows.1", b: "2.45.1.windows.2"},
		{a: "2.50.1.windows.1", b: "2.50.1 (Apple Git-155)"},
		{a: "2.46.0.rc0.windows.1", b: "2.46.0.rc0"},
		// ".dirty" and the dev build's hash do not change the order.
		{a: "2.46.0.dirty", b: "2.46.0"},
		{a: "2.46.0.12.gabc1234.dirty", b: "2.46.0.12.gabc1234"},
		{a: "2.46.0.12.gabc1234", b: "2.46.0.12.gdef5678"},
		{a: "2.46.0.12.gabc1234.dirty.windows.1", b: "2.46.0.12.gabc1234"},
		// Identical text is Equal.
		{a: "2.50.1 (Apple Git-155)", b: "2.50.1 (Apple Git-155)", equal: true},
	})
}

// TestGitIsPreRelease checks that release candidates and dev builds are
// pre-releases in constraints and that vendor builds and ".dirty" are not.
func TestGitIsPreRelease(t *testing.T) {
	tests := []struct {
		text string
		want bool
	}{
		{text: "2.46.0.rc0", want: true},
		{text: "2.46.0-rc1", want: true},
		{text: "2.46.0.12.gabc1234", want: true},
		{text: "2.46.0.rc0.3.gdeadbee", want: true},
		{text: "2.46.0", want: false},
		{text: "2.46.0.dirty", want: false},
		{text: "1.8.5.6", want: false},
		{text: "2.45.1.windows.1", want: false},
		{text: "2.50.1 (Apple Git-155)", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.text, func(t *testing.T) {
			v := mustParse(t, tc.text, versions.Git{})
			if got := v.IsPreRelease(); got != tc.want {
				t.Errorf("IsPreRelease() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestGitInvalid checks texts that are not git versions. Every refusal by
// the scheme carries ErrInvalidVersion.
func TestGitInvalid(t *testing.T) {
	tests := []struct {
		text string
		also error
	}{
		// git has no epoch.
		{text: "1!2.46.0", also: versions.ErrEpochNotAllowed},
		{text: "1:2.46.0", also: versions.ErrEpochNotAllowed},
		// Junk after the recognised parts.
		{text: "2.46.0.foo", also: versions.ErrUnexpectedSuffix},
		{text: "2.46.0-beta", also: versions.ErrUnexpectedSuffix},
		{text: "2.46.0.rc", also: versions.ErrUnexpectedSuffix},
		{text: "2.46.0 junk", also: versions.ErrUnexpectedSuffix},
		{text: "2.46.0.windows", also: versions.ErrUnexpectedSuffix},
		{text: "2.46.0.windows.x", also: versions.ErrUnexpectedSuffix},
		{text: "2.46.0 (Apple Git-)", also: versions.ErrUnexpectedSuffix},
		{text: "2.46.0 (Apple Git-155", also: versions.ErrUnexpectedSuffix},
		{text: "2.46.0.12.g", also: versions.ErrUnexpectedSuffix},
		{text: "2.46.0.12.gXYZ", also: versions.ErrUnexpectedSuffix},
		{text: "2.46.0.rc1.rc2", also: versions.ErrUnexpectedSuffix},
		{text: "2.46.0.dirty.rc1", also: versions.ErrUnexpectedSuffix},
		{text: "2.46.0.windows.1.dirty", also: versions.ErrUnexpectedSuffix},
		{text: "2.46.0a1", also: versions.ErrUnexpectedSuffix},
		// Not a version at all.
		{text: "git version 2.46.0"},
		{text: "2.46.0\n"},
	}
	for _, tc := range tests {
		t.Run(tc.text, func(t *testing.T) {
			v, err := parseVersion(tc.text, versions.Git{})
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
