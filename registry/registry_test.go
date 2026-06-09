package registry

import "testing"

func TestResolvePHPMinor(t *testing.T) {
	reg := Default()
	exact, info, err := reg.ResolvePHP("8.3")
	if err != nil {
		t.Fatalf("ResolvePHP returned error: %v", err)
	}
	if exact != "8.3.31" {
		t.Fatalf("exact = %q, want 8.3.31", exact)
	}
	if info == nil || info.SHA256 == "" {
		t.Fatalf("missing build info: %#v", info)
	}
}

func TestResolvePHPExact(t *testing.T) {
	reg := Default()
	exact, _, err := reg.ResolvePHP("8.4.22")
	if err != nil {
		t.Fatalf("ResolvePHP returned error: %v", err)
	}
	if exact != "8.4.22" {
		t.Fatalf("exact = %q, want 8.4.22", exact)
	}
}

func TestResolvePHPUnknown(t *testing.T) {
	reg := Default()
	_, _, err := reg.ResolvePHP("8.9")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
