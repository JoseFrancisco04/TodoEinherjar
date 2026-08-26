package handler

import (
	"context"
	"net/http"

	authjwt "code.nochebuena.dev/einherjar/auth-jwt"
	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/valid"
	"code.nochebuena.dev/einherjar/web/httputil"
	"github.com/JoseFrancisco04/internal/auth/dto"
	"github.com/JoseFrancisco04/internal/auth/service"
)

// El contrato
type User interface {
	Register(w http.ResponseWriter, r *http.Request)
	Login(w http.ResponseWriter, r *http.Request)
}

type user struct {
	logger    logging.Logger
	validator valid.Validator
	svc       service.User
}

var _ User = (*user)(nil)

// Constructor
func NewUser(logger logging.Logger, validator valid.Validator, svc service.User) User {
	return &user{
		logger:    logger,
		validator: validator,
		svc:       svc,
	}
}

func (h *user) Register(w http.ResponseWriter, r *http.Request) {
	//con http.util se decodifica el JSON, lo valida con h.validator y por ultimo se ejecuta la función donde se manda a llamar
	//el servicio que se encuentra en la capa service para registrar al usuario
	httputil.Handle(h.validator, h.logger, func(ctx context.Context, in dto.RegisterUser) (dto.UserResponse, error) {
		u, err := h.svc.Register(ctx, in.ToModel(), in.Password)
		if err != nil {
			//Si hay un error, el adaptador lo traduce al status HTTP correcto automáticamente
			return dto.UserResponse{}, err
		}

		return dto.FromUser(u), nil

	}, httputil.WithStatus(http.StatusCreated))(w, r) //Se puede inyectar un status que en este caso es el 201 created
}

func (h *user) Login(w http.ResponseWriter, r *http.Request) {
	//Aqui tambien se puede utilizar httputil.handle ya que por defecto responde 200 (ok)
	httputil.Handle(h.validator, h.logger, func(ctx context.Context, in dto.LoginUser) (authjwt.TokenPair, error) {
		//El service hace la verificación y retorna directamente los tokens
		return h.svc.Login(ctx, in.Email, in.Password)
	})(w, r)
}
