package wire

import (
	"os"
	"time"

	authjwt "code.nochebuena.dev/einherjar/auth-jwt"
	"code.nochebuena.dev/einherjar/auth/authmw"
	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/launcher"
	"code.nochebuena.dev/einherjar/core/valid"
	postgres "code.nochebuena.dev/einherjar/db-postgres"
	"code.nochebuena.dev/einherjar/web/server"
	"github.com/JoseFrancisco04/internal/auth/handler"
	"github.com/JoseFrancisco04/internal/auth/repository"
	"github.com/JoseFrancisco04/internal/auth/service"
	"github.com/go-chi/chi/v5"
)

// Hook de la feature, aqui arme la cadena completa y sus rutas
func Init(lc launcher.Launcher, srv server.Server, logger logging.Logger, validator valid.Validator, db postgres.Component) authmw.IdentityEnricher {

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

	//Aqui se hace la inyección de dependencias en el orden especificado
	repo := repository.NewUser(db)
	svc := service.NewUser(logger, repo, signer, cfg)
	h := handler.NewUser(logger, validator, svc)
	//Aqui se construye el enricher que identifica a los usuaruarios buscandolos por su ID
	enricher := service.NewIdentityEnricher(repo)
	

	lc.BeforeStart(func() error {
		//Colocamos el middleware a nivel globlal pasandole las rutas que deben ser publicas
		srv.Use(authjwt.AuthMiddleware(logger, signer, []string{"/health", "/auth/*"}))

		//Aqui se crean los endpoints
		srv.Route("/auth", func(r chi.Router) {
			r.Post("/register", h.Register)
			r.Post("/login", h.Login)

		})
		return nil
	})

	//Retornamos al enricher hacia wire.go
	return enricher
}
