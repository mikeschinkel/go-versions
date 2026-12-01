package versions

import (
	"sync"
)

// SchemeRegistry holds schemes by name, so a scheme can be found from the name
// a config file or a JSON value gives. It follows go-cliutil's ED-1671 pattern:
// a registry type, a default one filled from init(), and no setter.
type SchemeRegistry struct {
	mu      sync.RWMutex
	schemes []Scheme
}

// NewSchemeRegistry returns an empty SchemeRegistry.
func NewSchemeRegistry() *SchemeRegistry {
	return &SchemeRegistry{}
}

var defaultSchemeRegistry = NewSchemeRegistry()

// DefaultSchemeRegistry returns the SchemeRegistry that RegisterScheme fills.
// It holds the built-in schemes Git, SemVer and PEP440.
func DefaultSchemeRegistry() *SchemeRegistry {
	return defaultSchemeRegistry
}

// RegisterScheme registers s in the DefaultSchemeRegistry, normally from the
// init() of the scheme's own file.
func RegisterScheme(s Scheme) {
	defaultSchemeRegistry.Register(s)
}

// Register records s. It only records, so it is safe to call from init();
// Validate reports a nil scheme, a malformed name or a duplicate.
func (r *SchemeRegistry) Register(s Scheme) {
	r.mu.Lock()
	r.schemes = append(r.schemes, s)
	r.mu.Unlock()
}

// Lookup returns the scheme registered under name. When name was registered
// more than once, the first registration wins.
func (r *SchemeRegistry) Lookup(name string) (s Scheme, ok bool) {
	var candidate Scheme

	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, candidate = range r.schemes {
		if candidate == nil {
			continue
		}
		if candidate.Name() != name {
			continue
		}
		s = candidate
		ok = true
		goto end
	}
end:
	return s, ok
}

// Names returns the registered schemes' names in registration order.
func (r *SchemeRegistry) Names() (names []string) {
	var s Scheme

	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, s = range r.schemes {
		if s == nil {
			continue
		}
		names = append(names, s.Name())
	}
	return names
}

// Validate reports every registration error: a nil scheme, a malformed name
// (see Scheme.Name) or a name registered twice.
func (r *SchemeRegistry) Validate() (err error) {
	var errs []error
	var s Scheme
	var seen map[string]bool
	var name string

	seen = make(map[string]bool)
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, s = range r.schemes {
		if s == nil {
			errs = append(errs, NewErr(ErrInvalidRegistration, ErrNilScheme))
			continue
		}
		name = s.Name()
		if !validName(name) {
			errs = append(errs, NewErr(ErrInvalidRegistration, ErrMalformedName, "scheme", name))
			continue
		}
		if seen[name] {
			errs = append(errs, NewErr(ErrInvalidRegistration, ErrDuplicateName, "scheme", name))
			continue
		}
		seen[name] = true
	}
	err = CombineErrs(errs)
	return err
}

// validName reports whether name is a lowercase ASCII letter followed by
// lowercase ASCII letters and digits. Scheme names and syntax prefixes share
// this rule.
func validName(name string) (valid bool) {
	var i int
	var c byte

	if name == "" {
		goto end
	}
	if !isLowerLetter(name[0]) {
		goto end
	}
	for i = 1; i < len(name); i++ {
		c = name[i]
		if isLowerLetter(c) || isDigit(c) {
			continue
		}
		goto end
	}
	valid = true
end:
	return valid
}

// isLowerLetter reports whether c is an ASCII letter from a to z.
func isLowerLetter(c byte) bool {
	return c >= 'a' && c <= 'z'
}

// isDigit reports whether c is an ASCII digit.
func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// sameScheme reports whether a and b are the same scheme: both non-nil with
// the same name.
func sameScheme(a, b Scheme) (same bool) {
	if a == nil || b == nil {
		goto end
	}
	same = a.Name() == b.Name()
end:
	return same
}
