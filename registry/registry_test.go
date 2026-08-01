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

func TestResolveNginxMinor(t *testing.T) {
	reg := Default()
	exact, info, err := reg.ResolveNginx("1.30")
	if err != nil {
		t.Fatalf("ResolveNginx returned error: %v", err)
	}
	if exact != "1.30.3" {
		t.Fatalf("exact = %q, want 1.30.3", exact)
	}
	if info == nil || info.SHA256 == "" {
		t.Fatalf("missing build info: %#v", info)
	}
}

func TestResolveMySQLMajor(t *testing.T) {
	reg := Default()
	exact, info, err := reg.ResolveMySQL("8")
	if err != nil {
		t.Fatalf("ResolveMySQL returned error: %v", err)
	}
	if exact != "8.4.10" {
		t.Fatalf("exact = %q, want 8.4.10", exact)
	}
	if info == nil || info.MD5 == "" {
		t.Fatalf("missing build info: %#v", info)
	}
}
