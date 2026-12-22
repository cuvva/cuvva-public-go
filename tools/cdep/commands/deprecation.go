package commands

import (
	"github.com/cuvva/cuvva-public-go/tools/cdep"
	"github.com/cuvva/cuvva-public-go/tools/cdep/parsers"
	log "github.com/sirupsen/logrus"
)

// warnDeprecatedEnvironment tells the user when the command used an
// environment selector that is deprecated, so they can move off it.
func warnDeprecatedEnvironment(params *parsers.Params) {
	if params == nil {
		return
	}

	if msg := cdep.DeprecatedAllEnvironmentWarning(params.System, params.Environment); msg != "" {
		log.Warn(msg)
	}
}
