package versions

import (
	"slices"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

// clauseKind says how a default-grammar clause matches.
type clauseKind int

const (
	// exactClause is a bare unqualified version: any vendor build of it.
	exactClause clauseKind = iota
	// qualifiedClause is a bare qualified version: only that qualifier.
	qualifiedClause
	// patternClause is a qualified version whose qualifier holds "*".
	patternClause
	// wildcardClause is release numbers with a trailing wildcard: "2.52.*".
	wildcardClause
	// rangeClause is an operator and a complete unqualified version.
	rangeClause
)

// clause is one comma-separated part of a default-grammar alternative.
type clause struct {
	kind    clauseKind
	op      string
	operand Version
	numbers []int
	pattern string
}

// alternative is one "||"-separated part of a default-grammar constraint:
// clauses that must all match.
type alternative struct {
	clauses []clause
}

// defaultMatcher matches a constraint written in the default grammar.
type defaultMatcher struct {
	alternatives []alternative
}

// parseDefaultGrammar parses s, a constraint in the default grammar, under
// scheme.
func parseDefaultGrammar(s string, scheme Scheme, args *ConstraintArgs) (m Matcher, err error) {
	var dm defaultMatcher
	var altText string
	var alt alternative
	var minimum int

	minimum = scheme.ConstraintRules().MinComponents
	if args != nil && args.MinComponents > 0 {
		minimum = args.MinComponents
	}
	for _, altText = range strings.Split(s, "||") {
		alt, err = parseAlternative(altText, scheme, minimum)
		if err != nil {
			goto end
		}
		dm.alternatives = append(dm.alternatives, alt)
	}
	m = dm
end:
	return m, err
}

// parseAlternative parses one "||"-separated part of a default-grammar
// constraint.
func parseAlternative(s string, scheme Scheme, minimum int) (alt alternative, err error) {
	var text string
	var cl clause

	for _, text = range strings.Split(s, ",") {
		cl, err = parseClause(strings.TrimSpace(text), scheme, minimum)
		if err != nil {
			goto end
		}
		alt.clauses = append(alt.clauses, cl)
	}
end:
	return alt, err
}

// parseClause parses one comma-separated clause of the default grammar.
func parseClause(s string, scheme Scheme, minimum int) (cl clause, err error) {
	var operand string

	if s == "" {
		err = NewErr(ErrInvalidConstraint, ErrEmptyClause)
		goto end
	}
	cl.op, operand = splitOperator(s)
	operand = strings.TrimLeft(operand, " ")
	if operand == "" {
		err = NewErr(ErrInvalidConstraint, ErrEmptyClause)
		goto end
	}
	switch operand[0] {
	case '=', '!', '~', '^', '<', '>':
		err = NewErr(ErrInvalidConstraint, ErrUnsupportedOperator, "operator", leadingOperator(operand))
		goto end
	}
	switch {
	case isReleaseWildcard(operand):
		cl, err = parseWildcardClause(cl.op, operand, scheme)
	case strings.Contains(operand, "*"):
		cl, err = parsePatternClause(cl.op, operand, scheme, minimum)
	default:
		cl, err = parseVersionClause(cl.op, operand, scheme, minimum)
	}
end:
	if err != nil {
		err = WithErr(err, "clause", s)
	}
	return cl, err
}

// splitOperator splits s into a leading ">=", "<=", ">" or "<" and the rest.
func splitOperator(s string) (op, rest string) {
	switch {
	case strings.HasPrefix(s, ">="), strings.HasPrefix(s, "<="):
		op = s[:2]
	case strings.HasPrefix(s, ">"), strings.HasPrefix(s, "<"):
		op = s[:1]
	}
	rest = s[len(op):]
	return op, rest
}

// leadingOperator returns s's leading run of operator characters.
func leadingOperator(s string) string {
	var i int

	for i < len(s) && strings.IndexByte("=!~^<>", s[i]) >= 0 {
		i++
	}
	return s[:i]
}

// isReleaseWildcard reports whether s is release numbers followed by a
// final "." and a wildcard spelling, "*", "x" or "X", as in "2.52.*" or
// "v2.x". Whether the scheme accepts the spelling is checked later.
func isReleaseWildcard(s string) (is bool) {
	var dot int
	var head string

	dot = strings.LastIndexByte(s, '.')
	if dot < 0 {
		goto end
	}
	switch s[dot+1:] {
	case "*", "x", "X":
	default:
		goto end
	}
	head = strings.TrimPrefix(s[:dot], "v")
	is = parseDottedNumbers(head) != nil
end:
	return is
}

// parseDottedNumbers returns the numbers of s when s is one or more ASCII
// digit runs joined by single dots, or nil otherwise.
func parseDottedNumbers(s string) (numbers []int) {
	var part string
	var v dt.Version
	var err error

	for _, part = range strings.Split(s, ".") {
		if part == "" || strings.Trim(part, "0123456789") != "" {
			numbers = nil
			goto end
		}
	}
	v, err = dt.ParseVersion(s, nil)
	if err != nil {
		goto end
	}
	numbers = v.Numbers()
end:
	return numbers
}

// parseWildcardClause parses a release wildcard such as "2.52.*".
func parseWildcardClause(op, operand string, scheme Scheme) (cl clause, err error) {
	dot := strings.LastIndexByte(operand, '.')
	if op != "" {
		err = NewErr(ErrInvalidConstraint, ErrWildcardNotAllowed, "operator", op)
		goto end
	}
	if !slices.Contains(scheme.ConstraintRules().Wildcards, operand[dot+1:]) {
		err = NewErr(ErrInvalidConstraint, ErrWildcardNotAllowed,
			"wildcard", operand[dot+1:],
			"accepted", strings.Join(scheme.ConstraintRules().Wildcards, " "),
		)
		goto end
	}
	cl = clause{
		kind:    wildcardClause,
		numbers: parseDottedNumbers(strings.TrimPrefix(operand[:dot], "v")),
	}
end:
	return cl, err
}

// parsePatternClause parses a qualified operand whose qualifier holds "*",
// such as "2.45.1.windows.*".
func parsePatternClause(op, operand string, scheme Scheme, minimum int) (cl clause, err error) {
	var probe, base Version
	var qualifier string

	if op != "" {
		err = NewErr(ErrInvalidConstraint, ErrQualifierWithRange, "operator", op)
		goto end
	}
	// Each "*" stands in for text of any length; "0" lets the scheme read
	// the operand so its qualifier, and so the pattern, can be found.
	probe, err = parseOperand(strings.ReplaceAll(operand, "*", "0"), scheme, minimum)
	if err != nil {
		goto end
	}
	qualifier = probe.detail.Qualifier()
	if qualifier == "" || strings.Contains(operand[:len(operand)-len(qualifier)], "*") {
		err = NewErr(ErrInvalidConstraint, ErrWildcardNotAllowed, "operand", operand)
		goto end
	}
	base, err = probe.unqualified()
	if err != nil {
		goto end
	}
	cl = clause{
		kind:    patternClause,
		operand: base,
		pattern: operand[len(operand)-len(qualifier):],
	}
end:
	return cl, err
}

// parseVersionClause parses a complete version, bare or after an operator.
func parseVersionClause(op, operand string, scheme Scheme, minimum int) (cl clause, err error) {
	var v Version

	v, err = parseOperand(operand, scheme, minimum)
	if err != nil {
		goto end
	}
	cl = clause{op: op, operand: v}
	switch {
	case v.detail.Qualifier() != "" && op != "":
		err = NewErr(ErrInvalidConstraint, ErrQualifierWithRange, "operator", op)
	case v.detail.Qualifier() != "":
		cl.kind = qualifiedClause
	case op != "":
		cl.kind = rangeClause
	default:
		cl.kind = exactClause
	}
end:
	return cl, err
}

// parseOperand parses operand as a version under scheme and checks it has at
// least minimum release numbers.
func parseOperand(operand string, scheme Scheme, minimum int) (v Version, err error) {
	var dv dt.Version

	dv, err = dt.ParseVersion(operand, nil)
	if err != nil {
		err = NewErr(ErrInvalidConstraint, err)
		goto end
	}
	if len(dv.Numbers()) < minimum {
		err = NewErr(ErrInvalidConstraint, ErrWrongComponentCount,
			"operand", operand,
			"minimum", minimum,
		)
		goto end
	}
	v, err = Parse(dv, scheme)
	if err != nil {
		err = NewErr(ErrInvalidConstraint, err)
		goto end
	}
end:
	return v, err
}

// Match reports whether v satisfies any alternative.
func (m defaultMatcher) Match(v Version) (ok bool) {
	var unq Version
	var err error
	var alt alternative

	unq, err = v.unqualified()
	if err != nil {
		goto end
	}
	for _, alt = range m.alternatives {
		if !alt.match(v, unq) {
			continue
		}
		ok = true
		goto end
	}
end:
	return ok
}

// match reports whether v, whose unqualified form is unq, satisfies every
// clause of alt and the pre-release rule.
func (alt alternative) match(v, unq Version) (ok bool) {
	var cl clause

	for _, cl = range alt.clauses {
		if !cl.match(v, unq) {
			goto end
		}
	}
	if v.IsPreRelease() && !alt.allowsPreRelease(v) {
		goto end
	}
	ok = true
end:
	return ok
}

// allowsPreRelease reports whether an operand of alt names a pre-release of
// the same release as v.
func (alt alternative) allowsPreRelease(v Version) (ok bool) {
	var cl clause

	for _, cl = range alt.clauses {
		if cl.operand.IsZero() || !cl.operand.IsPreRelease() {
			continue
		}
		if cl.operand.detail.Release() != v.detail.Release() {
			continue
		}
		ok = true
		goto end
	}
end:
	return ok
}

// match reports whether v, whose unqualified form is unq, satisfies cl.
func (cl clause) match(v, unq Version) (ok bool) {
	switch cl.kind {
	case exactClause:
		ok = mustCompare(unq, cl.operand) == 0
	case qualifiedClause:
		ok = mustCompare(v, cl.operand) == 0 &&
			strings.EqualFold(v.detail.Qualifier(), cl.operand.detail.Qualifier())
	case patternClause:
		ok = v.detail.Qualifier() != "" &&
			mustCompare(unq, cl.operand) == 0 &&
			matchGlob(cl.pattern, v.detail.Qualifier())
	case wildcardClause:
		ok = v.text.Epoch() == 0 && hasNumberPrefix(v.text.Numbers(), cl.numbers)
	case rangeClause:
		ok = compareOp(mustCompare(unq, cl.operand), cl.op)
	}
	return ok
}

// compareOp reports whether a comparison result c satisfies op.
func compareOp(c int, op string) (ok bool) {
	switch op {
	case ">":
		ok = c > 0
	case ">=":
		ok = c >= 0
	case "<":
		ok = c < 0
	case "<=":
		ok = c <= 0
	case "", "=":
		ok = c == 0
	case "!=":
		ok = c != 0
	}
	return ok
}

// hasNumberPrefix reports whether numbers starts with prefix, treating a
// missing trailing number as 0.
func hasNumberPrefix(numbers, prefix []int) (ok bool) {
	var i, n int

	for i = range prefix {
		n = 0
		if i < len(numbers) {
			n = numbers[i]
		}
		if n != prefix[i] {
			goto end
		}
	}
	ok = true
end:
	return ok
}

// matchGlob reports whether s matches pattern, in which each "*" matches any
// run of characters, including none, and every other character matches
// itself.
func matchGlob(pattern, s string) (ok bool) {
	var star int
	var head string

	star = strings.IndexByte(pattern, '*')
	if star < 0 {
		ok = pattern == s
		goto end
	}
	head = pattern[:star]
	if !strings.HasPrefix(s, head) {
		goto end
	}
	ok = matchGlobTail(pattern[star+1:], s[len(head):])
end:
	return ok
}

// matchGlobTail reports whether some suffix of s matches pattern, the text
// after a "*".
func matchGlobTail(pattern, s string) (ok bool) {
	var i int

	for i = 0; i <= len(s); i++ {
		if matchGlob(pattern, s[i:]) {
			ok = true
			goto end
		}
	}
end:
	return ok
}
