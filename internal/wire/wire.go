package wire

import (
	"net/http"
	"strings"
	"github.com/JoseFrancisco04/internal/config"
	"github.com/google/uuid"

	"code.nochebuena.dev/einherjar/core/launcher"
	"code.nochebuena.dev/einherjar/core/logz"
	"code.nochebuena.dev/einherjar/core/valid"
	postgres "code.nochebuena.dev/einherjar/db-postgres"
	"code.nochebuena.dev/einherjar/web/mw"
	"code.nochebuena.dev/einherjar/web/server"
)

func Run() error {
	//Se cargan las variables de entorno
	cfg, err := config.Load()
	if err != nil{
		return err
	}

	logCfg := cfg.Log
	logCfg.StaticArgs = []any{"service", "todo-api", "env", cfg.AppEnv}
	logger := logz.New(logCfg)

	//Se inicializa el componente de base de datos
	db := postgres.New(logger, cfg.Postgres)

	//Componente que revisa los JSON
	validator := valid.New(valid.WithMessageProvider(valid.SpanishMessages))
	
	var corsMW func(http.Handler) http.Handler
	if strings.EqualFold(cfg.AppEnv, "local"){
		corsMW = mw.CORSAllowAll()
	}else{
		corsMW = mw.CORS(cfg.Server.CORSOrigins)
	}

	srv := server.New(logger, cfg.Server,
		server.WithMiddleware(
			//Atrapa un Panic si eso ocurre, evitando que el servidor se apague
			mw.Recover(logger),
			//Se le asigna un ID a cada petición
			mw.RequestID(newRequestID),
			//Imprime en consola cadaque alguien entra o sale del servidor
			mw.RequestLogger(logger),
			corsMW,
		),
	)

	//Es como el administrador, quien se le entrega la base de datos y el servidor para que
	//los prenda y apague en el orden correcto
	lc := launcher.New(logger, cfg.Launcher)
	lc.Append(db, srv)


	//Se manda a llamar el modulo de usuarios, atrapando el enricher que nos devuelve
	enricher := withUser(lc, srv, logger, validator, db)
	//Se manda a llamar el modulo de health
	withHealth(lc, srv, logger, cfg.Health, db)
	//Se manda a llamar el modulo de notas pasandole el enricher que nos devuelve el modulo de usuarios 
	withTodo(lc, srv, logger, validator, db, enricher)

	return lc.Run()

}


//Función que crea IDs para cada petición
func newRequestID() string{
	id, err := uuid.NewV7()
	if err != nil{
		return uuid.NewString()
	}

	return id.String()
}