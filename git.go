package versions

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

func init() {
	RegisterScheme(Git{})
	RegisterSyntax(NewDefaultSyntax("git", Git{}))
}

// Git is the version scheme of git itself, as `git --version` reports it
// once the leading "git version " is removed. git builds the string from
// `git describe`, replacing each "-" with "." and dropping the leading "v".
//
// Git accepts:
//   - a release: "2.46.0", or with a fourth number, "1.8.5.6";
//   - a release candidate: "2.46.0.rc0" or "2.46.0-rc0";
//   - a dev build, a commit after a tag: "2.46.0.12.gabc1234", and also
//     after a release candidate, "2.46.0.rc0.12.gabc1234";
//   - ".dirty" after any of the above, for a build from a modified tree;
//   - a vendor build: Git for Windows' "2.45.1.windows.1" and Apple's
//     "2.50.1 (Apple Git-155)", after any of the above.
//
// A leading "v" is accepted. An epoch is not.
//
// Git orders versions so:
//
//	2.46.0.rc0 < 2.46.0.rc1 < 2.46.0 < 2.46.0.12.gabc1234 < 2.46.1
//
// by these rules:
//   - Release numbers compare numerically, a missing trailing number as 0,
//     so 1.8.5 < 1.8.5.6 and 2.46 equals 2.46.0.
//   - A release candidate sorts before its release, and candidates compare
//     by number, so rc9 < rc10.
//   - A dev build sorts after the version it was built from, by its commit
//     count; its hash and ".dirty" do not affect the order.
//   - A vendor build is a build of its release and compares equal to it:
//     2.50.1 and 2.50.1 (Apple Git-155) compare 0.
//
// In constraints, release candidates and dev builds are pre-releases, and the
// vendor mark is the qualifier. The default grammar needs three release
// numbers in an operand and accepts "*" as the only wildcard.
type Git struct{}

// GitDetail is Git's reading of one version.
type GitDetail struct {
	// Numbers holds the release numbers: [2 46 0] for "2.46.0.rc0".
	Numbers []int `json:"numbers"`

	// RC holds the release-candidate number, or nil for a version that is
	// not a release candidate.
	RC *int `json:"rc,omitempty"`

	// DevCount holds a dev build's count of commits after its tag, or 0 for
	// a version that is not a dev build.
	DevCount int `json:"dev_count,omitempty"`

	// DevHash holds a dev build's abbreviated commit hash, without its "g".
	DevHash string `json:"dev_hash,omitempty"`

	// Dirty reports whether the version has ".dirty", from a build of a
	// modified tree. It does not affect the order.
	Dirty bool `json:"dirty,omitempty"`

	// Vendor holds the vendor mark exactly as written, such as ".windows.1"
	// or " (Apple Git-155)", or "" for none.
	Vendor string `json:"vendor,omitempty"`
}

var _ Scheme = Git{}

// gitSuffixRE matches what follows a git version's release numbers: an
// optional release candidate, dev build, ".dirty" and vendor mark, in that
// order.
var gitSuffixRE = regexp.MustCompile(
	`^(?:[.-]rc(\d+))?` +
		`(?:\.(\d+)\.g([0-9a-f]+))?` +
		`(\.dirty)?` +
		`(\.windows\.\d+| \(Apple Git-\d+\))?$`,
)

// gitDevRE matches a dev build whose commit count dt.Version read as a
// release number: ".g<hash>" right after the numbers.
var gitDevRE = regexp.MustCompile(`^\.g([0-9a-f]+)`)

// Name returns "git".
func (Git) Name() string {
	return "git"
}

// ConstraintRules returns three components and "*".
func (Git) ConstraintRules() ConstraintRules {
	return ConstraintRules{MinComponents: 3, Wildcards: []string{"*"}}
}

