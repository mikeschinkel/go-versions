package test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/mikeschinkel/go-versions"
)

// fakeScheme is a test double: git's rules under another name.
type fakeScheme struct{ versions.Git }

func (fakeScheme) Name() string { return "fake" }

// TestSetDefaultSchemeRegistry checks that a replaced default scheme
// registry is what JSON decoding uses, and that the returned registry
// restores the original. It must not run in parallel: the default is
// process-wide.
func TestSetDefaultSchemeRegistry(t *testing.T) {
	fake := versions.NewSchemeRegistry()
	fake.Register(fakeScheme{})
	prev := versions.SetDefaultSchemeRegistry(fake)
	t.Cleanup(func() { versions.SetDefaultSchemeRegistry(prev) })

	if versions.DefaultSchemeRegistry() != fake {
		t.Fatal("DefaultSchemeRegistry() is not the registry just set")
	}
	var v versions.Version
	err := json.Unmarshal([]byte(`{"scheme":"fake","text":"2.45.0"}`), &v)
	if err != nil {
		t.Fatalf("decoding a fake-scheme version: %v", err)
	}
	if v.Scheme().Name() != "fake" {
		t.Errorf("scheme = %q; want fake", v.Scheme().Name())
	}
	err = json.Unmarshal([]byte(`{"scheme":"git","text":"2.45.0"}`), &v)
	if !errors.Is(err, versions.ErrUnknownScheme) {
		t.Errorf("git under the fake registry: error = %v; want ErrUnknownScheme", err)
	}

	versions.SetDefaultSchemeRegistry(prev)
	_, ok := versions.DefaultSchemeRegistry().Lookup("git")
	if !ok {
		t.Error("restoring the previous registry did not bring git back")
	}
}

// TestSetDefaultSchemeRegistryNilRestoresBuiltin checks that nil restores
// the built-in registry.
func TestSetDefaultSchemeRegistryNilRestoresBuiltin(t *testing.T) {
	prev := versions.SetDefaultSchemeRegistry(versions.NewSchemeRegistry())
	t.Cleanup(func() { versions.SetDefaultSchemeRegistry(prev) })

	versions.SetDefaultSchemeRegistry(nil)
	for _, name := range []string{"git", "semver", "pep440"} {
		_, ok := versions.DefaultSchemeRegistry().Lookup(name)
		if !ok {
			t.Errorf("built-in scheme %q missing after SetDefaultSchemeRegistry(nil)", name)
		}
	}
}

// TestSetDefaultSyntaxRegistry checks that ParseConstraint and Constraint's
// JSON decoding use a replaced default syntax registry, and that nil
// restores the built-in one.
func TestSetDefaultSyntaxRegistry(t *testing.T) {
	fake := versions.NewSyntaxRegistry()
	fake.Register(versions.NewDefaultSyntax("mygit", versions.Git{}))
	prev := versions.SetDefaultSyntaxRegistry(fake)
	t.Cleanup(func() { versions.SetDefaultSyntaxRegistry(prev) })

	_, err := versions.ParseConstraint("mygit:>=2.45.0", versions.Git{}, nil)
	if err != nil {
		t.Errorf("mygit: under the fake registry: %v", err)
	}
	_, err = versions.ParseConstraint("npm:^1.0.0", versions.SemVer{}, nil)
	if !errors.Is(err, versions.ErrUnknownSyntax) {
		t.Errorf("npm: under the fake registry: error = %v; want ErrUnknownSyntax", err)
	}
	var c versions.Constraint
	err = json.Unmarshal([]byte(`{"scheme":"git","text":"mygit:>=2.45.0"}`), &c)
	if err != nil {
		t.Errorf("decoding a mygit: constraint: %v", err)
	}

	versions.SetDefaultSyntaxRegistry(nil)
	_, err = versions.ParseConstraint("npm:^1.0.0", versions.SemVer{}, nil)
	if err != nil {
		t.Errorf("npm: after SetDefaultSyntaxRegistry(nil): %v", err)
	}
}
