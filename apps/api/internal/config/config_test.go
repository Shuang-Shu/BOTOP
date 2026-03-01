package config

import (
	"os"
	"testing"
)

func TestDefaultSQLitePathFromRepoRoot(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd failed: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(cwd)
	})

	if err := os.Chdir("../../../.."); err != nil {
		t.Fatalf("chdir repo root failed: %v", err)
	}

	if got := defaultSQLitePath(); got != "apps/api/botop.db" {
		t.Fatalf("expected apps/api/botop.db, got %s", got)
	}
}

func TestDefaultSQLitePathFromAPIWorkdir(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd failed: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(cwd)
	})

	if got := defaultSQLitePath(); got != "botop.db" {
		t.Fatalf("expected botop.db, got %s", got)
	}
}
