package auth

import (
	"context"
	"fmt"
	"log/slog"
	"sso/internal/domain/models"
	jwt "sso/internal/lib"
	sl "sso/internal/lib/logger/s1"
	"time"
	"golang.org/x/crypto/bcrypt"
)

type UserStorage interface {
	SaveUser(ctx context.Context, email string, passHash []byte) (uid int64, err error)
	User(ctx context.Context, email string) (models.User, error)
}

type AuthProvider interface {
	App(ctx context.Context, appID int64) (models.App, error)
}

type Auth struct {
	log *slog.Logger
	userStorage UserStorage
	appProvider AuthProvider
	tokenTTL time.Duration
}

func New(
	log *slog.Logger,
	userStorage UserStorage,
	appProvider AuthProvider,
	tokenTTL time.Duration,
) *Auth {
	return &Auth{
		log: log,
		userStorage: userStorage,
		appProvider: appProvider,
		tokenTTL: tokenTTL,
	}
}

func (a *Auth) RegisterNewUser(ctx context.Context, email string, pass string) (int64, error) {
	const op = "Auth.RegisterNewUser"
	log := a.log.With(
		slog.String("op", op),
		slog.String("email", email),
	)

	log.Info("registering user")

	passHash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		log.Error("faild to generate password hash", sl.Err(err))
	}

	id, err := a.userStorage.SaveUser(ctx, email, passHash)
	if err != nil {
		log.Error("faild to save user", sl.Err(err))
	}
	return id, nil
}

func (a *Auth) Login(ctx context.Context, email string, password string, app_id int64) (string, error) {
	const op = "Auth.Login"

	log := a.log.With(
		slog.String("op", op),
		slog.String("username", email),
	)

	log.Info("attempting to login user")

	user, err := a.userStorage.User(ctx, email)

	if err != nil {
		a.log.Error("faild to get user", sl.Err(err))
		return "", fmt.Errorf("%s: %w", op, err)
	}
	if err := bcrypt.CompareHashAndPassword(user.PassHash, []byte(password)); err != nil {
		 a.log.Info("invalid credentials", sl.Err(err))
		 return "", fmt.Errorf("%s: %w", op, err)
	}

	app, err := a.appProvider.App(ctx, app_id)

	if err != nil {
        return "", fmt.Errorf("%s: %w", op, err)
    }

	token, err := jwt.NewToken(user, app, a.tokenTTL)
	if err != nil {
		a.log.Error("fiald to generation token", sl.Err(err))
		return "", fmt.Errorf("%s: %w", op, err)
	}
	return token, nil
}