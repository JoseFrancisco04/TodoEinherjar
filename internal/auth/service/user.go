package service

import (
	"context"
	"time"

	authjwt "code.nochebuena.dev/einherjar/auth-jwt"
	"code.nochebuena.dev/einherjar/auth/authmw"
	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/contracts/security"
	"code.nochebuena.dev/einherjar/core/xerrors"
	"github.com/JoseFrancisco04/internal/auth/model"
	"github.com/JoseFrancisco04/internal/auth/repository"
	"github.com/JoseFrancisco04/internal/util"
)

//El contrato
type User interface {
	Register(ctx context.Context, u model.User, plainPassword string) (model.User, error)
	Login(ctx context.Context, email, password string) (authjwt.TokenPair, error)
}

type user struct {
	logger logging.Logger
	repo   repository.User
	signer authjwt.Signer
	cfg    authjwt.TokenConfig
}

var _ User = (*user)(nil)

func NewUser(logger logging.Logger, repo repository.User, signer authjwt.Signer, cfg authjwt.TokenConfig) User {
	return &user{
		logger: logger,
		repo:   repo,
		signer: signer,
		cfg:    cfg,
	}
}

//Función para registrar un usuario nuevo
func (s *user) Register(ctx context.Context, in model.User, plainPassword string) (model.User, error) {
	//Se llama a la funcion que esta en hash.go en la capa util para hashear la contraseña
	hash, err := util.HashPassword(plainPassword)
	if err != nil {
		//return model.User{}, xerrors.Wrap(xerrors.ErrInternal, "Error hashing the password", err)
		return model.User{}, xerrors.Internal("Error hashing the password")
	}

	//Extraer el tiempo actual en formato utc
	now := time.Now().UTC()

	//Llenado del modelo user
	u := model.User{
		ID:           util.NewID(),
		Email:        in.Email,
		PasswordHash: hash,
		Name:         in.Name,
		CreatedAT:    now,
		UpdateAt:     now,
	}

	//Se manda a llamar la función create de la capa repository en el archivo user.go para guardar un nuevo usuario en la bd
	if err := s.repo.Create(ctx, u); err != nil {
		return model.User{}, err
	}

	s.logger.WithContext(ctx).Info("Usuario registrado exitosamente", "user_id", u.ID)
	return u, nil

}

//¿Que tipo de errores debemos regresar?

func (s *user) Login(ctx context.Context, email, password string) (authjwt.TokenPair, error) {
	//Se manda a llamar la funcion FindByEmail que esta en la capa de repository para buscar un usuario por su email
	u, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		//return authjwt.TokenPair{}, xerrors.Wrap(xerrors.ErrUnauthorized, "invalid credentials", err)
		return authjwt.TokenPair{}, xerrors.Unauthorized("invalid credentials")
		
	}

	//Retornanos el err para que en el handler usemos xerrors.UNAUTHENTICATED
	if !util.CheckPassword(password, u.PasswordHash) {
		//return authjwt.TokenPair{}, xerrors.Wrap(xerrors.ErrUnauthorized, "invalid credentials", err)
		return authjwt.TokenPair{}, xerrors.Unauthorized("invalid credentials")
		
	}

	//Asignamos un token JWT al usuario si el incio de sesión fue exitoso
	pair, err := authjwt.IssueTokenPair(s.signer, u.ID, nil, s.cfg)
	if err != nil {
		return authjwt.TokenPair{}, xerrors.Internal("Error generating tokens")

	}

	s.logger.WithContext(ctx).Info("Inicio de sesión exitoso", "user_id", u.ID)
	return pair, nil
}



//Checar usuario y si pasa se convierte en un usuario oficial del sistema
type enricher struct {
	repo repository.User
}

var _ authmw.IdentityEnricher = (*enricher)(nil)

func NewIdentityEnricher(repo repository.User) authmw.IdentityEnricher {
	return &enricher{repo: repo}
}

//Es la función que el framwork llamara automaticamente
func (e *enricher) Enrich(ctx context.Context, uid string, claims map[string]any) (security.Identity, error) {
	//Se busca el usuarios por su ID
	u, err := e.repo.FindById(ctx, uid)
	if err != nil {
		return security.Identity{}, err
	}

	//Se devuelve el perfil oficial
	return security.Identity{
		UID:         uid,
		DisplayName: u.Name,
		Email:       u.Email,
	}, nil
}
