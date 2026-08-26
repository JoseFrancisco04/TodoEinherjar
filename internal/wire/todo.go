package wire

import (
	"code.nochebuena.dev/einherjar/auth/authmw"
	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/launcher"
	"code.nochebuena.dev/einherjar/core/valid"
	postgres "code.nochebuena.dev/einherjar/db-postgres"
	"code.nochebuena.dev/einherjar/web/server"
	
	todoswire "github.com/JoseFrancisco04/internal/todos/wire"
	
)

func withTodo(lc launcher.Launcher, srv server.Server, logger logging.Logger, validator valid.Validator, db postgres.Component, enricher authmw.IdentityEnricher) {

	todoswire.Init(lc, srv, logger, validator, db, enricher)

}
