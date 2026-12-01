// Test cases in this file are copied from npm/node-semver's fixtures,
// https://github.com/npm/node-semver/tree/main/test/fixtures
// (range-include.js and range-exclude.js).
// Copyright (c) Isaac Z. Schlueter and Contributors.
// Used under the ISC License:
// https://github.com/npm/node-semver/blob/main/LICENSE

package test

import (
	"errors"
	"testing"

	"github.com/mikeschinkel/go-versions"
)

// npmRangeInclude is node-semver's test/fixtures/range-include.js: each
// version satisfies its range. Only entries in default mode are kept:
// entries with { loose: <truthy> }, { includePrerelease: true } or a bare
// `true` (loose) option are left out, as are entries whose range or version
// is not strict SemVer ("1.2.3pre+asdf", "1.0.0beta"). Entries whose option
// is falsy ({}, { loose: null }, { loose: 0 }, { loose: undefined }, /asdf/)
// run in default mode and are kept.
var npmRangeInclude = []matchCase{
	{constraint: "1.0.0 - 2.0.0", version: "1.2.3"},
	{constraint: "^1.2.3+build", version: "1.2.3"},
	{constraint: "^1.2.3+build", version: "1.3.0"},
	{constraint: "1.2.3-pre+asdf - 2.4.3-pre+asdf", version: "1.2.3"},
	{constraint: "1.2.3-pre+asdf - 2.4.3-pre+asdf", version: "1.2.3-pre.2"},
	{constraint: "1.2.3-pre+asdf - 2.4.3-pre+asdf", version: "2.4.3-alpha"},
	{constraint: "1.2.3+asdf - 2.4.3+asdf", version: "1.2.3"},
	{constraint: "1.0.0", version: "1.0.0"},
	{constraint: ">=*", version: "0.2.4"},
	{constraint: "", version: "1.0.0"},
	{constraint: "*", version: "1.2.3"},
	{constraint: ">=1.0.0", version: "1.0.0"},
	{constraint: ">=1.0.0", version: "1.0.1"},
	{constraint: ">=1.0.0", version: "1.1.0"},
	{constraint: ">1.0.0", version: "1.0.1"},
	{constraint: ">1.0.0", version: "1.1.0"},
	{constraint: "<=2.0.0", version: "2.0.0"},
	{constraint: "<=2.0.0", version: "1.9999.9999"},
	{constraint: "<=2.0.0", version: "0.2.9"},
	{constraint: "<2.0.0", version: "1.9999.9999"},
	{constraint: "<2.0.0", version: "0.2.9"},
	{constraint: ">= 1.0.0", version: "1.0.0"},
	{constraint: ">=  1.0.0", version: "1.0.1"},
	{constraint: ">=   1.0.0", version: "1.1.0"},
	{constraint: "> 1.0.0", version: "1.0.1"},
	{constraint: ">  1.0.0", version: "1.1.0"},
	{constraint: "<=   2.0.0", version: "2.0.0"},
	{constraint: "<= 2.0.0", version: "1.9999.9999"},
	{constraint: "<=  2.0.0", version: "0.2.9"},
	{constraint: "<    2.0.0", version: "1.9999.9999"},
	{constraint: "<\t2.0.0", version: "0.2.9"},
	{constraint: ">=0.1.97", version: "0.1.97"},
	{constraint: "0.1.20 || 1.2.4", version: "1.2.4"},
	{constraint: ">=0.2.3 || <0.0.1", version: "0.0.0"},
	{constraint: ">=0.2.3 || <0.0.1", version: "0.2.3"},
	{constraint: ">=0.2.3 || <0.0.1", version: "0.2.4"},
	{constraint: "||", version: "1.3.4"},
	{constraint: "2.x.x", version: "2.1.3"},
	{constraint: "1.2.x", version: "1.2.3"},
	{constraint: "1.2.x || 2.x", version: "2.1.3"},
	{constraint: "1.2.x || 2.x", version: "1.2.3"},
	{constraint: "x", version: "1.2.3"},
	{constraint: "2.*.*", version: "2.1.3"},
	{constraint: "1.2.*", version: "1.2.3"},
	{constraint: "1.2.* || 2.*", version: "2.1.3"},
	{constraint: "1.2.* || 2.*", version: "1.2.3"},
	{constraint: "*", version: "1.2.3"},
	{constraint: "2", version: "2.1.2"},
	{constraint: "2.3", version: "2.3.1"},
	{constraint: "~0.0.1", version: "0.0.1"},
	{constraint: "~0.0.1", version: "0.0.2"},
	{constraint: "~x", version: "0.0.9"},
	{constraint: "~2", version: "2.0.9"},
	{constraint: "~2.4", version: "2.4.0"},
	{constraint: "~2.4", version: "2.4.5"},
	{constraint: "~>3.2.1", version: "3.2.2"},
	{constraint: "~1", version: "1.2.3"},
	{constraint: "~>1", version: "1.2.3"},
	{constraint: "~> 1", version: "1.2.3"},
	{constraint: "~1.0", version: "1.0.2"},
	{constraint: "~ 1.0", version: "1.0.2"},
	{constraint: "~ 1.0.3", version: "1.0.12"},
	{constraint: ">=1", version: "1.0.0"},
	{constraint: ">= 1", version: "1.0.0"},
	{constraint: "<1.2", version: "1.1.1"},
	{constraint: "< 1.2", version: "1.1.1"},
	{constraint: "~v0.5.4-pre", version: "0.5.5"},
	{constraint: "~v0.5.4-pre", version: "0.5.4"},
	{constraint: "=0.7.x", version: "0.7.2"},
	{constraint: "<=0.7.x", version: "0.7.2"},
	{constraint: ">=0.7.x", version: "0.7.2"},
	{constraint: "<=0.7.x", version: "0.6.2"},
	{constraint: "~1.2.1 >=1.2.3", version: "1.2.3"},
	{constraint: "~1.2.1 =1.2.3", version: "1.2.3"},
	{constraint: "~1.2.1 1.2.3", version: "1.2.3"},
	{constraint: "~1.2.1 >=1.2.3 1.2.3", version: "1.2.3"},
	{constraint: "~1.2.1 1.2.3 >=1.2.3", version: "1.2.3"},
	{constraint: ">=1.2.1 1.2.3", version: "1.2.3"},
	{constraint: "1.2.3 >=1.2.1", version: "1.2.3"},
	{constraint: ">=1.2.3 >=1.2.1", version: "1.2.3"},
	{constraint: ">=1.2.1 >=1.2.3", version: "1.2.3"},
	{constraint: ">=1.2", version: "1.2.8"},
	{constraint: "^1.2.3", version: "1.8.1"},
	{constraint: "^0.1.2", version: "0.1.2"},
	{constraint: "^0.1", version: "0.1.2"},
	{constraint: "^0.0.1", version: "0.0.1"},
	{constraint: "^1.2", version: "1.4.2"},
	{constraint: "^1.2 ^1", version: "1.4.2"},
	{constraint: "^1.2.3-alpha", version: "1.2.3-pre"},
	{constraint: "^1.2.0-alpha", version: "1.2.0-pre"},
	{constraint: "^0.0.1-alpha", version: "0.0.1-beta"},
	{constraint: "^0.0.1-alpha", version: "0.0.1"},
	{constraint: "^0.1.1-alpha", version: "0.1.1-beta"},
	{constraint: "^x", version: "1.2.3"},
	{constraint: "x - 1.0.0", version: "0.9.7"},
	{constraint: "x - 1.x", version: "0.9.7"},
	{constraint: "1.0.0 - x", version: "1.9.7"},
	{constraint: "1.x - x", version: "1.9.7"},
	{constraint: "<=7.x", version: "7.9.9"},
}

