package versions

import (
	"strings"

	"github.com/mikeschinkel/go-dt"
)

// Constraint matches versions of one scheme against a constraint string, such
// as ">=2.45.0, <3.0.0" or "npm:^2.52.0". It is bound to the scheme it was
// parsed under and rejects a Version of any other scheme.
//
// A constraint with no prefix uses the default grammar (see ParseConstraint)
// under the caller's scheme. A constraint written "<prefix>:<body>" uses the
// syntax registered under that prefix, whose scheme must be the caller's.
//
// The zero Constraint has no scheme, and Match returns ErrZeroConstraint for
// it.
type Constraint struct {
	text    string
	scheme  Scheme
	matcher Matcher
}

// Matcher reports whether a version satisfies a parsed constraint. A Syntax's
// Parse returns one. Match is only called with a non-zero Version of the
// syntax's scheme.
type Matcher interface {
	Match(v Version) bool
}

// ConstraintArgs holds the options for ParseConstraint. It has none yet; it
// exists so that adding one never changes ParseConstraint's signature. A
// nil *ConstraintArgs means the defaults.
//
// It deliberately holds nothing that changes how a constraint parses, such
// as a minimum component count or a syntax registry: a constraint's meaning
// must follow from its scheme and text alone, so that its JSON form,
// {scheme, text}, always decodes to the same constraint. Tests that need
// other syntaxes replace the default with SetDefaultSyntaxRegistry.
type ConstraintArgs struct{}

// ParseConstraint parses s as a constraint on versions of scheme.
//
// Without a prefix, s uses the default grammar (Endless decision ED-1691):
//   - A bare complete version means exactly that version: "2.52.0". There
//     is no "=".
//   - ">", ">=", "<" and "<=" take a complete version.
//   - A comma means AND, and "||" means OR: ">=2.45.0, <3.0.0 || 3.1.0".
//   - A trailing wildcard covers the remaining components: "2.52.*",
//     "2.*". The scheme lists the spellings it accepts; the built-in schemes
//     accept only "*".
//   - An operand with fewer release components than the scheme's minimum
//     is rejected, never padded: 3 for git and SemVer, 1 for PEP 440. A
//     caller needing another minimum wraps the scheme and overrides its
//     ConstraintRules.
//
// Vendor builds:
//   - An unqualified exact operand, "2.50.1", matches any vendor build of
//     that release, such as "2.50.1 (Apple Git-155)" and "2.50.1.windows.1".
//   - A qualified operand, "2.50.1 (Apple Git-155)", matches only that
//     qualifier.
//   - A qualifier containing "*" matches by pattern: "2.45.1.windows.*".
//   - A qualified operand cannot combine with >, >=, < or <=.
//
// Pre-releases: a pre-release, or a build the scheme treats like one (a git
// dev build, a PEP 440 dev release), satisfies a constraint only when an
// operand in the same "||" alternative names a pre-release of the same
// release. So ">=2.45.0" excludes "2.46.0.rc0", and ">=2.46.0.rc0" includes
// "2.46.0.rc1" but not "2.47.0.rc1".
//
// With a prefix, "<prefix>:<body>", the syntax registered under prefix parses
// body. A prefix is a lowercase ASCII letter followed by lowercase letters and
// digits, and is never "v" followed only by digits, which would read
// "v1:2.30" as a prefix. Parsing fails with ErrUnknownSyntax for a prefix not
// registered and with ErrSchemeMismatch for a syntax bound to another scheme.
//
// String returns s unchanged. args may be nil.
func ParseConstraint(s string, scheme Scheme, args *ConstraintArgs) (c Constraint, err error) {
	var matcher Matcher

	if args == nil {
		args = &ConstraintArgs{}
	}
	if scheme == nil {
		err = NewErr(ErrInvalidConstraint, ErrNilScheme)
		goto end
	}
	if s == "" {
		err = NewErr(ErrInvalidConstraint, dt.ErrEmpty)
		goto end
	}
	matcher, err = parseMatcher(s, scheme, args)
	if err != nil {
		goto end
	}
	c = Constraint{
		text:    s,
		scheme:  scheme,
		matcher: matcher,
	}
end:
	if err != nil {
		err = WithErr(err, "constraint", s)
	}
	return c, err
}

