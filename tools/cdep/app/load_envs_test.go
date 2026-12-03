package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEnvsNonprodMatchesAll(t *testing.T) {
	repo := t.TempDir()
	for _, d := range []string{"avocado", "basil", "_system"} {
		if err := os.MkdirAll(filepath.Join(repo, "nonprod", d), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	for _, env := range []string{"nonprod", "all"} {
		envs, err := App{}.LoadEnvs(repo, "nonprod", env)
		if err != nil {
			t.Fatalf("LoadEnvs(%q): %v", env, err)
		}

		if len(envs) != 2 {
			t.Fatalf("LoadEnvs(%q) = %v, want avocado and basil", env, envs)
		}

		for _, want := range []string{"avocado", "basil"} {
			if _, ok := envs[want]; !ok {
				t.Fatalf("LoadEnvs(%q) = %v, missing %s", env, envs, want)
			}
		}
	}

	envs, err := App{}.LoadEnvs(repo, "nonprod", "avocado")
	if err != nil || len(envs) != 1 {
		t.Fatalf("LoadEnvs(avocado) = %v, %v; want just avocado", envs, err)
	}
}
