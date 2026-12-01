// Test cases in this file are copied from pypa/packaging's tests,
// https://github.com/pypa/packaging/tree/main/tests (test_specifiers.py).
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

// The "pep440:" syntax is PEP 440's "Version specifiers" section, matched
// as pypa/packaging does. The cases come from packaging's
// tests/test_specifiers.py.
//
// Pre-releases: test_specifiers.py's test_specifiers table runs with
// prereleases=True, and current packaging's contains() admits pre-releases
// by default. This package follows PEP 440's default instead ("exclude all
// other pre-releases" unless a specifier names one), as its doc comment
// states. So a row of that table whose candidate is a pre-release or dev
// release is kept only when its specifier itself names a pre-release, or
// when its expected result is false (which no pre-release rule changes).
// TestPEP440SpecifierPreReleaseRule covers the exclusion itself.

// pep440SpecifierMatches is test_specifiers.py's test_specifiers table,
// filtered as described above.
var pep440SpecifierMatches = []matchCase{
	// Equality.
	{constraint: "==2", version: "2.0", want: true},
	{constraint: "==2.0", version: "2.0", want: true},
	{constraint: "==2.0.0", version: "2.0", want: true},
	{constraint: "==2", version: "2.0+deadbeef", want: true},
	{constraint: "==2.0", version: "2.0+deadbeef", want: true},
	{constraint: "==2.0.0", version: "2.0+deadbeef", want: true},
	{constraint: "==2+deadbeef", version: "2.0+deadbeef", want: true},
	{constraint: "==2.0+deadbeef", version: "2.0+deadbeef", want: true},
	{constraint: "==2.0.0+deadbeef", version: "2.0+deadbeef", want: true},
	{constraint: "==2.0.0+deadbeef.00", version: "2.0+deadbeef.0", want: true},
	{constraint: "==2", version: "2.1", want: false},
	{constraint: "==2.0", version: "2.1", want: false},
	{constraint: "==2.0.0", version: "2.1", want: false},
	{constraint: "==2.0+deadbeef", version: "2.0", want: false},
	// Equality with a prefix.
	{constraint: "==2.*", version: "2", want: true},
	{constraint: "==2.0.*", version: "2", want: true},
	{constraint: "==2.0.0.*", version: "2", want: true},
	{constraint: "==0!2.*", version: "2", want: true},
	{constraint: "==2.*", version: "0!2", want: true},
	{constraint: "==2.*", version: "2.0", want: true},
	{constraint: "==2.*", version: "2.0.0", want: true},
	{constraint: "==2.0.*", version: "2.0.0.0", want: true},
	{constraint: "==2.1.*", version: "2.1+local.version", want: true},
	{constraint: "==3.*", version: "2.0", want: false},
	{constraint: "==2.0.*", version: "2.1", want: false},
	{constraint: "==2.0.0.*", version: "3", want: false},
	{constraint: "==2.0.*", version: "2.1.0.0", want: false},
	// Inequality.
	{constraint: "!=2", version: "2.1", want: true},
	{constraint: "!=2.0", version: "2.1", want: true},
	{constraint: "!=2", version: "2.0.1", want: true},
	{constraint: "!=2.0", version: "2.0.1", want: true},
	{constraint: "!=2.0.0", version: "2.0.1", want: true},
	{constraint: "!=2.0+deadbeef", version: "2.0", want: true},
	{constraint: "!=2", version: "2.0", want: false},
	{constraint: "!=2.0", version: "2.0", want: false},
	{constraint: "!=2.0.0", version: "2.0", want: false},
	{constraint: "!=2", version: "2.0+deadbeef", want: false},
	{constraint: "!=2.0", version: "2.0+deadbeef", want: false},
	{constraint: "!=2.0.0", version: "2.0+deadbeef", want: false},
	{constraint: "!=2+deadbeef", version: "2.0+deadbeef", want: false},
	{constraint: "!=2.0+deadbeef", version: "2.0+deadbeef", want: false},
	{constraint: "!=2.0.0+deadbeef", version: "2.0+deadbeef", want: false},
	{constraint: "!=2.0.0+deadbeef.00", version: "2.0+deadbeef.0", want: false},
	// Inequality with a prefix.
	{constraint: "!=3.*", version: "2.0", want: true},
	{constraint: "!=2.0.*", version: "2.1", want: true},
	{constraint: "!=2.0.0.*", version: "3", want: true},
	{constraint: "!=2.0.*", version: "2.1.0.0", want: true},
	{constraint: "!=2.*", version: "2.dev1", want: false},
	{constraint: "!=2.*", version: "2a1", want: false},
	{constraint: "!=2.*", version: "2a1.post1", want: false},
	{constraint: "!=2.*", version: "2b1", want: false},
	{constraint: "!=2.*", version: "2b1.dev1", want: false},
	{constraint: "!=2.*", version: "2c1", want: false},
	{constraint: "!=2.*", version: "2c1.post1.dev1", want: false},
	{constraint: "!=2.0.*", version: "2c1.post1.dev1", want: false},
	{constraint: "!=2.*", version: "2rc1", want: false},
	{constraint: "!=2.0.*", version: "2rc1", want: false},
	{constraint: "!=2.*", version: "2", want: false},
	{constraint: "!=2.0.*", version: "2", want: false},
	{constraint: "!=2.0.0.*", version: "2", want: false},
	{constraint: "!=2.*", version: "2.0", want: false},
	{constraint: "!=2.*", version: "2.0.0", want: false},
	{constraint: "!=2.0.*", version: "2.0.0.0", want: false},
	// Greater than or equal.
	{constraint: ">=2", version: "2.0", want: true},
	{constraint: ">=2.0", version: "2.0", want: true},
	{constraint: ">=2.0.0", version: "2.0", want: true},
	{constraint: ">=2", version: "2.0.post1", want: true},
	{constraint: ">=2", version: "3", want: true},
	{constraint: ">=3.0.0a7", version: "3.0.0a8", want: true},
	{constraint: ">=2", version: "2.0.dev1", want: false},
	{constraint: ">=2", version: "2.0a1", want: false},
	{constraint: ">=2", version: "2.0a1.dev1", want: false},
	{constraint: ">=2", version: "2.0b1", want: false},
	{constraint: ">=2", version: "2.0b1.post1", want: false},
	{constraint: ">=2", version: "2.0c1", want: false},
	{constraint: ">=2", version: "2.0c1.post1.dev1", want: false},
	{constraint: ">=2", version: "2.0rc1", want: false},
	{constraint: ">=2", version: "1", want: false},
	// Less than or equal.
	{constraint: "<=2", version: "2.0", want: true},
	{constraint: "<=2.0", version: "2.0", want: true},
	{constraint: "<=2.0.0", version: "2.0", want: true},
	{constraint: "<=2", version: "1", want: true},
	{constraint: "<=3.0.0a8", version: "3.0.0a7", want: true},
	{constraint: "<=2", version: "2.0.post1", want: false},
	{constraint: "<=2", version: "2.0.post1.dev1", want: false},
	{constraint: "<=2", version: "3", want: false},
	// Greater than.
	{constraint: ">2", version: "3", want: true},
	{constraint: ">2.0", version: "2.1", want: true},
	{constraint: ">2", version: "2.0.1", want: true},
	{constraint: ">2", version: "2.1.post1", want: true},
	{constraint: ">2", version: "2.1+local.version", want: true},
	{constraint: ">3.0.0a7", version: "3.0.0a8", want: true},
	{constraint: ">2", version: "1", want: false},
	{constraint: ">2", version: "2.0.dev1", want: false},
	{constraint: ">2", version: "2.0a1", want: false},
	{constraint: ">2", version: "2.0a1.post1", want: false},
	{constraint: ">2", version: "2.0b1", want: false},
	{constraint: ">2", version: "2.0b1.dev1", want: false},
	{constraint: ">2", version: "2.0c1", want: false},
	{constraint: ">2", version: "2.0c1.post1.dev1", want: false},
	{constraint: ">2", version: "2.0rc1", want: false},
	{constraint: ">2", version: "2.0", want: false},
	{constraint: ">2", version: "2.0.post1", want: false},
	{constraint: ">2", version: "2.0.post1.dev1", want: false},
	{constraint: ">2", version: "2.0+local.version", want: false},
	{constraint: ">4.1.0a2.dev1234", version: "4.1.0a2.dev1234+local", want: false},
	// ">V" against local versions of V itself, where V has a pre-, post- or
	// dev-release segment.
	{constraint: ">1.0a1", version: "1.0a1+local", want: false},
	{constraint: ">1.0b1", version: "1.0b1+local", want: false},
	{constraint: ">1.0rc1", version: "1.0rc1+local", want: false},
	{constraint: ">1.0.post1", version: "1.0.post1+local", want: false},
	{constraint: ">1.0.dev1", version: "1.0.dev1+local", want: false},
	{constraint: ">1.0a1.dev1", version: "1.0a1.dev1+local", want: false},
	{constraint: ">1.0.post1.dev1", version: "1.0.post1.dev1+local", want: false},
	// Less than.
	{constraint: "<2", version: "1", want: true},
	{constraint: "<2.1", version: "2.0", want: true},
	{constraint: "<3.0.0a8", version: "3.0.0a7", want: true},
	{constraint: "<2", version: "2.0.dev1", want: false},
	{constraint: "<2", version: "2.0a1", want: false},
	{constraint: "<2", version: "2.0a1.post1", want: false},
	{constraint: "<2", version: "2.0b1", want: false},
	{constraint: "<2", version: "2.0b2.dev1", want: false},
	{constraint: "<2", version: "2.0c1", want: false},
	{constraint: "<2", version: "2.0c1.post1.dev1", want: false},
	{constraint: "<2", version: "2.0rc1", want: false},
	{constraint: "<2", version: "2.0", want: false},
	{constraint: "<2", version: "2.post1", want: false},
	{constraint: "<2", version: "2.post1.dev1", want: false},
	{constraint: "<2", version: "3", want: false},
	// Compatible release.
	{constraint: "~=1.0", version: "1", want: true},
	{constraint: "~=1.0", version: "1.0.1", want: true},
	{constraint: "~=1.0", version: "1.1", want: true},
	{constraint: "~=1.0", version: "1.9999999", want: true},
	{constraint: "~=1.0a1", version: "1.1", want: true},
	{constraint: "~=2022.01.01", version: "2022.01.01", want: true},
	{constraint: "~=1.0", version: "2.0", want: false},
	{constraint: "~=1.0.0", version: "1.1.0", want: false},
	{constraint: "~=1.0.0", version: "1.1.post1", want: false},
	// Epochs.
	{constraint: "~=2!1.0", version: "2!1.0", want: true},
	{constraint: "==2!1.*", version: "2!1.0", want: true},
	{constraint: "==2!1.0", version: "2!1.0", want: true},
	{constraint: "!=1.0", version: "2!1.0", want: true},
	{constraint: "==2!1.0.0.0.*", version: "2!1.0.0", want: true},
	{constraint: "==2!1.0.*", version: "2!1.0.0", want: true},
	{constraint: "==2!1.*", version: "2!1.0.0", want: true},
	{constraint: "!=2!1.0", version: "1.0", want: true},
	{constraint: "<=2!0.1", version: "1.0", want: true},
	{constraint: ">=2.0", version: "2!1.0", want: true},
	{constraint: "<2!0.1", version: "1.0", want: true},
	{constraint: ">2.0", version: "2!1.0", want: true},
	{constraint: "~=2!1.0", version: "1.0", want: false},
	{constraint: "~=1.0", version: "2!1.0", want: false},
	{constraint: "==1.0", version: "2!1.0", want: false},
	{constraint: "==2!1.0", version: "1.0", want: false},
	{constraint: "==1.0.0.*", version: "2!1.0", want: false},
	{constraint: "==2!1.0.0.*", version: "1.0", want: false},
	{constraint: "==1.*", version: "2!1.0", want: false},
	{constraint: "==2!1.*", version: "1.0", want: false},
	{constraint: "!=2!1.0", version: "2!1.0", want: false},
	// Normalisation.
	{constraint: ">2.0dev", version: "2.0.5", want: true},
	// PEP 440 "Version matching" examples for the version 1.1.post1.
	{constraint: "==1.1", version: "1.1.post1", want: false},
	{constraint: "==1.1.post1", version: "1.1.post1", want: true},
	{constraint: "==1.1.*", version: "1.1.post1", want: true},
}

