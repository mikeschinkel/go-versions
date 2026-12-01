package versions

import (
	"slices"
	"strconv"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

func init() {
	RegisterSyntax(pep440Syntax{})
}

// pep440Syntax is the "pep440:" constraint syntax: PEP 440 version
// specifiers, under the PEP440 scheme.
//
// A body is one or more comma-separated clauses, each an operator and a
// version: "~=1.4.2", "==1.4.*", "!=1.4.3", "<", "<=", ">", ">=", and
// "===text" for arbitrary equality. Every clause needs an operator, so
// "pep440:2.0" is an error and "pep440:==2.0" is the exact form. It matches
// as pypa's packaging library does:
//   - "==" and "!=" compare the public version, ignoring a candidate's local
//     label, unless the specifier has a local label itself; with a trailing
//     ".*" they match by prefix.
//   - "~=V" means ">=V" and "==" V without its last release number, ".*".
//   - "<=" and ">=" compare the candidate's public version.
//   - "<V" excludes pre-releases of V's release unless V is a pre-release;
//     ">V" excludes post-releases of V's release unless V is a
//     post-release, and local versions of V's release.
//   - Pre-releases and dev releases are excluded unless some clause other
//     than "!=" names one.
//
// Only "==", "!=" and "===" take a local label.
type pep440Syntax struct{}

// pep440Spec is one clause of a PEP 440 specifier.
type pep440Spec struct {
	op       string
	wildcard bool
	text     string
	version  *PEP440Detail
}

// pep440Matcher matches a parsed PEP 440 specifier.
type pep440Matcher struct {
	specs           []pep440Spec
	allowPreRelease bool
}

// pep440Scheme is the PEP440 scheme the syntax compares under.
var pep440Scheme PEP440

// pep440Operators lists the operators longest first, so "===" is found
// before "==".
var pep440Operators = []string{"===", "~=", "==", "!=", "<=", ">=", "<", ">"}

// Prefix returns "pep440".
func (pep440Syntax) Prefix() string {
	return "pep440"
}

// Scheme returns PEP440{}.
func (pep440Syntax) Scheme() Scheme {
	return PEP440{}
}

// Parse parses body as PEP 440 version specifiers.
func (pep440Syntax) Parse(body string, _ *ConstraintArgs) (m Matcher, err error) {
	var pm pep440Matcher
	var text string
	var spec pep440Spec

	for _, text = range strings.Split(body, ",") {
		spec, err = parsePEP440Spec(strings.TrimSpace(text))
		if err != nil {
			goto end
		}
		pm.specs = append(pm.specs, spec)
		pm.allowPreRelease = pm.allowPreRelease || spec.namesPreRelease()
	}
	m = pm
end:
	return m, err
}

// parsePEP440Spec parses one specifier clause.
func parsePEP440Spec(s string) (spec pep440Spec, err error) {
	if s == "" {
		err = NewErr(ErrInvalidConstraint, ErrEmptyClause)
		goto end
	}
	spec.op = pep440Operator(s)
	if spec.op == "" {
		err = NewErr(ErrInvalidConstraint, ErrUnsupportedOperator, "operator", leadingOperator(s))
		goto end
	}
	spec.text = strings.TrimSpace(s[len(spec.op):])
	err = spec.parseVersion()
end:
	if err != nil {
		err = WithErr(err, "clause", s)
	}
	return spec, err
}

// pep440Operator returns the PEP 440 operator s starts with, or "".
func pep440Operator(s string) (op string) {
	var candidate string

	for _, candidate = range pep440Operators {
		if !strings.HasPrefix(s, candidate) {
			continue
		}
		op = candidate
		goto end
	}
end:
	return op
}

// parseVersion reads spec.text as the clause's version, checking what its
// operator allows.
func (spec *pep440Spec) parseVersion() (err error) {
	var text string
	var v Version
	var dv dt.Version

	text = spec.text
	if spec.op == "===" {
		if text == "" || strings.ContainsAny(text, " \t") {
			err = NewErr(ErrInvalidConstraint, ErrEmptyClause)
		}
		goto end
	}
	if strings.HasSuffix(text, ".*") {
		spec.wildcard = true
		text = strings.TrimSuffix(text, ".*")
	}
	dv, err = dt.ParseVersion(text, nil)
	if err != nil {
		err = NewErr(ErrInvalidConstraint, err)
		goto end
	}
	v, err = Parse(dv, PEP440{})
	if err != nil {
		err = NewErr(ErrInvalidConstraint, err)
		goto end
	}
	spec.version = v.detail.(*PEP440Detail)
	err = spec.check()
end:
	return err
}

// check reports a version the clause's operator does not allow.
func (spec *pep440Spec) check() (err error) {
	v := spec.version
	switch {
	case spec.wildcard && spec.op != "==" && spec.op != "!=":
		err = NewErr(ErrInvalidConstraint, ErrWildcardNotAllowed, "operator", spec.op)
	case spec.wildcard && (v.Dev != nil || v.local != ""):
		err = NewErr(ErrInvalidConstraint, ErrWildcardNotAllowed, "operator", spec.op)
	case v.local != "" && spec.op != "==" && spec.op != "!=":
		err = NewErr(ErrInvalidConstraint, ErrLocalNotAllowed, "operator", spec.op)
	case spec.op == "~=" && len(v.Numbers) < 2:
		err = NewErr(ErrInvalidConstraint, ErrWrongComponentCount, "operator", spec.op, "minimum", 2)
	}
	return err
}

// namesPreRelease reports whether the clause names a pre-release in a way
// that lets pre-releases match, as packaging's Specifier.prereleases does:
// any operator but "!=" with a pre-release or dev-release version.
func (spec pep440Spec) namesPreRelease() (names bool) {
	var dv dt.Version
	var v Version
	var err error

	switch {
	case spec.op == "!=":
		goto end
	case spec.version != nil:
		names = spec.version.IsPreRelease()
		goto end
	}
	// "===" text: a pre-release only when it reads as a PEP 440 version.
	dv, err = dt.ParseVersion(spec.text, nil)
	if err != nil {
		goto end
	}
	v, err = Parse(dv, PEP440{})
	if err != nil {
		goto end
	}
	names = v.IsPreRelease()
end:
	return names
}

// Match reports whether v satisfies every clause, and is not a pre-release
// unless a clause allows pre-releases.
func (m pep440Matcher) Match(v Version) (ok bool) {
	var spec pep440Spec
	var d *PEP440Detail

	d, ok = v.detail.(*PEP440Detail)
	if !ok {
		goto end
	}
	ok = false
	if d.IsPreRelease() && !m.allowPreRelease {
		goto end
	}
	for _, spec = range m.specs {
		if !spec.match(v, d) {
			goto end
		}
	}
	ok = true
end:
	return ok
}

// match reports whether v, whose detail is d, satisfies the clause.
func (spec pep440Spec) match(v Version, d *PEP440Detail) (ok bool) {
	switch spec.op {
	case "===":
		ok = strings.EqualFold(v.String(), spec.text)
	case "==":
		ok = spec.equal(d)
	case "!=":
		ok = !spec.equal(d)
	case "~=":
		ok = pep440Scheme.Compare(d, spec.version) >= 0 &&
			hasPEP440Prefix(d, spec.version, len(spec.version.Numbers)-1, false)
	case "<=":
		ok = comparePublic(d, spec.version) <= 0
	case ">=":
		ok = comparePublic(d, spec.version) >= 0
	case "<":
		ok = spec.less(d)
	case ">":
		ok = spec.greater(d)
	}
	return ok
}

// equal reports whether d matches "==" with the clause's version.
func (spec pep440Spec) equal(d *PEP440Detail) (ok bool) {
	switch {
	case spec.wildcard:
		ok = hasPEP440Prefix(d, spec.version, len(spec.version.Numbers), true)
	case spec.version.local != "":
		ok = pep440Scheme.Compare(d, spec.version) == 0
	default:
		ok = comparePublic(d, spec.version) == 0
	}
	return ok
}

// less reports whether d matches "<" with the clause's version. Unless
// the clause's version is a pre-release, it refuses a pre-release of that
// version: one that equals it once its pre- and dev-release are removed.
func (spec pep440Spec) less(d *PEP440Detail) (ok bool) {
	if pep440Scheme.Compare(d, spec.version) >= 0 {
		goto end
	}
	if !spec.version.IsPreRelease() && d.IsPreRelease() &&
		comparePublic(d.withoutPreAndDev(), spec.version) == 0 {
		goto end
	}
	ok = true
end:
	return ok
}

// greater reports whether d matches ">" with the clause's version. Unless
// the clause's version is a post-release, it refuses a post-release of that
// version: one that equals it once its post- and dev-release are removed.
// It also refuses a local version of that version.
func (spec pep440Spec) greater(d *PEP440Detail) (ok bool) {
	if pep440Scheme.Compare(d, spec.version) <= 0 {
		goto end
	}
	if spec.version.Post == nil && d.Post != nil &&
		comparePublic(d.withoutPostAndDev(), spec.version) == 0 {
		goto end
	}
	if d.local != "" && comparePublic(d, spec.version) == 0 {
		goto end
	}
	ok = true
end:
	return ok
}

// withoutPreAndDev returns a copy of d without its pre- and dev-release.
func (d *PEP440Detail) withoutPreAndDev() *PEP440Detail {
	c := *d
	c.Pre, c.Dev = nil, nil
	return &c
}

// withoutPostAndDev returns a copy of d without its post- and dev-release.
func (d *PEP440Detail) withoutPostAndDev() *PEP440Detail {
	c := *d
	c.Post, c.Dev = nil, nil
	return &c
}

// hasPEP440Prefix reports whether d begins with prefix's epoch and first n
// release numbers, padding d's release with zeros, and, when withSuffix is
// true, with prefix's pre- and post-release too. It is packaging's prefix
// match for "==V.*" and "~=".
func hasPEP440Prefix(d, prefix *PEP440Detail, n int, withSuffix bool) (ok bool) {
	var want, got []string

	want = pep440Tokens(prefix, n, withSuffix)
	got = pep440Tokens(d, max(n, len(d.Numbers)), true)
	if len(got) < len(want) {
		goto end
	}
	ok = slices.Equal(got[:len(want)], want)
end:
	return ok
}

// pep440Tokens returns d's public version as a list: the epoch, the first n
// release numbers (padded with zeros), and, when withSuffix is true, its
// pre-, post- and dev-release.
func pep440Tokens(d *PEP440Detail, n int, withSuffix bool) (tokens []string) {
	var i int

	tokens = append(tokens, strconv.Itoa(d.Epoch))
	for i = 0; i < n; i++ {
		tokens = append(tokens, "0")
		if i < len(d.Numbers) {
			tokens[len(tokens)-1] = strconv.Itoa(d.Numbers[i])
		}
	}
	if !withSuffix {
		goto end
	}
	if d.Pre != nil {
		tokens = append(tokens, d.Pre.Label+strconv.Itoa(d.Pre.Number))
	}
	if d.Post != nil {
		tokens = append(tokens, "post"+strconv.Itoa(*d.Post))
	}
	if d.Dev != nil {
		tokens = append(tokens, "dev"+strconv.Itoa(*d.Dev))
	}
end:
	return tokens
}
