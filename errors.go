package versions

import (
	"errors"
)

// Layer sentinels: every error this package returns carries one of these, so a
// caller can tell a bad version from a bad constraint with errors.Is.
var (
	// ErrInvalidVersion marks text a scheme does not accept as a version.
	ErrInvalidVersion = errors.New("invalid version")

	// ErrInvalidConstraint marks text a constraint syntax does not accept.
	ErrInvalidConstraint = errors.New("invalid constraint")

	// ErrInvalidJSON marks JSON that does not decode to a Version or
	// Constraint.
	ErrInvalidJSON = errors.New("invalid JSON")

	// ErrInvalidRegistration marks a scheme or syntax registration that
	// Validate rejects.
	ErrInvalidRegistration = errors.New("invalid registration")
)

// Category sentinels, joined with a layer sentinel above.
var (
	// ErrZeroVersion marks a use of a zero Version, which has no scheme.
	ErrZeroVersion = errors.New("zero version")

	// ErrZeroConstraint marks a use of a zero Constraint, which has no
	// scheme.
	ErrZeroConstraint = errors.New("zero constraint")

	// ErrNilScheme marks a nil Scheme passed where one is required.
	ErrNilScheme = errors.New("nil scheme")

	// ErrSchemeMismatch marks two values, or a value and a syntax, bound to
	// different schemes. Comparing across schemes is always an error.
	ErrSchemeMismatch = errors.New("scheme mismatch")

	// ErrUnknownScheme marks a scheme name no registry holds.
	ErrUnknownScheme = errors.New("unknown scheme")

	// ErrUnknownSyntax marks a constraint prefix no registry holds.
	ErrUnknownSyntax = errors.New("unknown constraint syntax")

	// ErrDuplicateName marks a second registration under a name or prefix
	// already registered.
	ErrDuplicateName = errors.New("duplicate name")

	// ErrMalformedName marks a scheme name or syntax prefix that breaks the
	// naming rule: a lowercase ASCII letter, then lowercase letters and
	// digits.
	ErrMalformedName = errors.New("malformed name")

	// ErrNoVersions marks Max called with no versions.
	ErrNoVersions = errors.New("no versions")

	// ErrUnexpectedSuffix marks text after a version's recognized parts.
	ErrUnexpectedSuffix = errors.New("unexpected suffix")

	// ErrWrongComponentCount marks a version or operand with a number of
	// release components its scheme or syntax does not allow.
	ErrWrongComponentCount = errors.New("wrong number of release components")

	// ErrLeadingZero marks a number written with a leading zero where the
	// scheme forbids one.
	ErrLeadingZero = errors.New("leading zero")

	// ErrEpochNotAllowed marks an epoch in a scheme that has none.
	ErrEpochNotAllowed = errors.New("epoch not allowed")

	// ErrEmptyClause marks an empty alternative or clause in a constraint,
	// as in "1.0.0,,2.0.0".
	ErrEmptyClause = errors.New("empty clause")

	// ErrUnsupportedOperator marks an operator a constraint syntax does not
	// define, such as "=" in the default grammar.
	ErrUnsupportedOperator = errors.New("unsupported operator")

	// ErrWildcardNotAllowed marks a wildcard where a syntax forbids one, such
	// as after ">" or a spelling the scheme does not accept.
	ErrWildcardNotAllowed = errors.New("wildcard not allowed")

	// ErrQualifierWithRange marks a qualified operand, such as
	// "2.50.1 (Apple Git-155)", combined with >, >=, < or <=.
	ErrQualifierWithRange = errors.New("qualifier with range operator")

	// ErrLocalNotAllowed marks a PEP 440 local version label in a specifier
	// whose operator does not allow one.
	ErrLocalNotAllowed = errors.New("local version label not allowed")

	// ErrFieldMismatch marks a JSON field that disagrees with the version
	// text it was decoded beside.
	ErrFieldMismatch = errors.New("field disagrees with text")
)
