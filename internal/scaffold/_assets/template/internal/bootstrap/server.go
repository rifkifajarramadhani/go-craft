package bootstrap

import (
	"log/slog"
	"time"

	"__GO_CRAFT_MODULE__/internal/adapter/jobs"
	"__GO_CRAFT_MODULE__/internal/adapter/jwt"
	"__GO_CRAFT_MODULE__/internal/adapter/password"
	queueadapter "__GO_CRAFT_MODULE__/internal/adapter/queue"
	"__GO_CRAFT_MODULE__/internal/auth"
	"__GO_CRAFT_MODULE__/internal/config"
	appmail "__GO_CRAFT_MODULE__/internal/mail"
	"__GO_CRAFT_MODULE__/internal/queue"
	"__GO_CRAFT_MODULE__/internal/user"
	"gorm.io/gorm"
)

type HTTPServices struct {
	Users  *user.Service
	Auth   *auth.Service
	Tokens *jwt.Service
}

func WireHTTPServices(cfg *config.Config, db *gorm.DB, logger *slog.Logger, dispatcher queue.Dispatcher) HTTPServices {
	repository := identityRepository(db)
	hasher := password.Bcrypt{}
	users := user.NewService(repository, hasher)
	tokens := jwt.NewService(
		cfg.Auth.JWTAccessSecret,
		cfg.Auth.JWTRefreshSecret,
		cfg.Auth.AccessTTLMinutes,
		cfg.Auth.RefreshTTLHours,
		cfg.Auth.Issuer,
		cfg.Auth.Audience,
	)
	mailer := appmail.NewMailer(
		appmail.Address{Name: cfg.Mail.FromName, Address: cfg.Mail.FromAddress},
		nil,
		queueadapter.NewMailDispatcher(dispatcher),
	)
	authService := auth.NewService(
		repository,
		repository,
		repository,
		tokens,
		hasher,
		jobs.NewVerificationNotifier(mailer, logger),
		jobs.NewWelcomeNotifier(mailer, logger),
		time.Duration(cfg.Auth.VerificationTTLHours)*time.Hour,
		cfg.Auth.BootstrapAdminEmail,
	)

	return HTTPServices{Users: users, Auth: authService, Tokens: tokens}
}
