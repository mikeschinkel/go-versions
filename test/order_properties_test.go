package test

import (
	"errors"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-versions"
)

// orderVectors is one scheme's full vector set: every version text the
// scheme's ordering tests use, so the properties below check Compare over
// all of them at once.
type orderVectors struct {
	scheme versions.Scheme
	texts  []string
}

func allOrderVectors() []orderVectors {
	return []orderVectors{
		{
			scheme: versions.SemVer{},
			texts: slices.Concat(semverPrecedence, semverReleases, semverIdentifierOrder, []string{
				"1.0.0+a",
				"1.0.0+b",
				"1.0.0+20130313144700",
				"1.0.0-alpha+001",
				"1.0.0-beta+exp.sha.5114f85",
				"v1.2.3",
				"1.2.3",
			}),
		},
		{
			scheme: versions.PEP440{},
			texts: slices.Concat(pep440Versions, []string{
				"1.0.0",
				"1.0alpha1",
				"1.0-1",
				"01.2",
				"1.0RC1",
				"1.0+AbC",
				"1.0+abc",
				"1.0+1.01",
				"1.0+1.1",
				"v1.0",
				"0100!0.0",
			}),
		},
		{
			scheme: versions.Git{},
			texts:  slices.Concat(gitOrder, gitVendorBuilds),
		},
	}
}

func parseAll(t *testing.T, scheme versions.Scheme, texts []string) []versions.Version {
	t.Helper()
	vs := make([]versions.Version, len(texts))
	for i, s := range texts {
		vs[i] = mustParse(t, s, scheme)
	}
	return vs
}

func versionTexts(vs []versions.Version) []string {
	texts := make([]string, len(vs))
	for i, v := range vs {
		texts[i] = v.String()
	}
	return texts
}

// TestCompareAntisymmetric checks sign(Compare(a,b)) == -sign(Compare(b,a))
// for every pair, and that Compare returns only -1, 0 or +1.
func TestCompareAntisymmetric(t *testing.T) {
	for _, ov := range allOrderVectors() {
		t.Run(ov.scheme.Name(), func(t *testing.T) {
			vs := parseAll(t, ov.scheme, ov.texts)
			for _, a := range vs {
				for _, b := range vs {
					ab := mustCompare(t, a, b)
					ba := mustCompare(t, b, a)
					if ab != -1 && ab != 0 && ab != 1 {
						t.Errorf("Compare(%q, %q) = %d, want -1, 0 or +1", a, b, ab)
					}
					if sign(ab) != -sign(ba) {
						t.Errorf("Compare(%q, %q) = %d but Compare(%q, %q) = %d", a, b, ab, b, a, ba)
					}
				}
			}
		})
	}
}

// TestCompareTransitive checks, for every triple, that a <= b and b <= c
// give a <= c, that a < b and b <= c give a < c, and that a == b and b == c
// give a == c.
func TestCompareTransitive(t *testing.T) {
	for _, ov := range allOrderVectors() {
		t.Run(ov.scheme.Name(), func(t *testing.T) {
			vs := parseAll(t, ov.scheme, ov.texts)
			m := make([][]int, len(vs))
			for i := range vs {
				m[i] = make([]int, len(vs))
				for j := range vs {
					m[i][j] = mustCompare(t, vs[i], vs[j])
				}
			}
			failures := 0
			for i := range vs {
				for j := range vs {
					for k := range vs {
						ij, jk, ik := m[i][j], m[j][k], m[i][k]
						broken := (ij <= 0 && jk <= 0 && ik > 0) ||
							(ij < 0 && jk <= 0 && ik >= 0) ||
							(ij == 0 && jk == 0 && ik != 0)
						if !broken {
							continue
						}
						failures++
						if failures <= 10 {
							t.Errorf("not transitive: Compare(%q,%q)=%d, Compare(%q,%q)=%d, Compare(%q,%q)=%d",
								vs[i], vs[j], ij, vs[j], vs[k], jk, vs[i], vs[k], ik)
						}
					}
				}
			}
			if failures > 10 {
				t.Errorf("%d transitivity failures in all", failures)
			}
		})
	}
}

