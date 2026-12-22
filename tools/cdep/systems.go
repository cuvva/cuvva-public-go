package cdep

import (
	"sort"

	"github.com/cuvva/cuvva-public-go/lib/cher"
)

// EnvNonprod selects every environment in the nonprod system.
const EnvNonprod = "nonprod"

// EnvAll selects every environment in the system. In the nonprod system it is
// deprecated in favour of EnvNonprod, as "all" reads as if it included prod.
const EnvAll = "all"

// IsAllEnvironments reports whether env selects every environment in the
// system rather than a single one.
func IsAllEnvironments(env string) bool {
	return env == EnvAll || env == EnvNonprod
}

// DeprecatedAllEnvironmentWarning returns a warning to show the user when they
// pass the deprecated "all" environment on the nonprod system, or "" when
// there is nothing to warn about.
func DeprecatedAllEnvironmentWarning(system, env string) string {
	if system != "nonprod" || env != EnvAll {
		return ""
	}

	return `the "all" environment is deprecated and will be removed: use "nonprod" instead to deploy to every nonprod environment`
}

// TODO(gm): Make this more dynamic
var Systems = map[string]map[string]struct{}{
	"nonprod": {
		"avocado":   {},
		"basil":     {},
		"coconut":   {},
		"pretzel":   {},
		"ephemeral": {},
		"test":      {},
		EnvNonprod:  {},
		EnvAll:      {}, // deprecated in favour of EnvNonprod
	},
	"prod": {
		"prod": {},
		EnvAll: {},
	},
}

// ListSystems returns a set of allowed systems
func ListSystems() []string {
	allowed := []string{}

	for sys := range Systems {
		allowed = append(allowed, sys)
	}

	sort.Strings(allowed)

	return allowed
}

func ValidateSystem(sys string) error {
	if _, ok := Systems[sys]; ok {
		return nil
	}

	return cher.New("unknown_system", cher.M{
		"sys":     sys,
		"allowed": ListSystems(),
	})
}
