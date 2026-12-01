package test

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/mikeschinkel/go-versions"
)

// TestVersionJSONShape checks the object MarshalJSON documents: the keys
// scheme, text, major, minor, patch and detail, with the doc comment's own
// example for the detail.
func TestVersionJSONShape(t *testing.T) {
	v := mustParse(t, "2.50.1 (Apple Git-155)", versions.Git{})
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal into map: %v", err)
	}
	var keys []string
	for k := range got {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	wantKeys := []string{"detail", "major", "minor", "patch", "scheme", "text"}
	if !slices.Equal(keys, wantKeys) {
		t.Errorf("keys = %q, want %q", keys, wantKeys)
	}
	want := map[string]any{
		"scheme": "git",
		"text":   "2.50.1 (Apple Git-155)",
		"major":  float64(2),
		"minor":  float64(50),
		"patch":  float64(1),
		"detail": map[string]any{
			"numbers": []any{float64(2), float64(50), float64(1)},
			"vendor":  " (Apple Git-155)",
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("JSON = %s, want %v", data, want)
	}
}

// TestVersionJSONFields checks scheme, text, major, minor and patch for
// each scheme. major, minor and patch are dt.Version's positions.
func TestVersionJSONFields(t *testing.T) {
	tests := []struct {
		scheme              versions.Scheme
		text                string
		major, minor, patch int
	}{
		{scheme: versions.Git{}, text: "2.46.0.rc0", major: 2, minor: 46, patch: 0},
		{scheme: versions.Git{}, text: "1.8.5.6", major: 1, minor: 8, patch: 5},
		{scheme: versions.SemVer{}, text: "1.2.3-beta.1+build.5", major: 1, minor: 2, patch: 3},
		{scheme: versions.SemVer{}, text: "v10.20.30", major: 10, minor: 20, patch: 30},
		{scheme: versions.PEP440{}, text: "3.8", major: 3, minor: 8, patch: 0},
		{scheme: versions.PEP440{}, text: "1!2.0.post1+ubuntu.1", major: 2, minor: 0, patch: 0},
	}
	for _, tc := range tests {
		t.Run(tc.scheme.Name()+" "+tc.text, func(t *testing.T) {
			data, err := json.Marshal(mustParse(t, tc.text, tc.scheme))
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			var got struct {
				Scheme string `json:"scheme"`
				Text   string `json:"text"`
				Major  int    `json:"major"`
				Minor  int    `json:"minor"`
				Patch  int    `json:"patch"`
			}
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			if got.Scheme != tc.scheme.Name() || got.Text != tc.text ||
				got.Major != tc.major || got.Minor != tc.minor || got.Patch != tc.patch {
				t.Errorf("JSON = %s, want scheme %q text %q %d.%d.%d",
					data, tc.scheme.Name(), tc.text, tc.major, tc.minor, tc.patch)
			}
		})
	}
}

// jsonRoundTripVersions holds versions of every scheme, with every kind of
// detail each scheme has.
var jsonRoundTripVersions = []struct {
	scheme versions.Scheme
	text   string
}{
	{scheme: versions.Git{}, text: "2.46.0"},
	{scheme: versions.Git{}, text: "2.46.0.rc0"},
	{scheme: versions.Git{}, text: "2.46.0-rc1"},
	{scheme: versions.Git{}, text: "2.46.0.12.gabc1234"},
	{scheme: versions.Git{}, text: "2.46.0.rc0.3.gdeadbee.dirty"},
	{scheme: versions.Git{}, text: "2.45.1.windows.1"},
	{scheme: versions.Git{}, text: "2.50.1 (Apple Git-155)"},
	{scheme: versions.Git{}, text: "1.8.5.6"},
	{scheme: versions.Git{}, text: "v2.46"},
	{scheme: versions.SemVer{}, text: "1.2.3"},
	{scheme: versions.SemVer{}, text: "v1.2.3"},
	{scheme: versions.SemVer{}, text: "1.0.0-alpha.1"},
	{scheme: versions.SemVer{}, text: "1.0.0-beta+exp.sha.5114f85"},
	{scheme: versions.SemVer{}, text: "1.0.0+20130313144700"},
	{scheme: versions.PEP440{}, text: "1.0"},
	{scheme: versions.PEP440{}, text: "1!2.0"},
	{scheme: versions.PEP440{}, text: "1.0a1"},
	{scheme: versions.PEP440{}, text: "1.0RC1"},
	{scheme: versions.PEP440{}, text: "1.0.post1"},
	{scheme: versions.PEP440{}, text: "1.0-1"},
	{scheme: versions.PEP440{}, text: "1.0.dev3"},
	{scheme: versions.PEP440{}, text: "1.0b2.post345.dev456"},
	{scheme: versions.PEP440{}, text: "1.0+ubuntu.1"},
	{scheme: versions.PEP440{}, text: "01.2"},
}

// TestVersionJSONRoundTrip checks that a Version reads back from its JSON
// with the same text, scheme and order, alone and nested in a struct.
func TestVersionJSONRoundTrip(t *testing.T) {
	type holder struct {
		Name    string             `json:"name"`
		Version versions.Version   `json:"version"`
		Pointer *versions.Version  `json:"pointer"`
		List    []versions.Version `json:"list"`
	}
	for _, tc := range jsonRoundTripVersions {
		t.Run(tc.scheme.Name()+" "+tc.text, func(t *testing.T) {
			v := mustParse(t, tc.text, tc.scheme)

			data, err := json.Marshal(v)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			var back versions.Version
			if err := json.Unmarshal(data, &back); err != nil {
				t.Fatalf("Unmarshal(%s): %v", data, err)
			}
			if !back.Equal(v) {
				t.Errorf("round trip = %q (%v), want %q (%s)", back, back.Scheme(), v, tc.scheme.Name())
			}
			if c := mustCompare(t, back, v); c != 0 {
				t.Errorf("Compare(round trip, original) = %d, want 0", c)
			}

			in := holder{Name: "x", Version: v, Pointer: &v, List: []versions.Version{v, v}}
			data, err = json.Marshal(in)
			if err != nil {
				t.Fatalf("Marshal holder: %v", err)
			}
			var out holder
			if err := json.Unmarshal(data, &out); err != nil {
				t.Fatalf("Unmarshal holder(%s): %v", data, err)
			}
			if out.Name != "x" || !out.Version.Equal(v) || out.Pointer == nil || !out.Pointer.Equal(v) ||
				len(out.List) != 2 || !out.List[0].Equal(v) || !out.List[1].Equal(v) {
				t.Errorf("holder round trip = %+v from %s", out, data)
			}
		})
	}
}

// TestVersionJSONZero checks that the zero Version marshals to null and
// that null decodes to the zero Version.
func TestVersionJSONZero(t *testing.T) {
	data, err := json.Marshal(versions.Version{})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(data) != "null" {
		t.Errorf("Marshal(zero) = %s, want null", data)
	}

	type holder struct {
		Version versions.Version `json:"version"`
	}
	data, err = json.Marshal(holder{})
	if err != nil {
		t.Fatalf("Marshal holder: %v", err)
	}
	if string(data) != `{"version":null}` {
		t.Errorf("Marshal(holder{}) = %s, want {\"version\":null}", data)
	}

	v := mustParse(t, "2.46.0", versions.Git{})
	if err := v.UnmarshalJSON([]byte("null")); err != nil {
		t.Fatalf("UnmarshalJSON(null): %v", err)
	}
	if !v.IsZero() {
		t.Errorf("UnmarshalJSON(null) left %q, want the zero Version", v)
	}

	h := holder{Version: mustParse(t, "2.46.0", versions.Git{})}
	if err := json.Unmarshal([]byte(`{"version":null}`), &h); err != nil {
		t.Fatalf("Unmarshal holder: %v", err)
	}
	if !h.Version.IsZero() {
		t.Errorf("Unmarshal null field left %q, want the zero Version", h.Version)
	}
}

// TestVersionJSONSchemeAndTextOnly checks that the derived fields may be
// left out.
func TestVersionJSONSchemeAndTextOnly(t *testing.T) {
	tests := []struct {
		data   string
		scheme versions.Scheme
		text   string
	}{
		{data: `{"scheme":"semver","text":"1.2.3-rc.1"}`, scheme: versions.SemVer{}, text: "1.2.3-rc.1"},
		{data: `{"scheme":"git","text":"2.50.1 (Apple Git-155)"}`, scheme: versions.Git{}, text: "2.50.1 (Apple Git-155)"},
		{data: `{"text":"1.0.post1","scheme":"pep440"}`, scheme: versions.PEP440{}, text: "1.0.post1"},
		{data: `{"scheme":"git","text":"2.46.0","major":2}`, scheme: versions.Git{}, text: "2.46.0"},
	}
	for _, tc := range tests {
		t.Run(tc.data, func(t *testing.T) {
			var v versions.Version
			if err := json.Unmarshal([]byte(tc.data), &v); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			if !v.Equal(mustParse(t, tc.text, tc.scheme)) {
				t.Errorf("Unmarshal = %q under %v, want %q under %s", v, v.Scheme(), tc.text, tc.scheme.Name())
			}
		})
	}
}

// TestVersionJSONErrors checks the refusals UnmarshalJSON documents. Every
// refusal carries ErrInvalidJSON.
func TestVersionJSONErrors(t *testing.T) {
	tests := []struct {
		name string
		data string
		also error
	}{
		{name: "MajorMismatch", data: `{"scheme":"semver","text":"1.2.3","major":2}`, also: versions.ErrFieldMismatch},
		{name: "MinorMismatch", data: `{"scheme":"semver","text":"1.2.3","minor":0}`, also: versions.ErrFieldMismatch},
		{name: "PatchMismatch", data: `{"scheme":"git","text":"2.46.0","patch":1}`, also: versions.ErrFieldMismatch},
		{name: "DetailMismatch", data: `{"scheme":"git","text":"2.46.0","detail":{"numbers":[2,46,1]}}`, also: versions.ErrFieldMismatch},
		{name: "DetailMissingVendor", data: `{"scheme":"git","text":"2.50.1 (Apple Git-155)","detail":{"numbers":[2,50,1]}}`, also: versions.ErrFieldMismatch},
		{name: "DetailOfAnotherScheme", data: `{"scheme":"semver","text":"1.0.0-rc.1","detail":{"numbers":[1,0,0]}}`, also: versions.ErrFieldMismatch},
		{name: "UnknownScheme", data: `{"scheme":"debian","text":"1:2.30-1"}`, also: versions.ErrUnknownScheme},
		{name: "MissingScheme", data: `{"text":"1.2.3"}`, also: versions.ErrUnknownScheme},
		{name: "SchemeCase", data: `{"scheme":"Git","text":"2.46.0"}`, also: versions.ErrUnknownScheme},
		{name: "TextInvalidForScheme", data: `{"scheme":"semver","text":"1.2"}`, also: versions.ErrInvalidVersion},
		{name: "TextNotAVersion", data: `{"scheme":"git","text":"latest"}`, also: versions.ErrInvalidVersion},
		{name: "MissingText", data: `{"scheme":"git"}`},
		{name: "NotAnObject", data: `"2.46.0"`},
		{name: "MajorNotANumber", data: `{"scheme":"git","text":"2.46.0","major":"2"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var v versions.Version
			err := json.Unmarshal([]byte(tc.data), &v)
			if err == nil {
				t.Fatalf("Unmarshal(%s) = %q, want an error", tc.data, v)
			}
			if !errors.Is(err, versions.ErrInvalidJSON) {
				t.Errorf("error %v is not ErrInvalidJSON", err)
			}
			if tc.also != nil && !errors.Is(err, tc.also) {
				t.Errorf("error %v is not %v", err, tc.also)
			}
		})
	}
}

// TestConstraintJSONRoundTrip checks that a Constraint marshals to
// {"scheme","text"} and reads back as the same constraint.
func TestConstraintJSONRoundTrip(t *testing.T) {
	tests := []struct {
		scheme     versions.Scheme
		constraint string
		want       string
		// probe is a version the constraint matches, and miss one it does
		// not, both under scheme, to show the decoded constraint works.
		probe, miss string
	}{
		{
			scheme: versions.Git{}, constraint: ">=2.45.0",
			want:  `{"scheme":"git","text":">=2.45.0"}`,
			probe: "2.46.0", miss: "2.44.0",
		},
		{
			scheme: versions.Git{}, constraint: "2.50.1 (Apple Git-155)",
			want:  `{"scheme":"git","text":"2.50.1 (Apple Git-155)"}`,
			probe: "2.50.1 (Apple Git-155)", miss: "2.50.1",
		},
		{
			scheme: versions.SemVer{}, constraint: "npm:^1.2.0",
			want:  `{"scheme":"semver","text":"npm:^1.2.0"}`,
			probe: "1.9.0", miss: "2.0.0",
		},
		{
			scheme: versions.PEP440{}, constraint: "pep440:~=3.8",
			want:  `{"scheme":"pep440","text":"pep440:~=3.8"}`,
			probe: "3.12", miss: "4.0",
		},
		{
			scheme: versions.PEP440{}, constraint: ">=3.8, <4 || 2.7.*",
			want:  `{"scheme":"pep440","text":">=3.8, <4 || 2.7.*"}`,
			probe: "2.7.18", miss: "3.0",
		},
	}
	for _, tc := range tests {
		t.Run(tc.constraint, func(t *testing.T) {
			c := mustConstraint(t, tc.constraint, tc.scheme, nil)
			data, err := json.Marshal(c)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			if !jsonEqual(t, data, []byte(tc.want)) {
				t.Errorf("Marshal = %s, want %s", data, tc.want)
			}
			var back versions.Constraint
			if err := json.Unmarshal(data, &back); err != nil {
				t.Fatalf("Unmarshal(%s): %v", data, err)
			}
			if back.String() != tc.constraint || back.Scheme().Name() != tc.scheme.Name() {
				t.Errorf("round trip = %q under %v, want %q under %s", back, back.Scheme(), tc.constraint, tc.scheme.Name())
			}
			ok, err := back.Match(mustParse(t, tc.probe, tc.scheme))
			if err != nil || !ok {
				t.Errorf("round trip Match(%q) = %v, %v, want true", tc.probe, ok, err)
			}
			ok, err = back.Match(mustParse(t, tc.miss, tc.scheme))
			if err != nil || ok {
				t.Errorf("round trip Match(%q) = %v, %v, want false", tc.miss, ok, err)
			}
		})
	}
}

// TestConstraintJSONZeroAndErrors checks the zero Constraint and refusals.
func TestConstraintJSONZeroAndErrors(t *testing.T) {
	data, err := json.Marshal(versions.Constraint{})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(data) != "null" {
		t.Errorf("Marshal(zero) = %s, want null", data)
	}
	c := mustConstraint(t, ">=2.45.0", versions.Git{}, nil)
	if err := c.UnmarshalJSON([]byte("null")); err != nil {
		t.Fatalf("UnmarshalJSON(null): %v", err)
	}
	if !c.IsZero() {
		t.Errorf("UnmarshalJSON(null) left %q, want the zero Constraint", c)
	}

	tests := []struct {
		name string
		data string
		also error
	}{
		{name: "UnknownScheme", data: `{"scheme":"nope","text":">=1.0"}`, also: versions.ErrUnknownScheme},
		{name: "InvalidText", data: `{"scheme":"git","text":">=2.45"}`, also: versions.ErrInvalidConstraint},
		{name: "PrefixOfAnotherScheme", data: `{"scheme":"git","text":"npm:^1.0.0"}`, also: versions.ErrSchemeMismatch},
		{name: "EmptyText", data: `{"scheme":"git","text":""}`, also: versions.ErrInvalidConstraint},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var c versions.Constraint
			err := json.Unmarshal([]byte(tc.data), &c)
			if !errors.Is(err, versions.ErrInvalidJSON) {
				t.Errorf("error %v is not ErrInvalidJSON", err)
			}
			if !errors.Is(err, tc.also) {
				t.Errorf("error %v is not %v", err, tc.also)
			}
		})
	}
}

// jsonEqual reports whether a and b hold the same JSON value.
func jsonEqual(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatalf("Unmarshal(%s): %v", a, err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatalf("Unmarshal(%s): %v", b, err)
	}
	return reflect.DeepEqual(x, y)
}
