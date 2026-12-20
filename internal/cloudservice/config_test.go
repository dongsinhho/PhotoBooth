package cloudservice

import "testing"

func TestLoadConfigRequiresPostgresURL(t *testing.T) {
	_, err := LoadConfig(func(string) (string, bool) { return "", false })
	if err == nil {
		t.Fatal("expected missing database URL to fail")
	}
}

func TestLoadConfigDefaultsToLoopback(t *testing.T) {
	cfg, err := LoadConfig(func(key string) (string, bool) {
		if key == "PHOTOBOOTH_CLOUD_DATABASE_URL" {
			return "postgres://user:secret@localhost:5432/photobooth?sslmode=disable", true
		}
		return "", false
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != "127.0.0.1:8081" {
		t.Fatalf("unexpected listen address: %q", cfg.ListenAddr)
	}
}

func TestLoadConfigRejectsNonPostgresURL(t *testing.T) {
	_, err := LoadConfig(func(key string) (string, bool) {
		if key == "PHOTOBOOTH_CLOUD_DATABASE_URL" {
			return "sqlite:///tmp/cloud.db", true
		}
		return "", false
	})
	if err == nil {
		t.Fatal("expected non-Postgres URL to fail")
	}
}

func TestLoadConfigRejectsInvalidListenAddress(t *testing.T) {
	_, err := LoadConfig(func(key string) (string, bool) {
		switch key {
		case "PHOTOBOOTH_CLOUD_DATABASE_URL":
			return "postgres://localhost/db", true
		case "PHOTOBOOTH_CLOUD_LISTEN_ADDR":
			return "not-an-address", true
		default:
			return "", false
		}
	})
	if err == nil {
		t.Fatal("expected invalid listen address to fail")
	}
}

func TestLoadConfigRejectsWeakSetupToken(t *testing.T) {
	_, err := LoadConfig(func(key string) (string, bool) {
		switch key {
		case "PHOTOBOOTH_CLOUD_DATABASE_URL":
			return "postgres://localhost/db", true
		case "PHOTOBOOTH_CLOUD_SETUP_TOKEN":
			return "weak", true
		default:
			return "", false
		}
	})
	if err == nil {
		t.Fatal("expected weak setup token to fail")
	}
}

func TestLoadConfigRejectsWeakProvisioningToken(t *testing.T) {
	_, err := LoadConfig(func(key string) (string, bool) {
		switch key {
		case "PHOTOBOOTH_CLOUD_DATABASE_URL":
			return "postgres://localhost/db", true
		case "PHOTOBOOTH_CLOUD_PROVISIONING_TOKEN":
			return "weak", true
		default:
			return "", false
		}
	})
	if err == nil {
		t.Fatal("expected weak provisioning token to fail")
	}
}
