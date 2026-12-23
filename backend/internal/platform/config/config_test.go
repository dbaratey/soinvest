package config

import (
	"strings"
	"testing"
)

func clearConfig(t *testing.T) {
	t.Helper()
	for _, key := range []string{"DATABASE_URL", "HTTP_ADDR", "JWT_SECRET", "MIGRATIONS_PATH", "DADATA_API_KEY", "UPLOAD_DIR", "SEED_DEMO_USERS"} {
		t.Setenv(key, "")
	}
}

func TestSafeStartupDefaults(t *testing.T) {
	clearConfig(t)
	t.Setenv("JWT_SECRET", strings.Repeat("x", 32))
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.SeedDemoUsers {
		t.Fatal("demo users must be opt-in")
	}
	if c.HTTPAddr != "127.0.0.1:8093" {
		t.Fatalf("API should bind to loopback by default: %s", c.HTTPAddr)
	}
	if !strings.Contains(c.DatabaseURL, "localhost:55432/") {
		t.Fatal("default database port must match local compose")
	}
}

func TestRejectsMissingAndExampleSecrets(t *testing.T) {
	clearConfig(t)
	for _, secret := range []string{"", "dev-secret-change-me", "short"} {
		t.Setenv("JWT_SECRET", secret)
		if _, err := Load(); err == nil {
			t.Fatal("missing or short secret was accepted")
		}
	}
}

func TestDemoSeedingRequiresExplicitFlag(t *testing.T) {
	clearConfig(t)
	t.Setenv("JWT_SECRET", strings.Repeat("x", 32))
	t.Setenv("SEED_DEMO_USERS", "true")
	c, err := Load()
	if err != nil || !c.SeedDemoUsers {
		t.Fatalf("explicit demo flag not respected: %v", err)
	}
	t.Setenv("SEED_DEMO_USERS", "invalid")
	if _, err := Load(); err == nil {
		t.Fatal("invalid flag was accepted")
	}
}
