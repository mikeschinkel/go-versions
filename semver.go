package versions

import (
	"cmp"
	"regexp"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

func init() {
	RegisterScheme(SemVer{})
	RegisterSyntax(NewDefaultSyntax("semver", SemVer{}))
}

// SemVer is Semantic Versioning 2.0.0 (https://semver.org).
//
// SemVer accepts exactly three release numbers without leading zeros, an
// optional pre-release after "-" and optional build metadata after "+", as
// the specification's grammar defines them: "1.2.3", "1.0.0-alpha.1",
// "1.0.0+20130313144700". A leading "v" is accepted, as Go modules write it.
//
// SemVer orders versions by section 11 of the specification:
//   - Major, minor and patch compare numerically.
//   - A pre-release sorts before its release: 1.0.0-alpha < 1.0.0.
//   - Pre-release identifiers compare left to right: numeric identifiers
//     numerically, by length first, so there is no overflow; others in ASCII
//     order; a numeric identifier before an alphanumeric one; and a shorter
//     list before a longer one it begins. So
//     1.0.0-alpha < 1.0.0-alpha.1 < 1.0.0-alpha.beta < 1.0.0-beta <
//     1.0.0-beta.2 < 1.0.0-beta.11 < 1.0.0-rc.1 < 1.0.0.
//   - Build metadata does not affect the order: 1.0.0+a and 1.0.0+b compare
//     0.
//
// In constraints, a version with a pre-release is a pre-release, and the
// build metadata, with its "+", is the qualifier. The default grammar needs
// three release numbers in an operand and accepts "*" as the only wildcard.
type SemVer struct{}

// SemVerDetail is SemVer's reading of one version.
type SemVerDetail struct {
	// PreRelease holds the dot-separated pre-release identifiers, or nil.
	PreRelease []string `json:"prerelease,omitempty"`

	// Build holds the dot-separated build-metadata identifiers, or nil.
	Build []string `json:"build,omitempty"`

	numbers [3]string
	build   string
}

var _ Scheme = SemVer{}

// semverRE is the regular expression semver.org suggests, with an optional
// leading "v".
var semverRE = regexp.MustCompile(
	`^v?(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)` +
		`(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?` +
		`(\+[0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*)?$`,
)

// Name returns "semver".
func (SemVer) Name() string {
	return "semver"
}

// ConstraintRules returns three components and "*".
func (SemVer) ConstraintRules() ConstraintRules {
	return ConstraintRules{MinComponents: 3, Wildcards: []string{"*"}}
}

// Parse reads v under SemVer's rules; see SemVer.
func (SemVer) Parse(v dt.Version) (detail SchemeDetail, err error) {
	var m []string
	var d SemVerDetail

	m = semverRE.FindStringSubmatch(string(v))
	if m == nil {
		err = NewErr(ErrInvalidVersion, semverFault(v))
		goto end
	}
	d.numbers = [3]string{m[1], m[2], m[3]}
	if m[4] != "" {
		d.PreRelease = strings.Split(m[4], ".")
	}
	if m[5] != "" {
		d.build = m[5]
		d.Build = strings.Split(m[5][1:], ".")
	}
	detail = &d
end:
	return detail, err
}

// semverFault returns the sentinel that best names why v is not SemVer.
func semverFault(v dt.Version) (fault error) {
	var release string

	fault = ErrUnexpectedSuffix
	if v.Epoch() != 0 {
		fault = ErrEpochNotAllowed
		goto end
	}
	if len(v.Numbers()) != 3 {
		fault = ErrWrongComponentCount
		goto end
	}
	release = strings.TrimPrefix(string(v), "v")
	release = release[:len(release)-len(v.Suffix())]
	if hasLeadingZero(release) {
		fault = ErrLeadingZero
	}
end:
	return fault
}

// hasLeadingZero reports whether any dot-separated number in release has a
// leading zero.
func hasLeadingZero(release string) (has bool) {
	var part string

	for _, part = range strings.Split(release, ".") {
		if len(part) > 1 && part[0] == '0' {
			has = true
			goto end
		}
	}
end:
	return has
}

// Compare orders a and b under SemVer's rules; see SemVer.
func (SemVer) Compare(a, b SchemeDetail) (c int) {
	var x, y *SemVerDetail
	var ok bool
	var i int

	x, ok = a.(*SemVerDetail)
	if !ok {
		goto end
	}
	y, ok = b.(*SemVerDetail)
	if !ok {
		goto end
	}
	for i = range x.numbers {
		c = compareDigits(x.numbers[i], y.numbers[i])
		if c != 0 {
			goto end
		}
	}
	c = comparePreRelease(x.PreRelease, y.PreRelease)
end:
	return c
}

// comparePreRelease orders two lists of pre-release identifiers by SemVer's
// section 11: no list after any list, then identifier by identifier.
func comparePreRelease(a, b []string) (c int) {
	var i int

	switch {
	case len(a) == 0 && len(b) == 0:
		goto end
	case len(a) == 0:
		c = 1
		goto end
	case len(b) == 0:
		c = -1
		goto end
	}
	for i = 0; i < min(len(a), len(b)); i++ {
		c = compareIdentifier(a[i], b[i])
		if c != 0 {
			goto end
		}
	}
	c = cmp.Compare(len(a), len(b))
end:
	return c
}

// compareIdentifier orders two pre-release identifiers: numeric ones by
// value, before alphanumeric ones, which compare in ASCII order.
func compareIdentifier(a, b string) (c int) {
	var an, bn bool

	an = isAllDigits(a)
	bn = isAllDigits(b)
	switch {
	case an && bn:
		c = compareDigits(a, b)
	case an:
		c = -1
	case bn:
		c = 1
	default:
		c = strings.Compare(a, b)
	}
	return c
}

// compareDigits compares two runs of digits without leading zeros
// numerically, by length first, so numbers of any size compare correctly.
func compareDigits(a, b string) (c int) {
	c = cmp.Compare(len(a), len(b))
	if c != 0 {
		goto end
	}
	c = strings.Compare(a, b)
end:
	return c
}

// isAllDigits reports whether s is one or more ASCII digits.
func isAllDigits(s string) (is bool) {
	is = s != "" && strings.Trim(s, "0123456789") == ""
	return is
}

// Release returns "major.minor.patch".
func (d *SemVerDetail) Release() string {
	return strings.Join(d.numbers[:], ".")
}

// IsPreRelease reports whether d has a pre-release.
func (d *SemVerDetail) IsPreRelease() bool {
	return len(d.PreRelease) > 0
}

// Qualifier returns the build metadata with its "+", as written.
func (d *SemVerDetail) Qualifier() string {
	return d.build
}
