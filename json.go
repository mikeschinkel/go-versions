package versions

import (
	"bytes"
	"encoding/json"
	"reflect"

	"github.com/mikeschinkel/go-dt"
)

// versionJSON is a Version's JSON form. On input, Major, Minor, Patch and
// Detail are optional; any present must agree with Text.
type versionJSON struct {
	Scheme string          `json:"scheme"`
	Text   string          `json:"text"`
	Major  *int            `json:"major,omitempty"`
	Minor  *int            `json:"minor,omitempty"`
	Patch  *int            `json:"patch,omitempty"`
	Detail json.RawMessage `json:"detail,omitempty"`
}

// constraintJSON is a Constraint's JSON form.
type constraintJSON struct {
	Scheme string `json:"scheme"`
	Text   string `json:"text"`
}

// jsonNull is the JSON literal a zero Version or Constraint marshals to.
var jsonNull = []byte("null")

// MarshalJSON writes v as an object that names its scheme, so it reads back
// with no other information:
//
//	{"scheme":"git","text":"2.50.1 (Apple Git-155)","major":2,"minor":50,
//	 "patch":1,"detail":{"numbers":[2,50,1],"vendor":" (Apple Git-155)"}}
//
// "text" is the version as written; "major", "minor" and "patch" are
// dt.Version's positions; "detail" is the scheme's detail, whose shape the
// scheme defines. The zero Version marshals to null.
func (v Version) MarshalJSON() (data []byte, err error) {
	var detail []byte
	var major, minor, patch int

	if v.IsZero() {
		data = jsonNull
		goto end
	}
	detail, err = json.Marshal(v.detail)
	if err != nil {
		err = NewErr(ErrInvalidJSON, err)
		goto end
	}
	major, minor, patch = v.Major(), v.Minor(), v.Patch()
	data, err = json.Marshal(versionJSON{
		Scheme: v.scheme.Name(),
		Text:   v.String(),
		Major:  &major,
		Minor:  &minor,
		Patch:  &patch,
		Detail: detail,
	})
	if err != nil {
		err = NewErr(ErrInvalidJSON, err)
	}
end:
	return data, err
}

// UnmarshalJSON reads the object MarshalJSON writes. It finds the scheme by
// name in DefaultSchemeRegistry, failing with ErrUnknownScheme for a name it
// does not hold, and parses "text" under it. "major", "minor", "patch" and
// "detail" may be left out, but any present must agree with "text", or it
// fails with ErrFieldMismatch. null decodes to the zero Version.
func (v *Version) UnmarshalJSON(data []byte) (err error) {
	var vj versionJSON
	var scheme Scheme
	var parsed Version

	if bytes.Equal(bytes.TrimSpace(data), jsonNull) {
		*v = Version{}
		goto end
	}
	err = json.Unmarshal(data, &vj)
	if err != nil {
		err = NewErr(ErrInvalidJSON, err)
		goto end
	}
	scheme, err = lookupScheme(vj.Scheme)
	if err != nil {
		goto end
	}
	parsed, err = parseJSONText(vj.Text, scheme)
	if err != nil {
		goto end
	}
	err = vj.checkAgainst(parsed)
	if err != nil {
		goto end
	}
	*v = parsed
end:
	return err
}

// lookupScheme finds name in DefaultSchemeRegistry.
func lookupScheme(name string) (scheme Scheme, err error) {
	var ok bool

	scheme, ok = DefaultSchemeRegistry().Lookup(name)
	if !ok {
		err = NewErr(ErrInvalidJSON, ErrUnknownScheme, "scheme", name)
	}
	return scheme, err
}

// parseJSONText parses a JSON "text" field as a version under scheme.
func parseJSONText(text string, scheme Scheme) (v Version, err error) {
	var dv dt.Version

	dv, err = dt.ParseVersion(text, nil)
	if err != nil {
		err = NewErr(ErrInvalidJSON, ErrInvalidVersion, err)
		goto end
	}
	v, err = Parse(dv, scheme)
	if err != nil {
		err = NewErr(ErrInvalidJSON, err)
	}
end:
	return v, err
}

// checkAgainst fails with ErrFieldMismatch when a derived field of vj is
// present and disagrees with v, the version parsed from vj's text.
func (vj versionJSON) checkAgainst(v Version) (err error) {
	switch {
	case vj.Major != nil && *vj.Major != v.Major():
		err = NewErr(ErrInvalidJSON, ErrFieldMismatch, "field", "major")
	case vj.Minor != nil && *vj.Minor != v.Minor():
		err = NewErr(ErrInvalidJSON, ErrFieldMismatch, "field", "minor")
	case vj.Patch != nil && *vj.Patch != v.Patch():
		err = NewErr(ErrInvalidJSON, ErrFieldMismatch, "field", "patch")
	case len(vj.Detail) > 0 && !sameJSON(vj.Detail, v.detail):
		err = NewErr(ErrInvalidJSON, ErrFieldMismatch, "field", "detail")
	}
	return err
}

// sameJSON reports whether raw holds the same JSON value as detail
// marshals to, ignoring formatting and key order.
func sameJSON(raw json.RawMessage, detail SchemeDetail) (same bool) {
	var want []byte
	var got, wanted any
	var err error

	want, err = json.Marshal(detail)
	if err != nil {
		goto end
	}
	err = json.Unmarshal(raw, &got)
	if err != nil {
		goto end
	}
	err = json.Unmarshal(want, &wanted)
	if err != nil {
		goto end
	}
	same = reflect.DeepEqual(got, wanted)
end:
	return same
}

// MarshalJSON writes c as {"scheme":"git","text":">=2.45.0"}, so an
// unprefixed constraint reads back under the same scheme. The zero
// Constraint marshals to null.
func (c Constraint) MarshalJSON() (data []byte, err error) {
	if c.IsZero() {
		data = jsonNull
		goto end
	}
	data, err = json.Marshal(constraintJSON{Scheme: c.scheme.Name(), Text: c.text})
	if err != nil {
		err = NewErr(ErrInvalidJSON, err)
	}
end:
	return data, err
}

// UnmarshalJSON reads the object MarshalJSON writes, finding the scheme in
// DefaultSchemeRegistry and any prefixed syntax in DefaultSyntaxRegistry.
// null decodes to the zero Constraint.
func (c *Constraint) UnmarshalJSON(data []byte) (err error) {
	var cj constraintJSON
	var scheme Scheme
	var parsed Constraint

	if bytes.Equal(bytes.TrimSpace(data), jsonNull) {
		*c = Constraint{}
		goto end
	}
	err = json.Unmarshal(data, &cj)
	if err != nil {
		err = NewErr(ErrInvalidJSON, err)
		goto end
	}
	scheme, err = lookupScheme(cj.Scheme)
	if err != nil {
		goto end
	}
	parsed, err = ParseConstraint(cj.Text, scheme, nil)
	if err != nil {
		err = NewErr(ErrInvalidJSON, err)
		goto end
	}
	*c = parsed
end:
	return err
}
