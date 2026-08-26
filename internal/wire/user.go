package wire

import (
	"code.nochebuena.dev/einherjar/auth/authmw"
	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/launcher"
	"code.nochebuena.dev/einherjar/core/valid"
	postgres "code.nochebuena.dev/einherjar/db-postgres"
	"code.nochebuena.dev/einherjar/web/server"

	authwire "github.com/JoseFrancisco04/internal/auth/wire"
)

func withUser(lc launcher.Launcher, srv server.Server, logger logging.Logger, validator valid.Validator, db postgres.Component) authmw.IdentityEnricher {

	return authwire.Init(lc, srv, logger, validator, db)

}