package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/AntonGudimov/todolist/pkg/application"
	"github.com/AntonGudimov/todolist/pkg/closer"
	"github.com/AntonGudimov/todolist/pkg/httpserver"
	"github.com/AntonGudimov/todolist/pkg/httpserver/health"
	"github.com/AntonGudimov/todolist/pkg/logging"
	"github.com/AntonGudimov/todolist/pkg/scheduler"
	"github.com/AntonGudimov/todolist/services/iam/internal/configs"
	"github.com/AntonGudimov/todolist/services/iam/internal/infrastructure/jwt"
	"github.com/AntonGudimov/todolist/services/iam/internal/infrastructure/postgres"
	"github.com/AntonGudimov/todolist/services/iam/internal/infrastructure/smtp"
	"github.com/AntonGudimov/todolist/services/iam/internal/jobs"
	transport "github.com/AntonGudimov/todolist/services/iam/internal/transport/http"
	"github.com/AntonGudimov/todolist/services/iam/internal/transport/http/jwks"
	v1Auth "github.com/AntonGudimov/todolist/services/iam/internal/transport/http/v1/auth"
	"github.com/AntonGudimov/todolist/services/iam/internal/usecase"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	config, configErr := configs.NewConfig()
	if configErr != nil {
		log.Fatalf("Couldn't initialize config: %v", configErr)
	}
	logger, loggerErr := logging.GetLogger(config.Logger)
	if loggerErr != nil {
		log.Fatalf("Couldn't initialize logger: %v", loggerErr)
	}
	ctx, stop := signal.NotifyContext(
		context.Background(), syscall.SIGINT, syscall.SIGTERM,
	)
	defer stop()
	cleanup := &closer.Cleanup{}

	dbPool, err := pgxpool.New(ctx, config.Database.GetURL())
	if err != nil {
		log.Fatalf("Error connecting to the database: %v", err)
	}
	cleanup.Add(func() error {
		logger.Info("Closing db pool", "component", "cleanup")
		dbPool.Close()
		return nil
	})

	uow := postgres.NewPostgres(dbPool)
	keyStore, keyStoreErr := jwt.NewFileKeyStore(config.KeyStore.Dir)
	if keyStoreErr != nil {
		log.Fatalf("Error creating key store: %v", keyStoreErr)
	}
	jwtService := jwt.NewJWTService(keyStore, &config.JWT)
	smtpSender := smtp.NewSMTPSender(config.Email)
	authService := usecase.NewAuthService(
		uow,
		smtpSender,
		jwtService,
		config.Auth,
	)
	authHandlerV1 := v1Auth.NewAuthHandler(authService, logger)
	healthHandler := health.NewHealthHandler()
	jwksService := usecase.NewJWKSService(keyStore)
	jwksHandler := jwks.NewJWKSHandler(jwksService, logger)

	emailVerificationCleanUp := usecase.NewEmailVerificationCleanup(uow, config.EmailVerifcationCleanup, logger)
	paswordResetTokenCleanUp := usecase.NewPasswordResetCleanup(uow, config.PasswordResetTokenCleanUpConfig, logger)
	refreshTokenCleanup := usecase.NewRefreshTokenCleanup(uow, config.RefreshTokenCleanUpConfig, logger)

	router := transport.NewRouter(logger, authHandlerV1, healthHandler, jwksHandler)
	httpApp := httpserver.New(config.Host, router, logger, config.ShutdownTimeout/3)
	jobList := []scheduler.Job{
		jobs.GetKeyReloaderJob(ctx, keyStore, config.KeyReloader, logger),
		jobs.GetEmailVerificationCleanUpJob(ctx, emailVerificationCleanUp, config.EmailVerifcationCleanup, logger),
		jobs.GetPasswordResetTokenCleanUpJob(ctx, paswordResetTokenCleanUp, config.PasswordResetTokenCleanUpConfig, logger),
		jobs.GetRefreshTokenCleanUpJob(ctx, refreshTokenCleanup, config.RefreshTokenCleanUpConfig, logger),
	}
	jobScheduler := scheduler.NewScheduler(jobList, logger)
	components := []application.Component{
		httpApp, jobScheduler,
	}
	app := application.New(components, cleanup, logger, config.ShutdownTimeout)
	runErr := app.Run(ctx)
	if runErr != nil {
		logger.Error(runErr.Error())
	}
}
