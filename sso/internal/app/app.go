package app

import (
	"log/slog"
	grpcapp "sso/internal/app/grpc"
	"sso/internal/storage/sqlite"
	"time"
	authService "sso/internal/services/auth"

)

type App struct {
	GRPCServer *grpcapp.App
}

func New(
	log *slog.Logger,
	grpcPort int,
	storagePath string,
	tokenTTL time.Duration,
) *App {
	storage, err := sqlite.New(storagePath)
	if err != nil {
		panic(err)
	}

	authService  := authService.New(log, storage, storage, tokenTTL)

	grpcApp := grpcapp.New(log, authService, grpcPort)

	return &App{
		GRPCServer: grpcApp,
	}
}