// Parse reads v under Git's rules; see Git.
func (Git) Parse(v dt.Version) (detail SchemeDetail, err error) {
	var d GitDetail
	var numbers []int
	var suffix string

	if v.Epoch() != 0 || strings.ContainsAny(strings.TrimSuffix(string(v), v.Suffix()), ":!") {
		err = NewErr(ErrInvalidVersion, ErrEpochNotAllowed)
		goto end
	}
	numbers = v.Numbers()
	suffix = v.Suffix()
	if gitDevRE.MatchString(suffix) && len(numbers) > 1 {
		// "2.46.0.12.gabc1234": the 12 is the dev count, not a release
		// number, so move it back into the suffix.
		suffix = "." + strconv.Itoa(numbers[len(numbers)-1]) + suffix
		numbers = numbers[:len(numbers)-1]
	}
	d.Numbers = slices.Clone(numbers)
	err = d.parseSuffix(suffix)
	if err != nil {
		goto end
	}
	detail = &d
end:
	return detail, err
}

// parseSuffix fills d's release-candidate, dev-build and vendor parts from
// suffix, the text after the release numbers.
func (d *GitDetail) parseSuffix(suffix string) (err error) {
	var m []string
	var n int

	m = gitSuffixRE.FindStringSubmatch(suffix)
	if m == nil {
		err = NewErr(ErrInvalidVersion, ErrUnexpectedSuffix, "suffix", suffix)
		goto end
	}
	if m[1] != "" {
		n, err = parseInt32(m[1])
		if err != nil {
			goto end
		}
		d.RC = &n
	}
	if m[2] != "" {
		d.DevCount, err = parseInt32(m[2])
		if err != nil {
			goto end
		}
		d.DevHash = m[3]
	}
	d.Dirty = m[4] != ""
	d.Vendor = m[5]
end:
	return err
}

// Compare orders a and b under Git's rules; see Git.
func (Git) Compare(a, b SchemeDetail) (c int) {
	var x, y *GitDetail
	var ok bool

	x, ok = a.(*GitDetail)
	if !ok {
		goto end
	}
	y, ok = b.(*GitDetail)
	if !ok {
		goto end
	}
	c = comparePadded(x.Numbers, y.Numbers)
	if c != 0 {
		goto end
	}
	c = compareRC(x.RC, y.RC)
	if c != 0 {
		goto end
	}
	c = cmp.Compare(x.DevCount, y.DevCount)
end:
	return c
}

// compareRC orders release candidates: any candidate before none, and two
// candidates by number.
func compareRC(a, b *int) (c int) {
	switch {
	case a == nil && b == nil:
		c = 0
	case a == nil:
		c = 1
	case b == nil:
		c = -1
	default:
		c = cmp.Compare(*a, *b)
	}
	return c
}

// Release returns the release numbers without trailing zeros, joined by dots.
func (d *GitDetail) Release() string {
	return joinRelease(d.Numbers)
}

// IsPreRelease reports whether d is a release candidate or a dev build.
func (d *GitDetail) IsPreRelease() bool {
	return d.RC != nil || d.DevHash != ""
}

// Qualifier returns the vendor mark as written.
func (d *GitDetail) Qualifier() string {
	return d.Vendor
}

// comparePadded compares two lists of release numbers, treating a missing
// trailing number as 0.
func comparePadded(a, b []int) (c int) {
	var i, x, y int

	for i = 0; i < max(len(a), len(b)); i++ {
		x, y = 0, 0
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		c = cmp.Compare(x, y)
		if c != 0 {
			goto end
		}
	}
end:
	return c
}

// joinRelease joins numbers with dots after removing trailing zeros, keeping
// at least one number, so [2 46 0] and [2 46] both give "2.46".
func joinRelease(numbers []int) string {
	var n int
	var parts []string

	n = len(numbers)
	for n > 1 && numbers[n-1] == 0 {
		n--
	}
	for _, num := range numbers[:n] {
		parts = append(parts, strconv.Itoa(num))
	}
	return strings.Join(parts, ".")
}

// parseInt32 parses digits as a number no larger than math.MaxInt32, the
// bound dt.Version puts on release numbers, so every platform accepts the
// same text.
func parseInt32(digits string) (n int, err error) {
	var n64 int64

	n64, err = strconv.ParseInt(digits, 10, 32)
	if err != nil {
		err = NewErr(ErrInvalidVersion, dt.ErrNumberTooLarge, "number", digits, err)
		goto end
	}
	n = int(n64)
end:
	return n, err
}