// parseMatcher parses s with the default grammar, or with the registered
// syntax its prefix names.
func parseMatcher(s string, scheme Scheme, args *ConstraintArgs) (matcher Matcher, err error) {
	var prefix, body string
	var hasPrefix bool
	var syntax Syntax

	prefix, body, hasPrefix = splitPrefix(s)
	if !hasPrefix {
		matcher, err = parseDefaultGrammar(s, scheme)
		goto end
	}
	syntax, err = lookupSyntax(prefix, scheme)
	if err != nil {
		goto end
	}
	matcher, err = syntax.Parse(body, args)
end:
	return matcher, err
}

// lookupSyntax finds the syntax registered under prefix and checks that it
// is bound to scheme.
func lookupSyntax(prefix string, scheme Scheme) (syntax Syntax, err error) {
	var ok bool

	syntax, ok = DefaultSyntaxRegistry().Lookup(prefix)
	if !ok {
		err = NewErr(ErrInvalidConstraint, ErrUnknownSyntax, "prefix", prefix)
		goto end
	}
	if !sameScheme(syntax.Scheme(), scheme) {
		err = NewErr(ErrInvalidConstraint, ErrSchemeMismatch,
			"prefix", prefix,
			"syntax_scheme", syntax.Scheme().Name(),
			"scheme", scheme.Name(),
		)
		goto end
	}
end:
	return syntax, err
}

// splitPrefix splits s into a syntax prefix and the body after its ":",
// when s starts with one.
func splitPrefix(s string) (prefix, body string, ok bool) {
	i := strings.IndexByte(s, ':')
	if i < 0 {
		goto end
	}
	if !validName(s[:i]) || isVPrefixedNumber(s[:i]) {
		goto end
	}
	prefix = s[:i]
	body = s[i+1:]
	ok = true
end:
	return prefix, body, ok
}

// isVPrefixedNumber reports whether s is "v" followed only by digits, as in
// the "v1" of "v1:2.30", which is a version with an epoch and not a prefix.
func isVPrefixedNumber(s string) (is bool) {
	var i int

	if len(s) < 2 || s[0] != 'v' {
		goto end
	}
	for i = 1; i < len(s); i++ {
		if !isDigit(s[i]) {
			goto end
		}
	}
	is = true
end:
	return is
}

// String returns the constraint's text exactly as it was parsed, or "" for
// the zero Constraint.
func (c Constraint) String() string {
	return c.text
}

// Scheme returns the constraint's scheme, or nil for the zero Constraint.
func (c Constraint) Scheme() Scheme {
	return c.scheme
}

// IsZero reports whether c is the zero Constraint.
func (c Constraint) IsZero() bool {
	return c.scheme == nil
}

// Match reports whether v satisfies c. It fails with ErrZeroConstraint for
// the zero Constraint, ErrZeroVersion for the zero Version, and
// ErrSchemeMismatch when v's scheme is not c's.
func (c Constraint) Match(v Version) (ok bool, err error) {
	if c.IsZero() {
		err = NewErr(ErrZeroConstraint)
		goto end
	}
	if v.IsZero() {
		err = NewErr(ErrZeroVersion)
		goto end
	}
	if !sameScheme(c.scheme, v.scheme) {
		err = NewErr(ErrSchemeMismatch, "scheme", c.scheme.Name(), "version_scheme", v.scheme.Name())
		goto end
	}
	ok = c.matcher.Match(v)
end:
	if err != nil {
		err = WithErr(err, "constraint", c.text, "version", v.String())
	}
	return ok, err
}
