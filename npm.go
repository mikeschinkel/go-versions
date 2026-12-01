package versions

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

func init() {
	RegisterSyntax(npmSyntax{})
}

// npmSyntax is the "npm:" constraint syntax: node-semver ranges
// (https://github.com/npm/node-semver#ranges), under the SemVer scheme.
//
// It accepts what node-semver accepts in its default (not loose) mode:
//   - comparators "<", "<=", ">", ">=" and "=", or none, before a version;
//   - space-separated comparators meaning AND, and "||" meaning OR;
//   - partial versions and the wildcards "x", "X" and "*", which mean the
//     same: "1.2.x", "1.2.X", "1.2.*" and "1.2" are one range;
//   - tilde ranges "~1.2.3" (and "~>"), caret ranges "^1.2.3", and hyphen
//     ranges "1.2.3 - 2.3.4";
//   - an empty range, or "*", meaning any release.
//
// Each range desugars to comparators as node-semver's does, and a
// pre-release matches only when a comparator of the same "||" range names a
// pre-release of the same major.minor.patch. Build metadata is ignored.
type npmSyntax struct{}

// npmComparator is one desugared comparator: an operator and a version.
type npmComparator struct {
	op      string
	version Version
}

// npmMatcher matches a parsed npm range set.
type npmMatcher struct {
	ranges [][]npmComparator
}

// npmPartial is a partial version as an npm range writes it. A component
// that is missing or a wildcard has its x flag set.
type npmPartial struct {
	major, minor, patch    int
	xMajor, xMinor, xPatch bool
	pre                    string
}

// npmPartialRE matches a partial version, with an optional "v" or "=".
var npmPartialRE = regexp.MustCompile(`^[=v]*` +
	`(0|[1-9]\d*|[xX*])` +
	`(?:\.(0|[1-9]\d*|[xX*])` +
	`(?:\.(0|[1-9]\d*|[xX*])` +
	`(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?` +
	`(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?` +
	`)?)?$`,
)

// npmHyphenRE matches a hyphen range.
var npmHyphenRE = regexp.MustCompile(`^(\S+)\s+-\s+(\S+)$`)

// npmOperatorSpaceRE matches an operator followed by spaces, which
// node-semver removes before splitting a range into comparators.
var npmOperatorSpaceRE = regexp.MustCompile(`(~>?|\^|[<>]=?|=)\s+`)

// npmOperators lists the comparator prefixes, longest first.
var npmOperators = []string{"~>", "~", "^", ">=", "<=", ">", "<", "="}

// semverScheme is the SemVer scheme npm ranges compare under.
var semverScheme SemVer

// Prefix returns "npm".
func (npmSyntax) Prefix() string {
	return "npm"
}

// Scheme returns SemVer{}.
func (npmSyntax) Scheme() Scheme {
	return SemVer{}
}

// Parse parses body as an npm range set.
func (npmSyntax) Parse(body string, _ *ConstraintArgs) (m Matcher, err error) {
	var nm npmMatcher
	var text string
	var comparators []npmComparator

	for _, text = range strings.Split(body, "||") {
		comparators, err = parseNPMRange(strings.TrimSpace(text))
		if err != nil {
			goto end
		}
		nm.ranges = append(nm.ranges, comparators)
	}
	m = nm
end:
	return m, err
}

// parseNPMRange parses one "||"-separated range into comparators.
func parseNPMRange(s string) (comparators []npmComparator, err error) {
	var m []string
	var token string
	var more []npmComparator

	m = npmHyphenRE.FindStringSubmatch(s)
	if m != nil {
		comparators, err = parseNPMHyphen(m[1], m[2])
		goto end
	}
	s = npmOperatorSpaceRE.ReplaceAllString(s, "$1")
	for _, token = range strings.Fields(s) {
		more, err = parseNPMComparator(token)
		if err != nil {
			goto end
		}
		comparators = append(comparators, more...)
	}
end:
	if err != nil {
		err = WithErr(err, "range", s)
	}
	return comparators, err
}

// parseNPMComparator desugars one comparator token, such as "^1.2.3" or
// ">=1.2", into zero, one or two comparators.
func parseNPMComparator(token string) (comparators []npmComparator, err error) {
	var op string
	var p npmPartial

	op = npmOperator(token)
	p, err = parseNPMPartial(token[len(op):])
	if err != nil {
		goto end
	}
	switch op {
	case "~", "~>":
		comparators, err = npmTilde(p)
	case "^":
		comparators, err = npmCaret(p)
	default:
		comparators, err = npmXRange(op, p)
	}
end:
	return comparators, err
}

