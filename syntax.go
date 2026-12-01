package versions

import (
	"sync"
	"sync/atomic"
)

// Syntax is a constraint syntax written with a prefix, such as "npm:" or
// "pep440:". Each syntax is bound to one scheme. The built-in syntaxes are
// "git:" and "semver:" (the default grammar under Git and SemVer), "pep440:"
// (PEP 440 version specifiers) and "npm:" (node-semver ranges, under SemVer).
// The prefix "vers" is reserved for package-url's vers syntax.
type Syntax interface {
	// Prefix returns the text before the ":", such as "npm". It follows the
	// naming rule of Scheme.Name.
	Prefix() string

	// Scheme returns the scheme the syntax is bound to.
	Scheme() Scheme

	// Parse parses body, the text after "<prefix>:", and returns its
	// matcher, or an error joined with ErrInvalidConstraint.
	Parse(body string, args *ConstraintArgs) (Matcher, error)
}

// SyntaxRegistry holds prefixed constraint syntaxes by prefix. The default
// one, filled from init(), is what ParseConstraint uses unless
// ConstraintArgs names another; SetDefaultSyntaxRegistry replaces it.
type SyntaxRegistry struct {
	mu       sync.RWMutex
	syntaxes []Syntax
}

// NewSyntaxRegistry returns an empty SyntaxRegistry.
func NewSyntaxRegistry() *SyntaxRegistry {
	return &SyntaxRegistry{}
}

// builtinSyntaxRegistry is the registry the package's init() functions fill,
// and the default until SetDefaultSyntaxRegistry replaces it.
var builtinSyntaxRegistry = NewSyntaxRegistry()

// defaultSyntaxRegistry holds the current default. It is set in its declaration, not
// in an init(), so the init() functions of other files that register into it
// always find it set.
var defaultSyntaxRegistry = newAtomicSyntaxRegistry(builtinSyntaxRegistry)

// newAtomicSyntaxRegistry returns an atomic pointer holding r.
func newAtomicSyntaxRegistry(r *SyntaxRegistry) *atomic.Pointer[SyntaxRegistry] {
	p := &atomic.Pointer[SyntaxRegistry]{}
	p.Store(r)
	return p
}

// DefaultSyntaxRegistry returns the SyntaxRegistry that RegisterSyntax fills
// and that ParseConstraint and Constraint's UnmarshalJSON use when no other
// is given. Until SetDefaultSyntaxRegistry replaces it, it holds the built-in
// syntaxes git, semver, pep440 and npm.
func DefaultSyntaxRegistry() *SyntaxRegistry {
	return defaultSyntaxRegistry.Load()
}

// SetDefaultSyntaxRegistry makes r the default SyntaxRegistry and returns the
// one it replaced, so a test can install a test double and restore the
// original:
//
//	prev := versions.SetDefaultSyntaxRegistry(fake)
//	t.Cleanup(func() { versions.SetDefaultSyntaxRegistry(prev) })
//
// A nil r restores the built-in registry. The default is process-wide, so
// tests that replace it must not run in parallel with tests that use it.
func SetDefaultSyntaxRegistry(r *SyntaxRegistry) (prev *SyntaxRegistry) {
	if r == nil {
		r = builtinSyntaxRegistry
	}
	prev = defaultSyntaxRegistry.Swap(r)
	return prev
}

// RegisterSyntax registers s in the DefaultSyntaxRegistry, normally from the
// init() of the syntax's own file.
func RegisterSyntax(s Syntax) {
	DefaultSyntaxRegistry().Register(s)
}

// Register records s. It only records, so it is safe to call from init();
// Validate reports a nil syntax, a malformed prefix or a duplicate.
func (r *SyntaxRegistry) Register(s Syntax) {
	r.mu.Lock()
	r.syntaxes = append(r.syntaxes, s)
	r.mu.Unlock()
}

// Lookup returns the syntax registered under prefix. When prefix was
// registered more than once, the first registration wins.
func (r *SyntaxRegistry) Lookup(prefix string) (s Syntax, ok bool) {
	var candidate Syntax

	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, candidate = range r.syntaxes {
		if candidate == nil {
			continue
		}
		if candidate.Prefix() != prefix {
			continue
		}
		s = candidate
		ok = true
		goto end
	}
end:
	return s, ok
}

// Prefixes returns the registered syntaxes' prefixes in registration order.
func (r *SyntaxRegistry) Prefixes() (prefixes []string) {
	var s Syntax

	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, s = range r.syntaxes {
		if s == nil {
			continue
		}
		prefixes = append(prefixes, s.Prefix())
	}
	return prefixes
}

// Validate reports every registration error: a nil syntax or scheme, a
// malformed prefix (see Scheme.Name; "v" followed only by digits is also
// refused) or a prefix registered twice.
func (r *SyntaxRegistry) Validate() (err error) {
	var errs []error
	var s Syntax
	var seen map[string]bool
	var prefix string

	seen = make(map[string]bool)
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, s = range r.syntaxes {
		if s == nil || s.Scheme() == nil {
			errs = append(errs, NewErr(ErrInvalidRegistration, ErrNilScheme))
			continue
		}
		prefix = s.Prefix()
		if !validName(prefix) || isVPrefixedNumber(prefix) {
			errs = append(errs, NewErr(ErrInvalidRegistration, ErrMalformedName, "prefix", prefix))
			continue
		}
		if seen[prefix] {
			errs = append(errs, NewErr(ErrInvalidRegistration, ErrDuplicateName, "prefix", prefix))
			continue
		}
		seen[prefix] = true
	}
	err = CombineErrs(errs)
	return err
}

// defaultSyntax is a Syntax that parses its body with the default grammar
// under one scheme.
type defaultSyntax struct {
	prefix string
	scheme Scheme
}

// NewDefaultSyntax returns a Syntax that parses the body after "<prefix>:"
// with the default grammar (see ParseConstraint) under scheme. The built-in
// "git:" and "semver:" syntaxes are made this way; a caller adding a scheme
// can register one for it too.
func NewDefaultSyntax(prefix string, scheme Scheme) Syntax {
	return defaultSyntax{prefix: prefix, scheme: scheme}
}

// Prefix returns the syntax's prefix.
func (s defaultSyntax) Prefix() string {
	return s.prefix
}

// Scheme returns the syntax's scheme.
func (s defaultSyntax) Scheme() Scheme {
	return s.scheme
}

// Parse parses body with the default grammar under the syntax's scheme.
func (s defaultSyntax) Parse(body string, _ *ConstraintArgs) (Matcher, error) {
	return parseDefaultGrammar(body, s.scheme)
}