// pep440SpecifierLocalGreaterThan are test_specifiers.py's rows checking
// that ">V" excludes only local versions of V itself, not local versions of
// a later version with the same release numbers. PEP 440: "The exclusive
// ordered comparison >V ... MUST NOT match a local version of the specified
// version."
var pep440SpecifierLocalGreaterThan = []matchCase{
	{constraint: ">1.0.dev1", version: "1.0+local", want: true},
	{constraint: ">4.1.0a2.dev1234", version: "4.1.0a2.dev1235+local", want: true},
	{constraint: ">1.0a1", version: "1.0a2+local", want: true},
	{constraint: ">1.0b1", version: "1.0b2+local", want: true},
	{constraint: ">1.0rc1", version: "1.0rc2+local", want: true},
	{constraint: ">1.0.post1", version: "1.0.post2+local", want: true},
	{constraint: ">1.0.dev1", version: "1.0.dev2+local", want: true},
	{constraint: ">1.0a1.dev1", version: "1.0a1.dev2+local", want: true},
	{constraint: ">1.0.post1.dev1", version: "1.0.post1.dev2+local", want: true},
}

// pep440SpecifierPostAndPreBoundaries are test_specifiers.py's
// test_specifiers_prereleases rows whose specifier names a pre-release, or
// whose candidate is not one, so the default pre-release rule does not
// decide them. They pin down "post-release of V" (PEP 440: ">V MUST NOT
// allow a post-release of the given version unless V itself is a post
// release") and "pre-release of V" ("<V MUST NOT allow a pre-release of the
// specified version unless the specified version is itself a pre-release").
var pep440SpecifierPostAndPreBoundaries = []matchCase{
	{constraint: ">=2.0.dev1", version: "2.0a1", want: true},
	{constraint: "<=2.0.dev1", version: "1.0a1", want: true},
	{constraint: "<2.0a2", version: "2.0a1", want: true},
	{constraint: ">1.0.dev1", version: "1.0.dev0", want: false},
	{constraint: ">1.0.dev1", version: "1.0.dev2", want: true},
	// A post-release of the final release is not a post-release of one of
	// its pre- or dev releases.
	// Spec: PEP 440 ">V MUST NOT allow a post-release of the given version"; 1.0.post0 is not a post-release of 1.0.dev1/1.0a1 (packaging test_specifiers_prereleases).
	{constraint: ">1.0.dev1", version: "1.0.post0", want: true},
	{constraint: ">1.0.dev1", version: "1.0.post1", want: true},
	{constraint: ">1.0.dev0", version: "1.0.post0", want: true},
	{constraint: ">1.0a1", version: "1.0.post0", want: true},
	{constraint: ">1.0b1", version: "1.0.post0", want: true},
	{constraint: ">1.0rc1", version: "1.0.post0", want: true},
	{constraint: ">1.0a1", version: "1.0a1.post0", want: false},
	{constraint: ">1.0b2", version: "1.0b2.post0", want: false},
	{constraint: ">1.0rc1", version: "1.0rc1.post0", want: false},
	// Spec: PEP 440 ">V MUST NOT allow a post-release of the given version"; 1.0a2.post0 is a post-release of 1.0a2, not of 1.0a1.
	{constraint: ">1.0a1", version: "1.0a2.post0", want: true},
	{constraint: ">1.0b1", version: "1.0b2.post0", want: true},
	{constraint: ">1.0.dev1", version: "1.0", want: true},
	{constraint: ">1.0.dev1", version: "1.0a1", want: true},
	{constraint: ">1.0.dev1", version: "1.1", want: true},
	{constraint: ">1.0", version: "1.0.post0", want: false},
	{constraint: ">1.0", version: "1.0.post1", want: false},
	{constraint: ">1.0", version: "2.0.post0", want: true},
	{constraint: ">1.0", version: "0.9.post0", want: false},
	{constraint: ">1.0.dev1", version: "1.1.post0", want: true},
	{constraint: ">1.0.dev1", version: "0.9.post0", want: false},
	{constraint: "<1.0.post1", version: "1.0", want: true},
	{constraint: "<1.0.post1", version: "1.0.post0", want: true},
	{constraint: "<1.0.post1", version: "0.9", want: true},
	{constraint: "<1.0.post0", version: "1.0", want: true},
	{constraint: "<1.0.post10", version: "1.0.post9", want: true},
	{constraint: "<1.0.post1", version: "1.0+local", want: true},
	{constraint: "<1.0.post1", version: "1.0.post0+local", want: true},
	// "<V.postN" with pre-releases allowed by a second clause: a
	// pre-release of the base release is not a pre-release of V.postN,
	// but a dev release of V.postN itself is.
	// Spec: PEP 440 "<V MUST NOT allow a pre-release of the specified version"; 1.0a1 and 1.0.post0.dev0 are not pre-releases of 1.0.post1 (packaging test_specifiers_prereleases).
	{constraint: ">=0.1.dev0, <1.0.post1", version: "1.0a1", want: true},
	{constraint: ">=0.1.dev0, <1.0.post1", version: "1.0rc1", want: true},
	{constraint: ">=0.1.dev0, <1.0.post1", version: "1.0.dev0", want: true},
	{constraint: ">=0.1.dev0, <1.0.post1", version: "1.0.post0.dev0", want: true},
	{constraint: ">=0.1.dev0, <1.0.post1", version: "1.0.post1.dev0", want: false},
	{constraint: ">=0.1.dev0, <1.0.post0", version: "1.0.post0.dev0", want: false},
	// "<V" with pre-releases allowed by a second clause still excludes
	// pre-releases of V.
	{constraint: ">=0.1.dev0, <1.0", version: "1.0.0.dev1", want: false},
	{constraint: ">=0.1.dev0, <1.0", version: "1.0a1", want: false},
	{constraint: ">=0.1.dev0, <1.0", version: "0.9.0.dev1", want: true},
	{constraint: ">=1.0a1, <2.0", version: "2.0a1", want: false},
	{constraint: ">=1.0a1, <2.0", version: "1.5a1", want: true},
}