// npmOperator returns the comparator prefix token starts with, or "".
func npmOperator(token string) (op string) {
	var candidate string

	for _, candidate = range npmOperators {
		if !strings.HasPrefix(token, candidate) {
			continue
		}
		op = candidate
		goto end
	}
end:
	return op
}

// parseNPMPartial parses a partial version.
func parseNPMPartial(s string) (p npmPartial, err error) {
	m := npmPartialRE.FindStringSubmatch(s)
	if m == nil {
		err = NewErr(ErrInvalidConstraint, ErrInvalidVersion, "partial", s)
		goto end
	}
	p.major, p.xMajor, err = npmComponent(m[1])
	if err != nil {
		goto end
	}
	p.minor, p.xMinor, err = npmComponent(m[2])
	if err != nil {
		goto end
	}
	p.patch, p.xPatch, err = npmComponent(m[3])
	if err != nil {
		goto end
	}
	p.xMinor = p.xMinor || p.xMajor
	p.xPatch = p.xPatch || p.xMinor
	p.pre = m[4]
end:
	return p, err
}

// npmComponent reads one component: a number, or a wildcard or missing
// component, which sets x.
func npmComponent(s string) (n int, x bool, err error) {
	switch s {
	case "", "x", "X", "*":
		x = true
		goto end
	}
	n, err = parseInt32(s)
	if err != nil {
		err = NewErr(ErrInvalidConstraint, err)
	}
end:
	return n, x, err
}

// npmTilde desugars "~" p, as node-semver's replaceTilde does.
func npmTilde(p npmPartial) (comparators []npmComparator, err error) {
	switch {
	case p.xMajor:
	case p.xMinor:
		comparators, err = npmBetween(npmV(p.major, 0, 0, ""), npmV(p.major+1, 0, 0, "0"))
	case p.xPatch:
		comparators, err = npmBetween(npmV(p.major, p.minor, 0, ""), npmV(p.major, p.minor+1, 0, "0"))
	default:
		comparators, err = npmBetween(npmV(p.major, p.minor, p.patch, p.pre), npmV(p.major, p.minor+1, 0, "0"))
	}
	return comparators, err
}

// npmCaret desugars "^" p, as node-semver's replaceCaret does: it allows
// changes that do not modify the left-most non-zero component.
func npmCaret(p npmPartial) (comparators []npmComparator, err error) {
	switch {
	case p.xMajor:
	case p.xMinor:
		comparators, err = npmBetween(npmV(p.major, 0, 0, ""), npmV(p.major+1, 0, 0, "0"))
	case p.xPatch && p.major == 0:
		comparators, err = npmBetween(npmV(0, p.minor, 0, ""), npmV(0, p.minor+1, 0, "0"))
	case p.xPatch:
		comparators, err = npmBetween(npmV(p.major, p.minor, 0, ""), npmV(p.major+1, 0, 0, "0"))
	case p.major == 0 && p.minor == 0:
		comparators, err = npmBetween(npmV(0, 0, p.patch, p.pre), npmV(0, 0, p.patch+1, "0"))
	case p.major == 0:
		comparators, err = npmBetween(npmV(0, p.minor, p.patch, p.pre), npmV(0, p.minor+1, 0, "0"))
	default:
		comparators, err = npmBetween(npmV(p.major, p.minor, p.patch, p.pre), npmV(p.major+1, 0, 0, "0"))
	}
	return comparators, err
}

// npmXRange desugars op p, where p may be partial, as node-semver's
// replaceXRange does.
func npmXRange(op string, p npmPartial) (comparators []npmComparator, err error) {
	var c npmComparator

	switch {
	case p.xMajor && (op == ">" || op == "<"):
		// Nothing is above or below every version.
		c, err = npmComparatorOf("<", npmV(0, 0, 0, "0"))
		comparators = []npmComparator{c}
	case p.xMajor:
	case !p.xPatch:
		c, err = npmComparatorOf(op, npmV(p.major, p.minor, p.patch, p.pre))
		comparators = []npmComparator{c}
	case op != "" && op != "=":
		c, err = npmPartialBound(op, p)
		comparators = []npmComparator{c}
	case p.xMinor:
		comparators, err = npmBetween(npmV(p.major, 0, 0, ""), npmV(p.major+1, 0, 0, "0"))
	default:
		comparators, err = npmBetween(npmV(p.major, p.minor, 0, ""), npmV(p.major, p.minor+1, 0, "0"))
	}
	return comparators, err
}