// npmRangeExclude is node-semver's test/fixtures/range-exclude.js: each
// version does not satisfy its range. The same default-mode filter as
// npmRangeInclude applies, and the "invalid versions never satisfy" entries
// ("not a version", "glorp", false) are left out because they are not
// versions to parse.
var npmRangeExclude = []matchCase{
	{constraint: "1.0.0 - 2.0.0", version: "2.2.3"},
	{constraint: "1.2.3+asdf - 2.4.3+asdf", version: "1.2.3-pre.2"},
	{constraint: "1.2.3+asdf - 2.4.3+asdf", version: "2.4.3-alpha"},
	{constraint: "^1.2.3+build", version: "2.0.0"},
	{constraint: "^1.2.3+build", version: "1.2.0"},
	{constraint: "^1.2.3", version: "1.2.3-pre"},
	{constraint: "^1.2", version: "1.2.0-pre"},
	{constraint: ">1.2", version: "1.3.0-beta"},
	{constraint: "<=1.2.3", version: "1.2.3-beta"},
	{constraint: "^1.2.3", version: "1.2.3-beta"},
	{constraint: "=0.7.x", version: "0.7.0-asdf"},
	{constraint: ">=0.7.x", version: "0.7.0-asdf"},
	{constraint: "<=0.7.x", version: "0.7.0-asdf"},
	{constraint: "1.0.0", version: "1.0.1"},
	{constraint: ">=1.0.0", version: "0.0.0"},
	{constraint: ">=1.0.0", version: "0.0.1"},
	{constraint: ">=1.0.0", version: "0.1.0"},
	{constraint: ">1.0.0", version: "0.0.1"},
	{constraint: ">1.0.0", version: "0.1.0"},
	{constraint: "<=2.0.0", version: "3.0.0"},
	{constraint: "<=2.0.0", version: "2.9999.9999"},
	{constraint: "<=2.0.0", version: "2.2.9"},
	{constraint: "<2.0.0", version: "2.9999.9999"},
	{constraint: "<2.0.0", version: "2.2.9"},
	{constraint: ">=0.1.97", version: "0.1.93"},
	{constraint: "0.1.20 || 1.2.4", version: "1.2.3"},
	{constraint: ">=0.2.3 || <0.0.1", version: "0.0.3"},
	{constraint: ">=0.2.3 || <0.0.1", version: "0.2.2"},
	{constraint: "2.x.x", version: "1.1.3"},
	{constraint: "2.x.x", version: "3.1.3"},
	{constraint: "1.2.x", version: "1.3.3"},
	{constraint: "1.2.x || 2.x", version: "3.1.3"},
	{constraint: "1.2.x || 2.x", version: "1.1.3"},
	{constraint: "2.*.*", version: "1.1.3"},
	{constraint: "2.*.*", version: "3.1.3"},
	{constraint: "1.2.*", version: "1.3.3"},
	{constraint: "1.2.* || 2.*", version: "3.1.3"},
	{constraint: "1.2.* || 2.*", version: "1.1.3"},
	{constraint: "2", version: "1.1.2"},
	{constraint: "2.3", version: "2.4.1"},
	{constraint: "~0.0.1", version: "0.1.0-alpha"},
	{constraint: "~0.0.1", version: "0.1.0"},
	{constraint: "~2.4", version: "2.5.0"},
	{constraint: "~2.4", version: "2.3.9"},
	{constraint: "~>3.2.1", version: "3.3.2"},
	{constraint: "~>3.2.1", version: "3.2.0"},
	{constraint: "~1", version: "0.2.3"},
	{constraint: "~>1", version: "2.2.3"},
	{constraint: "~1.0", version: "1.1.0"},
	{constraint: "<1", version: "1.0.0"},
	{constraint: ">=1.2", version: "1.1.1"},
	{constraint: "~v0.5.4-beta", version: "0.5.4-alpha"},
	{constraint: "=0.7.x", version: "0.8.2"},
	{constraint: ">=0.7.x", version: "0.6.2"},
	{constraint: "<0.7.x", version: "0.7.2"},
	{constraint: "<1.2.3", version: "1.2.3-beta"},
	{constraint: "=1.2.3", version: "1.2.3-beta"},
	{constraint: ">1.2", version: "1.2.8"},
	{constraint: "^0.0.1", version: "0.0.2-alpha"},
	{constraint: "^0.0.1", version: "0.0.2"},
	{constraint: "^1.2.3", version: "2.0.0-alpha"},
	{constraint: "^1.2.3", version: "1.2.2"},
	{constraint: "^1.2", version: "1.1.9"},
	{constraint: "^1.0.0", version: "2.0.0-rc1"},
	{constraint: "1 - 2", version: "2.0.0-pre"},
	{constraint: "1 - 2", version: "1.0.0-pre"},
	{constraint: "1.0 - 2", version: "1.0.0-pre"},
	{constraint: "1.1.x", version: "1.0.0-a"},
	{constraint: "1.1.x", version: "1.1.0-a"},
	{constraint: "1.1.x", version: "1.2.0-a"},
	{constraint: "1.x", version: "1.0.0-a"},
	{constraint: "1.x", version: "1.1.0-a"},
	{constraint: "1.x", version: "1.2.0-a"},
	{constraint: ">=1.0.0 <1.1.0", version: "1.1.0"},
	{constraint: ">=1.0.0 <1.1.0", version: "1.1.0-pre"},
	{constraint: ">=1.0.0 <1.1.0-pre", version: "1.1.0-pre"},
}

