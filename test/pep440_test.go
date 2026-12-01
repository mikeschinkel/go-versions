// Test cases in this file are copied from pypa/packaging's tests,
// https://github.com/pypa/packaging/tree/main/tests (test_version.py).
// Copyright (c) Donald Stufft and individual contributors.
// Used under the BSD 2-Clause License, one of packaging's two licenses
// (Apache-2.0 OR BSD-2-Clause):
// https://github.com/pypa/packaging/blob/main/LICENSE.BSD

package test

import (
	"errors"
	"testing"

	"github.com/mikeschinkel/go-versions"
)

// pep440Versions is the VERSIONS list of pypa/packaging's
// tests/test_version.py, which that file says "must be in the correct
// sorting order". It exercises every ordering rule of PEP 440's "Summary of
// permitted suffixes and relative ordering" section.
var pep440Versions = []string{
	// Implicit epoch of 0
	"1.0.dev0",
	"1.0.dev456",
	"1.0.dev456+local",
	"1.0a0",
	"1.0a0.post0.dev0",
	"1.0a0.post0",
	"1.0a1.dev1",
	"1.0a1.dev1+local",
	"1.0a1",
	"1.0a1+local",
	"1.0b0",
	"1.0b1.dev456",
	"1.0b2",
	"1.0b2.post345.dev456",
	"1.0b2.post345",
	"1.0b2-346",
	"1.0rc0",
	"1.0rc1.dev1",
	"1.0c1",
	"1.0rc2",
	"1.0",
	"1.0.post0.dev0",
	"1.0.post0",
	"1.0.post456.dev34",
	"1.0.post456",
	"1.0.post456+local",
	"1.0.1.dev1",
	"1.0.1a1",
	"1.0.1",
	"1.0.1+local",
	"1.0.1.post1",
	"1.1.dev1",
	"1.2+a",
	"1.2+abc",
	"1.2+abcdef",
	"1.2+def",
	"1.2+0",
	"1.2+1",
	"1.2+1.abc",
	"1.2+1.1",
	"1.2+1.1.0",
	"1.2+2",
	"1.2+123",
	"1.2+123456",
	"1.2.r32+123456",
	"1.2.rev33+123456",
	// Explicit epoch of 1
	"1!1.0.dev0",
	"1!1.0.dev456",
	"1!1.0.dev456+local",
	"1!1.0a0",
	"1!1.0a0.post0.dev0",
	"1!1.0a0.post0",
	"1!1.0a1.dev1",
	"1!1.0a1.dev1+local",
	"1!1.0a1",
	"1!1.0a1+local",
	"1!1.0b0",
	"1!1.0b1.dev456",
	"1!1.0b2",
	"1!1.0b2.post345.dev456",
	"1!1.0b2.post345",
	"1!1.0b2-346",
	"1!1.0rc0",
	"1!1.0rc1.dev1",
	"1!1.0c1",
	"1!1.0rc2",
	"1!1.0",
	"1!1.0.post0.dev0",
	"1!1.0.post0",
	"1!1.0.post456.dev34",
	"1!1.0.post456",
	"1!1.0.post456+local",
	"1!1.0.1.dev1",
	"1!1.0.1a1",
	"1!1.0.1",
	"1!1.0.1+local",
	"1!1.0.1.post1",
	"1!1.1.dev1",
	"1!1.2+a",
	"1!1.2+abc",
	"1!1.2+abcdef",
	"1!1.2+def",
	"1!1.2+0",
	"1!1.2+1",
	"1!1.2+1.abc",
	"1!1.2+1.1",
	"1!1.2+1.1.0",
	"1!1.2+2",
	"1!1.2+123",
	"1!1.2+123456",
	"1!1.2.r32+123456",
	"1!1.2.rev33+123456",
}

func TestPEP440OrderPackagingVersions(t *testing.T) {
	// Spec: test_version.py VERSIONS has 1.0b2.post345.dev456 < 1.0b2.post345 < 1.0b2-346.
	assertAscending(t, versions.PEP440{}, pep440Versions)
}

