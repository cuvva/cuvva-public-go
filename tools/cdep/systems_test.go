package cdep

import "testing"

func TestNonprodEnvironmentIsValid(t *testing.T) {
	if err := ValidateSystemEnvironment("nonprod", EnvNonprod); err != nil {
		t.Fatalf("nonprod env should be valid in the nonprod system: %v", err)
	}

	if err := ValidateSystemEnvironment("prod", EnvNonprod); err == nil {
		t.Fatal("nonprod env should not be valid in the prod system")
	}

	// "all" is deprecated but must keep working.
	if err := ValidateSystemEnvironment("nonprod", EnvAll); err != nil {
		t.Fatalf("all env should still be valid in the nonprod system: %v", err)
	}
}

func TestIsAllEnvironments(t *testing.T) {
	cases := map[string]bool{
		"all":     true,
		"nonprod": true,
		"avocado": false,
		"prod":    false,
	}

	for env, want := range cases {
		if got := IsAllEnvironments(env); got != want {
			t.Errorf("IsAllEnvironments(%q) = %v, want %v", env, got, want)
		}
	}
}

func TestDeprecatedAllEnvironmentWarning(t *testing.T) {
	cases := []struct {
		system, env string
		warn        bool
	}{
		{"nonprod", "all", true},
		{"nonprod", "nonprod", false},
		{"nonprod", "avocado", false},
		{"prod", "all", false},
		{"prod", "prod", false},
	}

	for _, c := range cases {
		got := DeprecatedAllEnvironmentWarning(c.system, c.env)
		if (got != "") != c.warn {
			t.Errorf("DeprecatedAllEnvironmentWarning(%q, %q) = %q, want warning=%v", c.system, c.env, got, c.warn)
		}
	}
}
