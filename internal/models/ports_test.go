package models

import (
	"reflect"
	"testing"
)

func TestParsePorts(t *testing.T) {
	tests := []struct {
		spec string
		want []int
	}{
		{"443", []int{443}},
		{"22,80,443", []int{22, 80, 443}},
		{"1000-1003", []int{1000, 1001, 1002, 1003}},
		{"80, 22 , 8000-8002", []int{22, 80, 8000, 8001, 8002}},
		{"443,443,443", []int{443}},
		{"65535", []int{65535}},
		{"7-7", []int{7}},
	}
	for _, tc := range tests {
		got, err := ParsePorts(tc.spec)
		if err != nil {
			t.Errorf("ParsePorts(%q) returned error: %v", tc.spec, err)
			continue
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("ParsePorts(%q) = %v, want %v", tc.spec, got, tc.want)
		}
	}
}

func TestParsePortsErrors(t *testing.T) {
	for _, spec := range []string{"", "   ", "0", "65536", "abc", "80,", "10-", "-10", "100-50", "1-65535", "10.0.0.5"} {
		if got, err := ParsePorts(spec); err == nil {
			t.Errorf("ParsePorts(%q) = %v, want error", spec, got)
		}
	}
}

func TestScanTargetLabel(t *testing.T) {
	v4 := ScanTarget{Host: "10.0.0.5", Port: 443}
	if got := v4.Label(false); got != "10.0.0.5" {
		t.Errorf("Label(false) = %q", got)
	}
	if got := v4.Label(true); got != "10.0.0.5:443" {
		t.Errorf("Label(true) = %q", got)
	}
	v6 := ScanTarget{Host: "2001:db8::1", Port: 443}
	if got := v6.Addr(); got != "[2001:db8::1]:443" {
		t.Errorf("Addr() = %q", got)
	}
}

func TestValidateClampsConcurrency(t *testing.T) {
	cfg := ScanConfig{TargetArgs: []string{"10.0.0.1"}, Ports: []int{80}, Timeout: 1, Concurrency: 5000}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error: %v", err)
	}
	if cfg.Concurrency != 1000 {
		t.Errorf("Concurrency = %d, want 1000", cfg.Concurrency)
	}
}