// TestPEP440PostReleaseWithDevRelease checks PEP 440's rule that a
// post-release's own dev release sorts before it and after the previous
// post-release: "X.Y.postN.devM" is a developmental release of X.Y.postN.
func TestPEP440PostReleaseWithDevRelease(t *testing.T) {
	// Spec: PEP 440 "Developmental releases of post-releases": 1.0.post1.dev5 < 1.0.post1 < 1.0.post2.
	assertAscending(t, versions.PEP440{}, []string{
		"1.0.post0",
		"1.0.post1.dev5",
		"1.0.post1",
		"1.0.post2.dev1",
		"1.0.post2",
	})
}

// TestPEP440Normalisation checks texts PEP 440's "Normalization" section
// reads as the same version, from test_version.py's
// test_normalized_versions and the section's own examples. Each pair
// compares 0, and Equal is false because the texts differ.
//
// Omitted: packaging's cases with surrounding whitespace ("   v1.0\t\n"),
// which PEP 440 allows but dt.Version refuses before any scheme sees it.
func TestPEP440Normalisation(t *testing.T) {
	assertSamePrecedence(t, versions.PEP440{}, []samePrecedence{
		// Release padding: "Release segment ... 1.0 == 1.0.0".
		{a: "1.0", b: "1.0.0"},
		{a: "1", b: "1.0.0.0"},
		{a: "1.0", b: "1.0.0.0.0"},
		// Integer normalisation.
		{a: "01.2", b: "1.2"},
		{a: "1.01", b: "1.1"},
		{a: "1.0a05", b: "1.0a5"},
		{a: "1.0b07", b: "1.0b7"},
		{a: "1.0c056", b: "1.0rc56"},
		{a: "1.0rc09", b: "1.0rc9"},
		{a: "1.0.post000", b: "1.0.post0"},
		{a: "1.1.dev09000", b: "1.1.dev9000"},
		{a: "00!1.2", b: "1.2"},
		{a: "0100!0.0", b: "100!0.0"},
		// Pre-release spelling and separators.
		{a: "1.0alpha1", b: "1.0a1"},
		{a: "1.0a", b: "1.0a0"},
		{a: "1.0.a", b: "1.0a0"},
		{a: "1.0.a1", b: "1.0a1"},
		{a: "1.0-a", b: "1.0a0"},
		{a: "1.0-a1", b: "1.0a1"},
		{a: "1.0alpha", b: "1.0a0"},
		{a: "1.0.alpha1", b: "1.0a1"},
		{a: "1.0-alpha1", b: "1.0a1"},
		{a: "1.0_a1", b: "1.0a1"},
		{a: "1.0beta", b: "1.0b0"},
		{a: "1.0.beta1", b: "1.0b1"},
		{a: "1.0-b1", b: "1.0b1"},
		{a: "1.0c", b: "1.0rc0"},
		{a: "1.0c1", b: "1.0rc1"},
		{a: "1.0.c1", b: "1.0rc1"},
		{a: "1.0-rc1", b: "1.0rc1"},
		{a: "1.0pre1", b: "1.0rc1"},
		{a: "1.0preview1", b: "1.0rc1"},
		// Post-release spelling, separators and the implicit form.
		{a: "1.0-1", b: "1.0.post1"},
		{a: "1.0-5", b: "1.0.post5"},
		{a: "1.0post", b: "1.0.post0"},
		{a: "1.0.post", b: "1.0.post0"},
		{a: "1.0post1", b: "1.0.post1"},
		{a: "1.0-post1", b: "1.0.post1"},
		{a: "1.0r", b: "1.0.post0"},
		{a: "1.0rev", b: "1.0.post0"},
		{a: "1.0.r1", b: "1.0.post1"},
		{a: "1.0.rev1", b: "1.0.post1"},
		{a: "1.0-r5", b: "1.0.post5"},
		{a: "1.0-rev5", b: "1.0.post5"},
		// Development release spelling and separators.
		{a: "1.0dev", b: "1.0.dev0"},
		{a: "1.0.dev", b: "1.0.dev0"},
		{a: "1.0dev1", b: "1.0.dev1"},
		{a: "1.0-dev", b: "1.0.dev0"},
		{a: "1.0-dev1", b: "1.0.dev1"},
		// Case insensitivity.
		{a: "1.0DEV", b: "1.0.dev0"},
		{a: "1.0.DEV1", b: "1.0.dev1"},
		{a: "1.0A", b: "1.0a0"},
		{a: "1.0ALPHA1", b: "1.0a1"},
		{a: "1.0B1", b: "1.0b1"},
		{a: "1.0BETA", b: "1.0b0"},
		{a: "1.0C1", b: "1.0rc1"},
		{a: "1.0RC1", b: "1.0rc1"},
		{a: "1.0POST1", b: "1.0.post1"},
		{a: "1.0-POST", b: "1.0.post0"},
		{a: "1.0+AbC", b: "1.0+abc"},
		// Local version separators: "-" and "_" normalise to ".".
		{a: "1.0+ubuntu-1", b: "1.0+ubuntu.1"},
		{a: "1.0+ubuntu_1", b: "1.0+ubuntu.1"},
		// Leading "v".
		{a: "v1.0", b: "1.0"},
	})
}