// pep440ArbitraryEquality is test_specifiers.py's test_arbitrary_equality
// and test_arbitrary_equality_normalization rows whose candidate is a
// version: "===" compares the text, case-insensitively, without
// normalisation.
var pep440ArbitraryEquality = []matchCase{
	{constraint: "===1.0", version: "1.0.0", want: false},
	{constraint: "===1.0", version: "1.0.dev0", want: false},
	{constraint: "===1.0", version: "1.0", want: true},
	{constraint: "===1.0.dev0", version: "1.0.dev0", want: true},
	{constraint: "===1.0", version: "1.0+downstream1", want: false},
	{constraint: "===1.0+downstream1", version: "1.0", want: false},
	{constraint: "===1.0a1", version: "1.0a1", want: true},
	{constraint: "===1.0A1", version: "1.0a1", want: true},
	{constraint: "===1.0a1", version: "1.0A1", want: true},
	{constraint: "===1.0B1", version: "1.0b1", want: true},
	{constraint: "===1.0rc1", version: "1.0RC1", want: true},
	{constraint: "===1.0.POST1", version: "1.0.post1", want: true},
	{constraint: "===1.0.dev1", version: "1.0.DEV1", want: true},
	{constraint: "===1.0+LOCAL", version: "1.0+local", want: true},
	{constraint: "===1.0+abc", version: "1.0+AbC", want: true},
	{constraint: "===1.0A1.POST2.DEV3", version: "1.0a1.post2.dev3", want: true},
	{constraint: "===1.1", version: "1.01", want: false},
	{constraint: "===1.01", version: "1.1", want: false},
	{constraint: "===1.01", version: "1.01", want: true},
	{constraint: "===1.a1", version: "1.a1", want: true},
	{constraint: "===1a1", version: "1.a1", want: false},
	{constraint: "===0!1.0", version: "0!1.0", want: true},
	{constraint: "===0!1.0", version: "1.0", want: false},
	{constraint: "===1.0", version: "0!1.0", want: false},
	{constraint: "===01.0", version: "1.0", want: false},
	{constraint: "===1.0-1", version: "1.0-1", want: true},
	{constraint: "===1.0-1", version: "1.0.post1", want: false},
	{constraint: "===1.0.dev01", version: "1.0.dev1", want: false},
	// test_contains_arbitrary_equality_contains, combined with other
	// operators.
	{constraint: ">=1.0,===1.5", version: "1.5", want: true},
	{constraint: ">=2.0,===1.5", version: "1.5", want: false},
	{constraint: ">=1.0,===2.5", version: "2.5", want: true},
	{constraint: ">=1.0,===1.01", version: "1.01", want: true},
	{constraint: ">=1.0,===1.1", version: "1.01", want: false},
	{constraint: ">=1.0,!=2.0", version: "1.5", want: true},
}