// TestSortDeterministic checks that Sort gives one output for every
// shuffle of the same input, that the output is ascending by Compare, and
// that versions comparing 0 are ordered by their text.
func TestSortDeterministic(t *testing.T) {
	seeds := []uint64{1, 2, 3, 42, 2707}
	for _, ov := range allOrderVectors() {
		t.Run(ov.scheme.Name(), func(t *testing.T) {
			var first []string
			for _, seed := range seeds {
				vs := parseAll(t, ov.scheme, ov.texts)
				r := rand.New(rand.NewPCG(seed, seed))
				r.Shuffle(len(vs), func(i, j int) { vs[i], vs[j] = vs[j], vs[i] })
				if err := versions.Sort(vs); err != nil {
					t.Fatalf("Sort: %v", err)
				}
				got := versionTexts(vs)
				for i := 1; i < len(vs); i++ {
					c := mustCompare(t, vs[i-1], vs[i])
					if c > 0 {
						t.Errorf("seed %d: %q sorted before %q but compares %d", seed, vs[i-1], vs[i], c)
					}
					if c == 0 && strings.Compare(vs[i-1].String(), vs[i].String()) > 0 {
						t.Errorf("seed %d: ties %q and %q not in text order", seed, vs[i-1], vs[i])
					}
				}
				if first == nil {
					first = got
					continue
				}
				if !slices.Equal(first, got) {
					t.Errorf("seed %d: Sort output differs from seed %d's:\n got %q\nwant %q", seed, seeds[0], got, first)
				}
			}
			want := slices.Clone(ov.texts)
			slices.Sort(want)
			gotSorted := slices.Clone(first)
			slices.Sort(gotSorted)
			if !slices.Equal(want, gotSorted) {
				t.Errorf("Sort output is not a permutation of its input")
			}
		})
	}
}

// TestSortMatchesDeclaredOrder checks Sort against the ascending lists that
// have no ties.
func TestSortMatchesDeclaredOrder(t *testing.T) {
	tests := []orderVectors{
		{scheme: versions.SemVer{}, texts: semverPrecedence},
		{scheme: versions.SemVer{}, texts: semverIdentifierOrder},
		// Spec: pypa/packaging test_version.py VERSIONS order.
		{scheme: versions.PEP440{}, texts: pep440Versions},
		{scheme: versions.Git{}, texts: gitOrder},
	}
	for _, tc := range tests {
		t.Run(tc.scheme.Name(), func(t *testing.T) {
			vs := parseAll(t, tc.scheme, tc.texts)
			slices.Reverse(vs)
			if err := versions.Sort(vs); err != nil {
				t.Fatalf("Sort: %v", err)
			}
			if got := versionTexts(vs); !slices.Equal(got, tc.texts) {
				t.Errorf("Sort =\n%q\nwant\n%q", got, tc.texts)
			}
		})
	}
}

// TestMaxIsLastSorted checks that Max returns the element Sort places
// last, ties included.
func TestMaxIsLastSorted(t *testing.T) {
	for _, ov := range allOrderVectors() {
		t.Run(ov.scheme.Name(), func(t *testing.T) {
			vs := parseAll(t, ov.scheme, ov.texts)
			m, err := versions.Max(vs)
			if err != nil {
				t.Fatalf("Max: %v", err)
			}
			if err := versions.Sort(vs); err != nil {
				t.Fatalf("Sort: %v", err)
			}
			if last := vs[len(vs)-1]; !m.Equal(last) {
				t.Errorf("Max = %q, want %q", m, last)
			}
		})
	}
}

// TestMaxTiesByText checks that among vendor builds of one release, which
// compare 0, Max returns the one whose text sorts last.
func TestMaxTiesByText(t *testing.T) {
	vs := parseAll(t, versions.Git{}, []string{
		"2.50.1.windows.1",
		"2.50.1",
		"2.50.1 (Apple Git-155)",
	})
	m, err := versions.Max(vs)
	if err != nil {
		t.Fatalf("Max: %v", err)
	}
	if m.String() != "2.50.1.windows.1" {
		t.Errorf("Max = %q, want %q", m, "2.50.1.windows.1")
	}
}

