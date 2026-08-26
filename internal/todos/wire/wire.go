package wire

import (
	"code.nochebuena.dev/einherjar/auth/authmw"
	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/launcher"
	"code.nochebuena.dev/einherjar/core/valid"
	postgres "code.nochebuena.dev/einherjar/db-postgres"
	"code.nochebuena.dev/einherjar/web/server"

	"github.com/JoseFrancisco04/internal/todos/handler"
	"github.com/JoseFrancisco04/internal/todos/repository"
	"github.com/JoseFrancisco04/internal/todos/service"
	"github.com/go-chi/chi/v5"
)

// Hook de notas el cual le asignamos un nuevo parametro llamado enricher que viene de user
func Init(lc launcher.Launcher, srv server.Server, logger logging.Logger, validator valid.Validator, db postgres.Component, enricher authmw.IdentityEnricher) {

	//Inyección de pendencias
	repo := repository.NewTodo(db)
	svc := service.NewTodo(logger, repo, postgres.NewUnitOfWork(logger, db))
	h := handler.NewTodo(logger, validator, svc)

	lc.BeforeStart(func() error {
		//Construcción de los endpoints
		srv.Route("/api/v1/todos", func(r chi.Router) {
			//Aqui usamos el segundo middleware para que solo pida el token en estas rutas y las pueda verificar
			r.Use(authmw.EnrichmentMiddleware(logger, enricher))
			r.Post("/", h.Create)
			r.Get("/", h.List)
			r.Get("/{id}", h.Get)
			r.Put("/{id}", h.Update)
			r.Delete("/{id}", h.Delete)
		})
		return nil
	})
}