func withPEP440Prefix(cases []matchCase) []matchCase {
	out := make([]matchCase, len(cases))
	for i, tc := range cases {
		out[i] = matchCase{constraint: "pep440:" + tc.constraint, version: tc.version, want: tc.want}
	}
	return out
}

func TestPEP440SpecifierMatches(t *testing.T) {
	assertMatches(t, versions.PEP440{}, nil, withPEP440Prefix(pep440SpecifierMatches))
}

func TestPEP440SpecifierLocalGreaterThan(t *testing.T) {
	// Spec: PEP 440 "Exclusive ordered comparison": >V must not match a local version *of V*; 1.0a2+local is not a local version of 1.0a1 (packaging test_specifiers.py expects true).
	assertMatches(t, versions.PEP440{}, nil, withPEP440Prefix(pep440SpecifierLocalGreaterThan))
}

func TestPEP440SpecifierPostAndPreBoundaries(t *testing.T) {
	assertMatches(t, versions.PEP440{}, nil, withPEP440Prefix(pep440SpecifierPostAndPreBoundaries))
}

func TestPEP440SpecifierArbitraryEquality(t *testing.T) {
	assertMatches(t, versions.PEP440{}, nil, withPEP440Prefix(pep440ArbitraryEquality))
}

// TestPEP440SpecifierPreReleaseRule checks PEP 440's default handling of
// pre-releases ("Handling of pre-releases"): excluded unless a specifier
// clause other than "!=" names a pre-release or dev release, as packaging's
// Specifier.prereleases detects (test_specifier_prereleases_detection).
func TestPEP440SpecifierPreReleaseRule(t *testing.T) {
	assertMatches(t, versions.PEP440{}, nil, withPEP440Prefix([]matchCase{
		{constraint: ">=1.0", version: "2.0.dev1", want: false},
		{constraint: ">=1.0,<2.0", version: "1.5a1", want: false},
		{constraint: "==1.*", version: "1.5.0a1", want: false},
		{constraint: "==1.0.*", version: "1.0.dev1", want: false},
		{constraint: "~=1.0", version: "1.1.0.dev1", want: false},
		{constraint: "!=2.0", version: "2.0.dev1", want: false},
		{constraint: "!=1.0.dev1", version: "1.5a1", want: false},
		{constraint: "==2.0.dev1", version: "2.0.dev1", want: true},
		{constraint: ">=1.0a1", version: "1.0a1", want: true},
		{constraint: ">=1.0.dev1", version: "1.0.0.dev1", want: true},
		{constraint: "<1.0.dev1", version: "0.9.dev0", want: true},
		{constraint: ">1.0.dev1", version: "1.1.dev1", want: true},
		{constraint: "~=1.0.dev1", version: "1.0.dev2", want: true},
		{constraint: "<=1.0.dev1", version: "1.0.dev1", want: true},
		{constraint: ">=1.0a1,<2.0", version: "1.5a1", want: true},
		// The allowance is for the whole specifier, not only the release
		// the clause names.
		{constraint: ">=1.0a1", version: "2.0a1", want: true},
		{constraint: ">=1.0.dev1", version: "1.5b2", want: true},
		{constraint: "~=1.0", version: "1.1.0", want: true},
	}))
}