// TestPEP440LocalNumericSegments checks PEP 440's local-version rule that
// numeric segments compare as integers: "+1.01" and "+1.1" are the same.
func TestPEP440LocalNumericSegments(t *testing.T) {
	assertSamePrecedence(t, versions.PEP440{}, []samePrecedence{
		{a: "1.0+1.01", b: "1.0+1.1"},
		{a: "1.0+deadbeef.0", b: "1.0+deadbeef.00"},
	})
}

// TestPEP440IsPreRelease checks which versions are pre-releases or dev
// releases, which PEP 440 groups together for exclusion, from
// test_version.py's test_version_is_prerelease.
func TestPEP440IsPreRelease(t *testing.T) {
	tests := []struct {
		text string
		want bool
	}{
		{text: "1.0.dev0", want: true},
		{text: "1.0.dev1", want: true},
		{text: "1.0a1.dev1", want: true},
		{text: "1.0a1", want: true},
		{text: "1.0b1", want: true},
		{text: "1.0rc1", want: true},
		{text: "1.0a1.post1.dev1", want: true},
		{text: "1.0.post1.dev1", want: true},
		{text: "1.0", want: false},
		{text: "1.0+dev", want: false},
		{text: "1.0.post1", want: false},
		{text: "1.0+local", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.text, func(t *testing.T) {
			v := mustParse(t, tc.text, versions.PEP440{})
			if got := v.IsPreRelease(); got != tc.want {
				t.Errorf("IsPreRelease() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestPEP440Invalid checks the invalid versions of test_version.py's
// test_invalid_versions, plus test_parse_raises.
func TestPEP440Invalid(t *testing.T) {
	assertInvalid(t, versions.PEP440{}, []string{
		"lolwat",
		"french toast",
		// Invalid local versions.
		"1.0+a+",
		"1.0++",
		"1.0+_foobar",
		"1.0+foo&asd",
		"1.0+1+1",
		// Spaces inside a version.
		"1. 0",
		"1 .0",
		"1. 0a1",
		"1 .0a1",
		"1.0 a1",
		"1.0a 1",
		// Numbers must be ASCII.
		"٠١٢.٣٤٥.٦٧٨٩",
		// Empty release components.
		".",
		"..",
		"1..0",
		"1.0.",
		".1.0",
		"1..2.3",
		// A non-ASCII letter that matches [a-z] under Unicode case folding.
		"1.0+İ",
	})
}

// TestPEP440InvalidUnicodeFolding checks that letters outside ASCII are
// refused even where Unicode case folding maps them to an ASCII letter of a
// PEP 440 keyword: U+017F (long s) folds to "s", U+212A (Kelvin) to "k".
func TestPEP440InvalidUnicodeFolding(t *testing.T) {
	// Spec: PEP 440 "Public version scheme" and "Local version identifiers" are ASCII-only; Unicode case folding must not admit "ſ" (U+017F) or "K" (U+212A).
	assertInvalid(t, versions.PEP440{}, []string{
		"1.0.poſt1",
		"1.0+K",
		"1.2.3prevıew1",
	})
}

// TestPEP440InvalidCarriesSentinel checks that a refusal by the scheme
// carries ErrInvalidVersion.
func TestPEP440InvalidCarriesSentinel(t *testing.T) {
	_, err := parseVersion("1.0+foo&asd", versions.PEP440{})
	if !errors.Is(err, versions.ErrInvalidVersion) {
		t.Errorf("error %v is not ErrInvalidVersion", err)
	}
}