// TestSortAndMaxErrors checks that Sort and Max refuse zero Versions and
// mixed schemes, that Sort then leaves its input unchanged, and that Max
// refuses no versions.
func TestSortAndMaxErrors(t *testing.T) {
	git := mustParse(t, "2.46.0", versions.Git{})
	git2 := mustParse(t, "2.45.0", versions.Git{})
	semver := mustParse(t, "1.0.0", versions.SemVer{})
	pep := mustParse(t, "1.0", versions.PEP440{})

	tests := []struct {
		name    string
		vs      []versions.Version
		sortErr error
		maxErr  error
	}{
		{
			name:    "MixedGitAndSemVer",
			vs:      []versions.Version{git, semver, git2},
			sortErr: versions.ErrSchemeMismatch,
			maxErr:  versions.ErrSchemeMismatch,
		},
		{
			name:    "MixedSemVerAndPEP440",
			vs:      []versions.Version{semver, pep},
			sortErr: versions.ErrSchemeMismatch,
			maxErr:  versions.ErrSchemeMismatch,
		},
		{
			name:    "ZeroVersionInside",
			vs:      []versions.Version{git, {}, git2},
			sortErr: versions.ErrZeroVersion,
			maxErr:  versions.ErrZeroVersion,
		},
		{
			name:    "ZeroVersionFirst",
			vs:      []versions.Version{{}, git, git2},
			sortErr: versions.ErrZeroVersion,
			maxErr:  versions.ErrZeroVersion,
		},
		{
			name:    "OnlyZeroVersion",
			vs:      []versions.Version{{}},
			sortErr: versions.ErrZeroVersion,
			maxErr:  versions.ErrZeroVersion,
		},
		{
			name:   "Empty",
			vs:     []versions.Version{},
			maxErr: versions.ErrNoVersions,
		},
		{
			name:   "Nil",
			vs:     nil,
			maxErr: versions.ErrNoVersions,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			before := versionTexts(tc.vs)
			vs := slices.Clone(tc.vs)
			err := versions.Sort(vs)
			switch {
			case tc.sortErr == nil && err != nil:
				t.Errorf("Sort: %v, want no error", err)
			case tc.sortErr != nil && !errors.Is(err, tc.sortErr):
				t.Errorf("Sort error = %v, want %v", err, tc.sortErr)
			}
			if got := versionTexts(vs); !slices.Equal(got, before) {
				t.Errorf("Sort changed its input to %q, want %q", got, before)
			}
			_, err = versions.Max(tc.vs)
			if !errors.Is(err, tc.maxErr) {
				t.Errorf("Max error = %v, want %v", err, tc.maxErr)
			}
		})
	}
}

// TestCompareErrors checks Compare's refusals: a zero Version on either
// side, and versions of two schemes.
func TestCompareErrors(t *testing.T) {
	git := mustParse(t, "2.46.0", versions.Git{})
	semver := mustParse(t, "2.46.0", versions.SemVer{})
	pep := mustParse(t, "2.46.0", versions.PEP440{})

	tests := []struct {
		name string
		a, b versions.Version
		want error
	}{
		{name: "GitVsSemVer", a: git, b: semver, want: versions.ErrSchemeMismatch},
		{name: "SemVerVsPEP440", a: semver, b: pep, want: versions.ErrSchemeMismatch},
		{name: "PEP440VsGit", a: pep, b: git, want: versions.ErrSchemeMismatch},
		{name: "ZeroLeft", a: versions.Version{}, b: git, want: versions.ErrZeroVersion},
		{name: "ZeroRight", a: git, b: versions.Version{}, want: versions.ErrZeroVersion},
		{name: "BothZero", a: versions.Version{}, b: versions.Version{}, want: versions.ErrZeroVersion},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.a.Compare(tc.b)
			if !errors.Is(err, tc.want) {
				t.Errorf("Compare error = %v, want %v", err, tc.want)
			}
		})
	}
	if git.Equal(semver) {
		t.Errorf("Equal(git 2.46.0, semver 2.46.0) = true, want false: the schemes differ")
	}
	if !(versions.Version{}).Equal(versions.Version{}) {
		t.Errorf("Equal(zero, zero) = false, want true")
	}
}
