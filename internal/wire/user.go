package wire

import (
	"os"
	"time"
	"todo-api/internal/handler"
	"todo-api/internal/repository"
	"todo-api/internal/service"

	authjwt "code.nochebuena.dev/einherjar/auth-jwt"
	"code.nochebuena.dev/einherjar/auth/authmw"
	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/launcher"
	"code.nochebuena.dev/einherjar/core/valid"
	postgres "code.nochebuena.dev/einherjar/db-postgres"
	"code.nochebuena.dev/einherjar/web/server"
	"github.com/go-chi/chi/v5"
)

// Hook de la feature, aqui arme la cadena completa y sus rutas
func withUser(lc launcher.Launcher, srv server.Server, logger logging.Logger, validator valid.Validator, db postgres.Component) authmw.IdentityEnricher {

	//Aqui buscamos la llave secreta para firmar los tokens
	secret := os.Getenv("JWT_SECRET")

	if secret == "" {
		secret = "mi_ultra_mega_secreto_local_para_firmar_los_tokens_123"
	}

	//Se crean el componente que firma y verifica
	signer := authjwt.NewHMACSigner([]byte(secret))
	//Se hacen las configuraciones que tendran los tokens, tanto el de acceso como el de actualización
	cfg := authjwt.TokenConfig{
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 7 * 24 * time.Hour,
		Issuer:     "todo-api",
	}

	//Aqui se guardara el enricher para retornarla despues
	//Aqui se construye el enricher que identifica a los usuaruarios buscandolos por su ID
	repo := repository.NewUser(db)
	enricher := service.NewIdentityEnricher(repo)

	lc.BeforeStart(func() error {
		//Aqui se hace la inyección de dependencias en el orden especificado
		
		svc := service.NewUser(logger, repo, signer, cfg)
		h := handler.NewUser(logger, validator, svc)

		//Colocamos el middleware a nivel globlal pasandole las rutas que deben ser publicas
		srv.Use(authjwt.AuthMiddleware(logger, signer, []string{"/health", "/api/v1/auth/*"}))

		//Aqui se crean los endpoints
		srv.Route("/api/v1/auth", func(r chi.Router) {
			r.Post("/register", h.Register)
			r.Post("/login", h.Login)

		})
		return nil
	})

	//Retornamos al enricher hacia wire.go
	return enricher
}
