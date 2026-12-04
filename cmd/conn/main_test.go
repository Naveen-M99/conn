package main

import (
	"reflect"
	"testing"
)

func TestReorderArgs(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{"flags first", []string{"-o", ".", "ips.txt", "443"}, []string{"-o", ".", "ips.txt", "443"}},
		{"flags last", []string{"ips.txt", "443", "-o", "."}, []string{"-o", ".", "ips.txt", "443"}},
		{"flags around", []string{"-q", "10.0.0.1", "-t", "5", "22,80"}, []string{"-q", "-t", "5", "10.0.0.1", "22,80"}},
		{"equals form", []string{"10.0.0.1", "--output=.", "443"}, []string{"--output=.", "10.0.0.1", "443"}},
		{"double dash", []string{"-q", "--", "-weird-host", "443"}, []string{"-q", "-weird-host", "443"}},
		{"bare", []string{"10.0.0.1", "443"}, []string{"10.0.0.1", "443"}},
	}
	for _, tc := range tests {
		if got := reorderArgs(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: reorderArgs(%v) = %v, want %v", tc.name, tc.in, got, tc.want)
		}
	}
}

func TestRunUsageErrors(t *testing.T) {
	if code := run([]string{"ips.txt"}); code != exitUsage {
		t.Errorf("missing port: exit %d, want %d", code, exitUsage)
	}
	if code := run([]string{"10.0.0.1", "notaport"}); code != exitUsage {
		t.Errorf("bad port: exit %d, want %d", code, exitUsage)
	}
	if code := run([]string{"-version"}); code != exitOK {
		t.Errorf("-version: exit %d, want %d", code, exitOK)
	}
	if code := run([]string{"-h"}); code != exitOK {
		t.Errorf("-h: exit %d, want %d", code, exitOK)
	}
}