// npmPartialBound desugars a "<", "<=", ">" or ">=" before a partial version
// into one comparator on a full version.
func npmPartialBound(op string, p npmPartial) (c npmComparator, err error) {
	var major, minor int
	var pre string

	major, minor = p.major, p.minor
	if p.xMinor {
		minor = 0
	}
	switch {
	case op == ">" && p.xMinor:
		op, major, minor = ">=", major+1, 0
	case op == ">":
		op, minor = ">=", minor+1
	case op == "<=" && p.xMinor:
		op, major = "<", major+1
	case op == "<=":
		op, minor = "<", minor+1
	}
	if op == "<" {
		pre = "0"
	}
	c, err = npmComparatorOf(op, npmV(major, minor, 0, pre))
	return c, err
}

// parseNPMHyphen desugars the hyphen range from " - " to, as node-semver's
// hyphenReplace does.
func parseNPMHyphen(from, to string) (comparators []npmComparator, err error) {
	var lo, hi npmPartial
	var c npmComparator

	lo, err = parseNPMPartial(from)
	if err != nil {
		goto end
	}
	hi, err = parseNPMPartial(to)
	if err != nil {
		goto end
	}
	if !lo.xMajor {
		c, err = npmComparatorOf(">=", npmV(lo.major, lo.minor, lo.patch, lo.pre))
		if err != nil {
			goto end
		}
		comparators = append(comparators, c)
	}
	switch {
	case hi.xMajor:
		goto end
	case hi.xMinor:
		c, err = npmComparatorOf("<", npmV(hi.major+1, 0, 0, "0"))
	case hi.xPatch:
		c, err = npmComparatorOf("<", npmV(hi.major, hi.minor+1, 0, "0"))
	default:
		c, err = npmComparatorOf("<=", npmV(hi.major, hi.minor, hi.patch, hi.pre))
	}
	if err != nil {
		goto end
	}
	comparators = append(comparators, c)
end:
	return comparators, err
}

// npmV returns the text "major.minor.patch", with "-pre" when pre is set.
// A missing component is 0.
func npmV(major, minor, patch int, pre string) (text string) {
	text = strconv.Itoa(major) + "." + strconv.Itoa(minor) + "." + strconv.Itoa(patch)
	if pre != "" {
		text += "-" + pre
	}
	return text
}

// npmBetween returns the comparators ">=lo" and "<hi".
func npmBetween(lo, hi string) (comparators []npmComparator, err error) {
	var c npmComparator

	c, err = npmComparatorOf(">=", lo)
	if err != nil {
		goto end
	}
	comparators = append(comparators, c)
	c, err = npmComparatorOf("<", hi)
	if err != nil {
		goto end
	}
	comparators = append(comparators, c)
end:
	return comparators, err
}

// npmComparatorOf parses text under SemVer and pairs it with op.
func npmComparatorOf(op string, text string) (c npmComparator, err error) {
	var dv dt.Version
	var v Version

	dv, err = dt.ParseVersion(text, nil)
	if err != nil {
		err = NewErr(ErrInvalidConstraint, err)
		goto end
	}
	v, err = Parse(dv, semverScheme)
	if err != nil {
		err = NewErr(ErrInvalidConstraint, err)
		goto end
	}
	c = npmComparator{op: op, version: v}
end:
	return c, err
}

// Match reports whether v satisfies any range.
func (m npmMatcher) Match(v Version) (ok bool) {
	var comparators []npmComparator

	for _, comparators = range m.ranges {
		if !npmRangeMatches(comparators, v) {
			continue
		}
		ok = true
		goto end
	}
end:
	return ok
}

// npmRangeMatches reports whether v satisfies every comparator and the
// pre-release rule.
func npmRangeMatches(comparators []npmComparator, v Version) (ok bool) {
	var c npmComparator

	for _, c = range comparators {
		if !compareOp(mustCompare(v, c.version), c.op) {
			goto end
		}
	}
	if !v.IsPreRelease() {
		ok = true
		goto end
	}
	for _, c = range comparators {
		if !c.version.IsPreRelease() {
			continue
		}
		if c.version.detail.Release() != v.detail.Release() {
			continue
		}
		ok = true
		goto end
	}
end:
	return ok
}