// TestPEP440SpecifierInvalid checks test_specifiers.py's
// test_specifiers_invalid, plus specifiers PEP 440 refuses for this syntax.
func TestPEP440SpecifierInvalid(t *testing.T) {
	tests := []struct {
		body string
		// also is a category sentinel the error must carry, or nil.
		also error
	}{
		// Operator-less: every clause needs an operator.
		{body: "2.0", also: versions.ErrUnsupportedOperator},
		{body: ">=1.0, 2.0", also: versions.ErrUnsupportedOperator},
		// Invalid operator.
		{body: "=>2.0", also: versions.ErrUnsupportedOperator},
		{body: "=2.0", also: versions.ErrUnsupportedOperator},
		{body: "^2.0", also: versions.ErrUnsupportedOperator},
		// Version-less.
		{body: "=="},
		{body: "==="},
		{body: "=== "},
		// Local segment on operators that don't support one.
		{body: "~=1.0+5", also: versions.ErrLocalNotAllowed},
		{body: ">=1.0+deadbeef", also: versions.ErrLocalNotAllowed},
		{body: "<=1.0+abc123", also: versions.ErrLocalNotAllowed},
		{body: ">1.0+watwat", also: versions.ErrLocalNotAllowed},
		{body: "<1.0+1.0", also: versions.ErrLocalNotAllowed},
		// Prefix matching on operators that don't support it.
		{body: "~=1.0.*", also: versions.ErrWildcardNotAllowed},
		{body: ">=1.0.*", also: versions.ErrWildcardNotAllowed},
		{body: "<=1.0.*", also: versions.ErrWildcardNotAllowed},
		{body: ">1.0.*", also: versions.ErrWildcardNotAllowed},
		{body: "<1.0.*", also: versions.ErrWildcardNotAllowed},
		// Local and prefix matching together.
		{body: "==1.0.*+5"},
		{body: "!=1.0.*+deadbeef"},
		// Prefix matching after a dev or local segment. (PEP 440 forbids only
		// these; packaging also refuses "==2.0a1.*" and "==2.0.post1.*", but
		// the PEP's text allows them, so they are not listed here.)
		{body: "==2.0.dev1.*"},
		{body: "!=2.0.dev1.*"},
		{body: "==1.0+5.*"},
		{body: "!=1.0+deadbeef.*"},
		// Prefix matching must come last.
		{body: "==1.0.*.5"},
		// "~=" needs two release numbers.
		{body: "~=1", also: versions.ErrWrongComponentCount},
		{body: "~=1.dev1"},
		// Non-ASCII letters that match [a-z] under Unicode case folding.
		{body: "==1.2+İ"},
		{body: "==1.2+İıſK"},
		{body: "~=1.2.3prevıew1"},
		// Spec: PEP 440 "Public version scheme" spells post-releases in ASCII; "poſt" (U+017F) is not "post" (packaging test_specifiers_invalid).
		{body: "~=1.2.3poſt1"},
		// Empty clauses.
		{body: ">=1.0,,<2.0", also: versions.ErrEmptyClause},
		{body: ">=1.0,", also: versions.ErrEmptyClause},
		// "||" is not PEP 440.
		{body: ">=1.0 || <0.5"},
	}
	for _, tc := range tests {
		t.Run(tc.body, func(t *testing.T) {
			c, err := versions.ParseConstraint("pep440:"+tc.body, versions.PEP440{}, nil)
			if err == nil {
				t.Fatalf("ParseConstraint(%q) = %q, want an error", "pep440:"+tc.body, c.String())
			}
			if !errors.Is(err, versions.ErrInvalidConstraint) {
				t.Errorf("error %v is not ErrInvalidConstraint", err)
			}
			if tc.also != nil && !errors.Is(err, tc.also) {
				t.Errorf("error %v is not %v", err, tc.also)
			}
		})
	}
}
