package versions

import (
	"cmp"
	"regexp"
	"strconv"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

func init() {
	RegisterScheme(PEP440{})
}

// PEP440 is the version scheme of Python packaging, PEP 440
// (https://peps.python.org/pep-0440/), as pypa's packaging library
// implements it.
//
// PEP440 accepts every form packaging normalises: an optional "v", an epoch
// ("1!"), release numbers, a pre-release (a, b, rc, and the spellings alpha,
// beta, c, pre and preview, with optional separators), a post-release
// (".post1", "-1", "rev1", "r1"), a dev release (".dev1") and a local version
// label ("+ubuntu.1"), in any letter case. Leading zeros are dropped:
// "01.2" is 1.2. The text is kept as written; the detail holds the
// normalised parts.
//
// PEP440 orders versions by packaging's comparison key:
//   - the epoch first: 1!1.0 > 2.0;
//   - then the release numbers, with trailing zeros dropped, so 1.0 equals
//     1.0.0;
//   - then the pre-release: a dev-only release before any pre-release,
//     pre-releases a < b < rc by number, and a final release after them;
//   - then the post-release: none before any;
//   - then the dev release: any dev release before none;
//   - then the local label: none before any, and segment by segment,
//     numbers numerically and after words, words in lowercase ASCII order.
//
// So 1.0.dev0 < 1.0a1 < 1.0b1 < 1.0rc1 < 1.0 < 1.0+local < 1.0.post1.dev0 <
// 1.0.post1. A local version orders after its public version, as PEP 440
// specifies; constraint matching still treats it as a build of the public
// version.
//
// In constraints, pre-releases and dev releases are pre-releases, and the
// local label, with its "+", is the qualifier. The default grammar needs one
// release number in an operand, because PEP 440 itself makes 3.8 equal to
// 3.8.0, and accepts "*" as the only wildcard. The "pep440:" prefix selects
// PEP 440's own specifier syntax instead.
type PEP440 struct{}

// PEP440Detail is PEP440's reading of one version, normalised.
type PEP440Detail struct {
	// Epoch holds the epoch, 0 when the version has none.
	Epoch int `json:"epoch"`

	// Numbers holds the release numbers, trailing zeros kept.
	Numbers []int `json:"release"`

	// Pre holds the pre-release, or nil.
	Pre *PEP440Pre `json:"pre,omitempty"`

	// Post holds the post-release number, or nil.
	Post *int `json:"post,omitempty"`

	// Dev holds the dev-release number, or nil.
	Dev *int `json:"dev,omitempty"`

	// Local holds the local label's segments, lowercased, or nil.
	Local []string `json:"local,omitempty"`

	local string
}

// PEP440Pre is a PEP 440 pre-release: its normalised label, "a", "b" or "rc",
// and its number.
type PEP440Pre struct {
	Label  string `json:"label"`
	Number int    `json:"number"`
}

var _ Scheme = PEP440{}

// pep440RE is packaging's VERSION_PATTERN, anchored. It matches lowercase
// text: Parse lowers ASCII letters first, so letter case is ignored without
// Go's Unicode case folding, which would let "ſ" (U+017F) match "s".
var pep440RE = regexp.MustCompile(`^v?` +
	`(?:([0-9]+)!)?` +
	`([0-9]+(?:\.[0-9]+)*)` +
	`([-_.]?(alpha|a|beta|b|preview|pre|c|rc)[-_.]?([0-9]+)?)?` +
	`((?:-([0-9]+))|(?:[-_.]?(post|rev|r)[-_.]?([0-9]+)?))?` +
	`([-_.]?(dev)[-_.]?([0-9]+)?)?` +
	`(\+[a-z0-9]+(?:[-_.][a-z0-9]+)*)?$`,
)

// pep440LocalSepRE splits a local label into segments.
var pep440LocalSepRE = regexp.MustCompile(`[-_.]`)

// Indexes of pep440RE's submatches.
const (
	pep440Epoch   = 1
	pep440Release = 2
	pep440Pre     = 3
	pep440PreL    = 4
	pep440PreN    = 5
	pep440Post    = 6
	pep440PostN1  = 7
	pep440PostN2  = 9
	pep440Dev     = 10
	pep440DevN    = 12
	pep440Local   = 13
)

// Name returns "pep440".
func (PEP440) Name() string {
	return "pep440"
}

// ConstraintRules returns one component and "*".
func (PEP440) ConstraintRules() ConstraintRules {
	return ConstraintRules{MinComponents: 1, Wildcards: []string{"*"}}
}

// Parse reads v under PEP 440's rules; see PEP440.
func (PEP440) Parse(v dt.Version) (detail SchemeDetail, err error) {
	var m []string
	var d *PEP440Detail

	m = pep440RE.FindStringSubmatch(asciiLower(string(v)))
	if m == nil {
		err = NewErr(ErrInvalidVersion, ErrUnexpectedSuffix, "suffix", v.Suffix())
		goto end
	}
	d, err = newPEP440Detail(m, string(v))
	if err != nil {
		goto end
	}
	detail = d
end:
	return detail, err
}

// newPEP440Detail builds a detail from pep440RE's submatches of text,
// lowered.
func newPEP440Detail(m []string, text string) (d *PEP440Detail, err error) {
	var n int
	var part string

	d = &PEP440Detail{}
	d.Epoch, err = optionalInt(m[pep440Epoch])
	if err != nil {
		goto end
	}
	for _, part = range strings.Split(m[pep440Release], ".") {
		n, err = parseInt32(part)
		if err != nil {
			goto end
		}
		d.Numbers = append(d.Numbers, n)
	}
	err = d.setOptionalParts(m)
	if err != nil {
		goto end
	}
	if m[pep440Local] != "" {
		// Lowering keeps every byte's position, so the label as written is
		// the same length at the end of text.
		d.local = text[len(text)-len(m[pep440Local]):]
		d.Local = pep440LocalSepRE.Split(m[pep440Local][1:], -1)
	}
end:
	if err != nil {
		d = nil
	}
	return d, err
}

// setOptionalParts fills d's pre-, post- and dev-release from pep440RE's
// submatches.
func (d *PEP440Detail) setOptionalParts(m []string) (err error) {
	var pre, post, dev int

	if m[pep440Pre] != "" {
		pre, err = optionalInt(m[pep440PreN])
		if err != nil {
			goto end
		}
		d.Pre = &PEP440Pre{Label: normalizePreLabel(m[pep440PreL]), Number: pre}
	}
	if m[pep440Post] != "" {
		post, err = optionalInt(m[pep440PostN1] + m[pep440PostN2])
		if err != nil {
			goto end
		}
		d.Post = &post
	}
	if m[pep440Dev] != "" {
		dev, err = optionalInt(m[pep440DevN])
		if err != nil {
			goto end
		}
		d.Dev = &dev
	}
end:
	return err
}

// asciiLower returns s with ASCII letters A to Z lowered and every other
// byte unchanged.
func asciiLower(s string) string {
	var b []byte
	var i int

	b = []byte(s)
	for i = range b {
		if b[i] >= 'A' && b[i] <= 'Z' {
			b[i] += 'a' - 'A'
		}
	}
	return string(b)
}

// optionalInt parses digits, or returns 0 for "", as PEP 440 reads an
// omitted pre-, post- or dev-release number.
func optionalInt(digits string) (n int, err error) {
	if digits == "" {
		goto end
	}
	n, err = parseInt32(digits)
end:
	return n, err
}

// normalizePreLabel returns PEP 440's normal spelling of a pre-release label.
func normalizePreLabel(label string) (normal string) {
	switch label {
	case "a", "alpha":
		normal = "a"
	case "b", "beta":
		normal = "b"
	default:
		normal = "rc"
	}
	return normal
}

// Compare orders a and b under PEP 440's rules; see PEP440.
func (PEP440) Compare(a, b SchemeDetail) (c int) {
	var x, y *PEP440Detail
	var ok bool

	x, ok = a.(*PEP440Detail)
	if !ok {
		goto end
	}
	y, ok = b.(*PEP440Detail)
	if !ok {
		goto end
	}
	c = comparePublic(x, y)
	if c != 0 {
		goto end
	}
	c = compareLocal(x.Local, y.Local)
end:
	return c
}

// comparePublic orders a and b by everything but their local labels.
func comparePublic(a, b *PEP440Detail) (c int) {
	c = cmp.Compare(a.Epoch, b.Epoch)
	if c != 0 {
		goto end
	}
	c = comparePadded(a.Numbers, b.Numbers)
	if c != 0 {
		goto end
	}
	c = cmp.Compare(a.preKey(), b.preKey())
	if c != 0 {
		goto end
	}
	c = compareOptional(a.Pre, b.Pre)
	if c != 0 {
		goto end
	}
	c = compareMissingFirst(a.Post, b.Post)
	if c != 0 {
		goto end
	}
	c = compareMissingLast(a.Dev, b.Dev)
end:
	return c
}

// preKey ranks d's pre-release state: -1 for a dev-only release, 0 for a
// pre-release, 1 for neither. compareOptional orders two pre-releases.
func (d *PEP440Detail) preKey() (key int) {
	switch {
	case d.Pre != nil:
		key = 0
	case d.Post == nil && d.Dev != nil:
		key = -1
	default:
		key = 1
	}
	return key
}

// compareOptional orders two pre-releases by label, a < b < rc, then by
// number. It returns 0 when either is nil; preKey has ordered that case.
func compareOptional(a, b *PEP440Pre) (c int) {
	if a == nil || b == nil {
		goto end
	}
	c = strings.Compare(a.Label, b.Label)
	if c != 0 {
		goto end
	}
	c = cmp.Compare(a.Number, b.Number)
end:
	return c
}

// compareMissingFirst orders two optional numbers with a missing one first.
func compareMissingFirst(a, b *int) (c int) {
	switch {
	case a == nil && b == nil:
		c = 0
	case a == nil:
		c = -1
	case b == nil:
		c = 1
	default:
		c = cmp.Compare(*a, *b)
	}
	return c
}

// compareMissingLast orders two optional numbers with a missing one last.
func compareMissingLast(a, b *int) (c int) {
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

// compareLocal orders two local labels: none first, then segment by
// segment, numbers numerically and after words, and a shorter label first
// when it begins the longer one.
func compareLocal(a, b []string) (c int) {
	var i int

	switch {
	case a == nil && b == nil:
		goto end
	case a == nil:
		c = -1
		goto end
	case b == nil:
		c = 1
		goto end
	}
	for i = 0; i < min(len(a), len(b)); i++ {
		c = compareLocalSegment(a[i], b[i])
		if c != 0 {
			goto end
		}
	}
	c = cmp.Compare(len(a), len(b))
end:
	return c
}

// compareLocalSegment orders two local-label segments.
func compareLocalSegment(a, b string) (c int) {
	var an, bn bool

	an = isAllDigits(a)
	bn = isAllDigits(b)
	switch {
	case an && bn:
		c = compareDigits(trimLeadingZeros(a), trimLeadingZeros(b))
	case an:
		c = 1
	case bn:
		c = -1
	default:
		c = strings.Compare(a, b)
	}
	return c
}

// trimLeadingZeros removes leading zeros from digits, keeping one digit.
func trimLeadingZeros(digits string) string {
	var trimmed string

	trimmed = strings.TrimLeft(digits, "0")
	if trimmed == "" {
		trimmed = "0"
	}
	return trimmed
}

// Release returns the epoch, when not 0, and the release numbers without
// trailing zeros: "1.2" for "1.2.0rc1", "1!2" for "1!2.0".
func (d *PEP440Detail) Release() (release string) {
	release = joinRelease(d.Numbers)
	if d.Epoch != 0 {
		release = strconv.Itoa(d.Epoch) + "!" + release
	}
	return release
}

// IsPreRelease reports whether d is a pre-release or a dev release.
func (d *PEP440Detail) IsPreRelease() bool {
	return d.Pre != nil || d.Dev != nil
}

// Qualifier returns the local label with its "+", as written.
func (d *PEP440Detail) Qualifier() string {
	return d.local
}
