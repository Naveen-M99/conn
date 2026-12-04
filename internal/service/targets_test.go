package service

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestResolveTargetsMixed(t *testing.T) {
	list := writeFile(t, "ips.txt", "# comment\n10.0.0.1\n\n10.0.0.2 web01\n10.0.0.1\n")

	got, err := ResolveTargets([]string{"172.22.123.22", list, "db.corp.local"})
	if err != nil {
		t.Fatalf("ResolveTargets error: %v", err)
	}
	want := []string{"172.22.123.22", "10.0.0.1", "10.0.0.2", "db.corp.local"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestResolveTargetsMissingFile(t *testing.T) {
	if _, err := ResolveTargets([]string{"nope.txt"}); err == nil {
		t.Fatal("expected an error for a missing .txt target")
	}
	if _, err := ResolveTargets([]string{"./missing"}); err == nil {
		t.Fatal("expected an error for a missing path target")
	}
}

func TestResolveTargetsRejectsJunk(t *testing.T) {
	if _, err := ResolveTargets([]string{"not a host"}); err == nil {
		t.Fatal("expected an error for an invalid hostname")
	}
}

func TestResolveTargetsIPv6(t *testing.T) {
	got, err := ResolveTargets([]string{"2001:db8::1"})
	if err != nil {
		t.Fatalf("ResolveTargets error: %v", err)
	}
	if !reflect.DeepEqual(got, []string{"2001:db8::1"}) {
		t.Errorf("got %v", got)
	}
}