// withNPMPrefix returns cases with "npm:" before each range and want set.
func withNPMPrefix(cases []matchCase, want bool) []matchCase {
	out := make([]matchCase, len(cases))
	for i, tc := range cases {
		out[i] = matchCase{constraint: "npm:" + tc.constraint, version: tc.version, want: want}
	}
	return out
}

func TestNPMRangeIncludeFixtures(t *testing.T) {
	assertMatches(t, versions.SemVer{}, nil, withNPMPrefix(npmRangeInclude, true))
}

func TestNPMRangeExcludeFixtures(t *testing.T) {
	assertMatches(t, versions.SemVer{}, nil, withNPMPrefix(npmRangeExclude, false))
}

// TestNPMRangesFromREADME checks the desugarings node-semver's README
// documents for each range form, at their boundaries.
func TestNPMRangesFromREADME(t *testing.T) {
	assertMatches(t, versions.SemVer{}, nil, []matchCase{
		// Hyphen ranges: "1.2.3 - 2.3.4" := >=1.2.3 <=2.3.4.
		{constraint: "npm:1.2.3 - 2.3.4", version: "1.2.3", want: true},
		{constraint: "npm:1.2.3 - 2.3.4", version: "2.3.4", want: true},
		{constraint: "npm:1.2.3 - 2.3.4", version: "2.3.5", want: false},
		// "1.2 - 2.3.4" := >=1.2.0 <=2.3.4.
		{constraint: "npm:1.2 - 2.3.4", version: "1.2.0", want: true},
		{constraint: "npm:1.2 - 2.3.4", version: "1.1.9", want: false},
		// "1.2.3 - 2.3" := >=1.2.3 <2.4.0-0.
		{constraint: "npm:1.2.3 - 2.3", version: "2.3.9", want: true},
		{constraint: "npm:1.2.3 - 2.3", version: "2.4.0", want: false},
		// "1.2.3 - 2" := >=1.2.3 <3.0.0-0.
		{constraint: "npm:1.2.3 - 2", version: "2.9.9", want: true},
		{constraint: "npm:1.2.3 - 2", version: "3.0.0", want: false},
		// X-ranges: "1.x" := >=1.0.0 <2.0.0-0; "1.2.x" := >=1.2.0 <1.3.0-0.
		{constraint: "npm:1.x", version: "1.0.0", want: true},
		{constraint: "npm:1.X", version: "1.9.9", want: true},
		{constraint: "npm:1.*", version: "2.0.0", want: false},
		{constraint: "npm:1.2.X", version: "1.2.0", want: true},
		{constraint: "npm:1.2.X", version: "1.3.0", want: false},
		{constraint: "npm:1", version: "1.5.0", want: true},
		{constraint: "npm:1.2", version: "1.2.9", want: true},
		{constraint: "npm:1.2", version: "1.3.0", want: false},
		// Tilde: "~1.2.3" := >=1.2.3 <1.3.0-0; "~1.2" := >=1.2.0 <1.3.0-0;
		// "~1" := >=1.0.0 <2.0.0-0; "~0.2.3" := >=0.2.3 <0.3.0-0.
		{constraint: "npm:~1.2.3", version: "1.2.9", want: true},
		{constraint: "npm:~1.2.3", version: "1.3.0", want: false},
		{constraint: "npm:~1.2.3", version: "1.2.2", want: false},
		{constraint: "npm:~1.2", version: "1.2.0", want: true},
		{constraint: "npm:~1", version: "1.9.0", want: true},
		{constraint: "npm:~0.2.3", version: "0.2.9", want: true},
		{constraint: "npm:~0.2.3", version: "0.3.0", want: false},
		// "~1.2.3-beta.2" := >=1.2.3-beta.2 <1.3.0-0, with pre-releases
		// only on 1.2.3.
		{constraint: "npm:~1.2.3-beta.2", version: "1.2.3-beta.4", want: true},
		{constraint: "npm:~1.2.3-beta.2", version: "1.2.4-beta.2", want: false},
		{constraint: "npm:~1.2.3-beta.2", version: "1.2.3-beta.1", want: false},
		// Caret: "^1.2.3" := >=1.2.3 <2.0.0-0; "^0.2.3" := >=0.2.3 <0.3.0-0;
		// "^0.0.3" := >=0.0.3 <0.0.4-0.
		{constraint: "npm:^1.2.3", version: "1.9.9", want: true},
		{constraint: "npm:^1.2.3", version: "2.0.0", want: false},
		{constraint: "npm:^0.2.3", version: "0.2.9", want: true},
		{constraint: "npm:^0.2.3", version: "0.3.0", want: false},
		{constraint: "npm:^0.0.3", version: "0.0.3", want: true},
		{constraint: "npm:^0.0.3", version: "0.0.4", want: false},
		// "^1.2.3-beta.2" := >=1.2.3-beta.2 <2.0.0-0.
		{constraint: "npm:^1.2.3-beta.2", version: "1.2.3-beta.4", want: true},
		{constraint: "npm:^1.2.3-beta.2", version: "1.2.4-beta.2", want: false},
		// "^0.0.3-beta" := >=0.0.3-beta <0.0.4-0.
		{constraint: "npm:^0.0.3-beta", version: "0.0.3-pr.2", want: true},
		{constraint: "npm:^0.0.3-beta", version: "0.0.4", want: false},
		// "^1.2.x" := >=1.2.0 <2.0.0-0; "^0.0.x" := >=0.0.0 <0.1.0-0;
		// "^0.0" := >=0.0.0 <0.1.0-0; "^1.x" := >=1.0.0 <2.0.0-0;
		// "^0.x" := >=0.0.0 <1.0.0-0.
		{constraint: "npm:^1.2.x", version: "1.9.0", want: true},
		{constraint: "npm:^1.2.x", version: "1.1.0", want: false},
		{constraint: "npm:^0.0.x", version: "0.0.9", want: true},
		{constraint: "npm:^0.0.x", version: "0.1.0", want: false},
		{constraint: "npm:^0.0", version: "0.0.9", want: true},
		{constraint: "npm:^0.0", version: "0.1.0", want: false},
		{constraint: "npm:^1.x", version: "1.9.9", want: true},
		{constraint: "npm:^0.x", version: "0.9.9", want: true},
		{constraint: "npm:^0.x", version: "1.0.0", want: false},
		// Pre-release tags apply only to the tuple they name:
		// ">1.2.3-alpha.3" allows 1.2.3-alpha.7 but not 3.4.5-alpha.9.
		{constraint: "npm:>1.2.3-alpha.3", version: "1.2.3-alpha.7", want: true},
		{constraint: "npm:>1.2.3-alpha.3", version: "3.4.5-alpha.9", want: false},
		{constraint: "npm:>1.2.3-alpha.3", version: "3.4.5", want: true},
		// "=" and a bare version are exact; build metadata is ignored.
		{constraint: "npm:=1.2.3", version: "1.2.3", want: true},
		{constraint: "npm:1.2.3", version: "1.2.3+build.1", want: true},
		{constraint: "npm:v1.2.3", version: "1.2.3", want: true},
	})
}

// TestNPMParseErrors checks ranges node-semver refuses in default mode.
func TestNPMParseErrors(t *testing.T) {
	for _, s := range []string{
		"npm:foo",
		"npm:>=a.b.c",
		"npm:1.2.3.4",
		"npm:^01.2.3",
		"npm:>=1.2.3 || bar",
	} {
		t.Run(s, func(t *testing.T) {
			_, err := versions.ParseConstraint(s, versions.SemVer{}, nil)
			if !errors.Is(err, versions.ErrInvalidConstraint) {
				t.Errorf("error = %v, want ErrInvalidConstraint", err)
			}
		})
	}
}
