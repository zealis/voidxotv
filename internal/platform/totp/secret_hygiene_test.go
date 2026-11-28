package totp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNoAdminSecretProbeFile(t *testing.T) {
	path := filepath.Join("..", "..", "..", "internal", "platform", "totp", "probe_test.go")
	if _, err := os.Stat(path); err == nil {
		t.Fatal("admin TOTP probe file must not be committed")
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
