package test

import (
	"testing"

	"github.com/mikeschinkel/go-versions"
)

func TestVersionAccessors(t *testing.T) {
	v := mustParse(t, "2.46.0.rc1", versions.Git{})
	if got := v.DTVersion(); string(got) != "2.46.0.rc1" {
		t.Errorf("DTVersion() = %q; want %q", got, "2.46.0.rc1")
	}
	d, ok := v.Detail().(*versions.GitDetail)
	if !ok {
		t.Fatalf("Detail() type = %T; want *versions.GitDetail", v.Detail())
	}
	if d.RC == nil || *d.RC != 1 {
		t.Errorf("Detail().RC = %v; want 1", d.RC)
	}
	if !v.IsPreRelease() {
		t.Error("IsPreRelease() = false; want true for a release candidate")
	}

	var zero versions.Version
	if zero.Detail() != nil || zero.Scheme() != nil || zero.DTVersion() != "" {
		t.Error("zero Version accessors should return zero values")
	}
	if zero.IsPreRelease() {
		t.Error("zero Version IsPreRelease() = true; want false")
	}
}
