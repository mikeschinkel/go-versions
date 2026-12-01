package versions

import (
	"github.com/mikeschinkel/go-dt"
)

// Version is a dt.Version read under a Scheme: its text, the scheme, and the
// scheme's detail. Its fields are unexported and set only by Parse, so every
// non-zero Version is valid under its scheme.
//
// The zero Version has no scheme. IsZero reports it, and every method that
// can fail returns ErrZeroVersion for it. Version is a value type, like
// time.Time; use *Version only where "absent" must differ from "invalid".
//
// Version has no MarshalText or UnmarshalText: text alone cannot carry the
// scheme, so reading a version back takes its text plus a scheme, passed to
// Parse. String returns the text. Version marshals to JSON as an object that
// names its scheme; see MarshalJSON.
type Version struct {
	text   dt.Version
	scheme Scheme
	detail SchemeDetail
}

// Parse reads v under scheme. It fails with ErrInvalidVersion joined with
// ErrNilScheme for a nil scheme, with dt.Version's own error when v is not a
// valid dt.Version, and with the scheme's error when the scheme does not
// accept v.
func Parse(v dt.Version, scheme Scheme) (ver Version, err error) {
	var detail SchemeDetail

	if scheme == nil {
		err = NewErr(ErrInvalidVersion, ErrNilScheme)
		goto end
	}
	err = v.Validate()
	if err != nil {
		err = NewErr(ErrInvalidVersion, err)
		goto end
	}
	detail, err = scheme.Parse(v)
	if err != nil {
		goto end
	}
	ver = Version{
		text:   v,
		scheme: scheme,
		detail: detail,
	}
end:
	if err != nil {
		err = WithErr(err, "version", string(v))
	}
	return ver, err
}

// String returns the version's text exactly as it was parsed, or "" for the
// zero Version.
func (v Version) String() string {
	return string(v.text)
}

// DTVersion returns the version's text as a dt.Version.
func (v Version) DTVersion() dt.Version {
	return v.text
}

// Scheme returns the version's scheme, or nil for the zero Version.
func (v Version) Scheme() Scheme {
	return v.scheme
}

// Detail returns the scheme's detail for the version, or nil for the zero
// Version. Its concrete type is the scheme's own, such as *GitDetail.
func (v Version) Detail() SchemeDetail {
	return v.detail
}

// Major returns the version's first release number, as dt.Version.Major
// reads it: a position in the text, not a promise of compatibility.
func (v Version) Major() int {
	return v.text.Major()
}

// Minor returns the version's second release number, or 0 when it has none.
func (v Version) Minor() int {
	return v.text.Minor()
}

// Patch returns the version's third release number, or 0 when it has none.
func (v Version) Patch() int {
	return v.text.Patch()
}

// IsZero reports whether v is the zero Version.
func (v Version) IsZero() bool {
	return v.scheme == nil
}

// IsPreRelease reports whether the scheme treats v as a pre-release in
// constraints. It is false for the zero Version.
func (v Version) IsPreRelease() (is bool) {
	if v.IsZero() {
		goto end
	}
	is = v.detail.IsPreRelease()
end:
	return is
}

// Compare returns -1, 0 or +1 as v orders before, the same as, or after
// other under their scheme's precedence. Two vendor builds of one git
// release compare 0, as do two SemVer versions that differ only in build
// metadata; Equal tells them apart. It fails with ErrZeroVersion when either
// is zero and with ErrSchemeMismatch when their schemes differ.
func (v Version) Compare(other Version) (c int, err error) {
	err = checkComparable(v, other)
	if err != nil {
		goto end
	}
	c = v.scheme.Compare(v.detail, other.detail)
end:
	return c, err
}

// Equal reports whether v and other have the same text and the same scheme.
// Two zero Versions are equal.
func (v Version) Equal(other Version) (equal bool) {
	if v.text != other.text {
		goto end
	}
	if v.IsZero() || other.IsZero() {
		equal = v.IsZero() && other.IsZero()
		goto end
	}
	equal = sameScheme(v.scheme, other.scheme)
end:
	return equal
}

// checkComparable returns the error Compare reports for a and b, or nil when
// both are non-zero and of the same scheme.
func checkComparable(a, b Version) (err error) {
	if a.IsZero() || b.IsZero() {
		err = NewErr(ErrZeroVersion)
		goto end
	}
	if !sameScheme(a.scheme, b.scheme) {
		err = NewErr(ErrSchemeMismatch, "scheme", a.scheme.Name(), "other_scheme", b.scheme.Name())
		goto end
	}
end:
	return err
}

// unqualified returns v without its vendor-build qualifier, parsed again
// under its scheme, or v itself when it has none.
func (v Version) unqualified() (u Version, err error) {
	var q string

	u = v
	q = v.detail.Qualifier()
	if q == "" {
		goto end
	}
	u, err = Parse(v.text[:len(v.text)-len(q)], v.scheme)
end:
	return u, err
}

// mustCompare compares two versions already known to be non-zero and of the
// same scheme.
func mustCompare(a, b Version) int {
	return a.scheme.Compare(a.detail, b.detail)
}
